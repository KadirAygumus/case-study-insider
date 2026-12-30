// Package claude connects the composer to Claude. The instructions, the tools and
// the checks are in other folders, because they don't depend on the model.
package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer/tools"
)

const (
	// Claude's thinking counts too, so this is far more than a campaign needs.
	maxTokens = 16000

	// For one try. The library tries twice more when the API is busy or down.
	timeout = time.Minute

	// How often to ask when an answer doesn't follow a tool's schema.
	maxSchemaTries = 2
)

// LLM is a Claude model.
type LLM struct {
	client anthropic.Client
	model  string
	effort string

	mu   sync.Mutex
	used Usage
}

// Usage counts tokens.
type Usage struct{ Input, CacheWrite, CacheRead, Output int64 }

// Usage is what all conversations used so far.
func (l *LLM) Usage() Usage {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.used
}

func (l *LLM) count(usage anthropic.Usage) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.used.Input += usage.InputTokens
	l.used.CacheWrite += usage.CacheCreationInputTokens
	l.used.CacheRead += usage.CacheReadInputTokens
	l.used.Output += usage.OutputTokens
}

var _ composer.LLM = (*LLM)(nil)

// New takes extra options for tests, which use a fake API.
func New(apiKey, model, effort string, options ...option.RequestOption) *LLM {
	options = append([]option.RequestOption{option.WithAPIKey(apiKey), option.WithRequestTimeout(timeout)}, options...)
	return &LLM{client: anthropic.NewClient(options...), model: model, effort: effort}
}

func (l *LLM) Name() string { return l.model }

func (l *LLM) Start(task composer.Task) composer.Conversation {
	return &conversation{
		llm:  l,
		task: task,
		params: anthropic.MessageNewParams{
			Model:        l.model,
			MaxTokens:    maxTokens,
			OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(l.effort)},
			// Text that Claude has read before is cheaper. The first mark covers the
			// tools and the instructions, the second one the conversation so far.
			System: []anthropic.TextBlockParam{{
				Text:         task.Instructions,
				CacheControl: anthropic.NewCacheControlEphemeralParam(),
			}},
			CacheControl: anthropic.NewCacheControlEphemeralParam(),
			Tools:        toolParams(task.Tools, task.Stream),
			Messages:     []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(task.Request))},
		},
	}
}

func toolParams(available []tools.Tool, stream bool) []anthropic.ToolUnionParam {
	params := make([]anthropic.ToolUnionParam, len(available))
	for i, tool := range available {
		// The library writes "type": "object" itself.
		schema := anthropic.ToolInputSchemaParam{ExtraFields: map[string]any{}}
		for key, value := range tool.Schema {
			if key != "type" {
				schema.ExtraFields[key] = value
			}
		}
		// The API holds back the input of a strict tool, so the marketer couldn't watch
		// the texts. Our own checks find what strict would have prevented.
		watched := stream && tool.WritesTexts
		params[i] = anthropic.ToolUnionParam{OfTool: &anthropic.ToolParam{
			Name:                tool.Name,
			Description:         anthropic.String(tool.Description),
			InputSchema:         schema,
			Strict:              anthropic.Bool(!watched),
			EagerInputStreaming: anthropic.Bool(watched),
		}}
	}
	return params
}

// conversation only adds to its messages. Claude refuses a conversation in which
// its earlier turns were changed.
type conversation struct {
	llm    *LLM
	task   composer.Task
	params anthropic.MessageNewParams
}

func (c *conversation) Next(ctx context.Context, reply composer.Reply) ([]composer.ToolCall, error) {
	var blocks []anthropic.ContentBlockParamUnion
	for _, result := range reply.Results {
		blocks = append(blocks, anthropic.NewToolResultBlock(result.CallID, result.Content, result.IsError))
	}
	if reply.Text != "" {
		blocks = append(blocks, anthropic.NewTextBlock(reply.Text))
	}
	if len(blocks) > 0 {
		c.params.Messages = append(c.params.Messages, anthropic.NewUserMessage(blocks...))
	}

	message, err := c.send(ctx)
	if err != nil {
		return nil, err
	}
	c.params.Messages = append(c.params.Messages, message.ToParam())

	var calls []composer.ToolCall
	for _, block := range message.Content {
		if call, ok := block.AsAny().(anthropic.ToolUseBlock); ok {
			calls = append(calls, composer.ToolCall{ID: call.ID, Name: call.Name, Input: call.Input})
		}
	}
	return calls, nil
}

// send returns only a complete answer. In one that stopped early, a tool call can
// be cut off and still look valid.
func (c *conversation) send(ctx context.Context) (*anthropic.Message, error) {
	for range maxSchemaTries {
		message, readable, err := c.ask(ctx)
		if err != nil {
			return nil, fmt.Errorf("ask Claude: %w", err)
		}
		c.llm.count(message.Usage)
		// Without the text, because the marketer wrote it.
		slog.Info("claude answered", "model", message.Model, "stop_reason", message.StopReason,
			"input_tokens", message.Usage.InputTokens, "cache_write_tokens", message.Usage.CacheCreationInputTokens,
			"cache_read_tokens", message.Usage.CacheReadInputTokens, "output_tokens", message.Usage.OutputTokens)

		switch message.StopReason {
		case anthropic.StopReasonToolUse, anthropic.StopReasonEndTurn:
			if readable {
				return message, nil
			}
		case anthropic.StopReasonSchemaEnforcementFailed:
		case anthropic.StopReasonRefusal:
			return nil, fmt.Errorf("%w: Claude stopped with %s", composer.ErrRefused, message.StopReason)
		default:
			return nil, fmt.Errorf("Claude stopped early: %s", message.StopReason)
		}
	}
	return nil, errors.New("Claude's answers don't follow the schema of its tools")
}

// ask gets one answer, at once or in pieces.
func (c *conversation) ask(ctx context.Context) (answer *anthropic.Message, readable bool, err error) {
	if c.task.Stream {
		return c.stream(ctx)
	}
	answer, err = c.llm.client.Messages.New(ctx, c.params)
	return answer, true, err
}

// stream collects an answer while Claude writes it. The answer isn't readable when an
// input is no JSON. The library replaces such an input with an empty one, so it has to
// be checked here.
func (c *conversation) stream(ctx context.Context) (answer *anthropic.Message, readable bool, err error) {
	stream := c.llm.client.Messages.NewStreaming(ctx, c.params)
	defer stream.Close()

	var message anthropic.Message
	complete, readable := false, true
	var input strings.Builder // of the current tool call
	for stream.Next() {
		event := stream.Current()
		if err := message.Accumulate(event); err != nil {
			return nil, false, err
		}
		switch event := event.AsAny().(type) {
		case anthropic.ContentBlockStartEvent:
			input.Reset()
			if call, ok := event.ContentBlock.AsAny().(anthropic.ToolUseBlock); ok {
				c.task.Writing(call.Name, "")
			}
		case anthropic.ContentBlockDeltaEvent:
			if delta, ok := event.Delta.AsAny().(anthropic.InputJSONDelta); ok && delta.PartialJSON != "" {
				input.WriteString(delta.PartialJSON)
				c.task.Writing(message.Content[event.Index].Name, input.String())
			}
		case anthropic.ContentBlockStopEvent:
			if input.Len() > 0 && !json.Valid([]byte(input.String())) {
				readable = false
			}
		case anthropic.MessageStopEvent:
			complete = true
		}
	}
	if err := stream.Err(); err != nil {
		return nil, false, err
	}
	if !complete {
		return nil, false, errors.New("the answer was cut off")
	}
	return &message, readable, nil
}
