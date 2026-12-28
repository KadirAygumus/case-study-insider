// Package claude connects the composer to Claude. The instructions, the tools and
// the checks are in other folders, because they don't depend on the model.
package claude

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/KadirAygumus/case-study-insider/backend/internal/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/composer/tools"
)

const (
	// Claude's thinking counts too, so this is far more than a campaign needs.
	maxTokens = 16000

	// For one try. The library tries twice more when the API is busy or down.
	timeout = time.Minute

	// How often to ask again when an answer doesn't follow a tool's schema.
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

func (l *LLM) Start(instructions string, available []tools.Tool, request string) composer.Conversation {
	return &conversation{
		llm: l,
		params: anthropic.MessageNewParams{
			Model:        l.model,
			MaxTokens:    maxTokens,
			OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffort(l.effort)},
			// Text that Claude has read before is cheaper. The first mark covers the
			// tools and the instructions, the second one the conversation so far.
			System: []anthropic.TextBlockParam{{
				Text:         instructions,
				CacheControl: anthropic.NewCacheControlEphemeralParam(),
			}},
			CacheControl: anthropic.NewCacheControlEphemeralParam(),
			Tools:        toolParams(available),
			Messages:     []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(request))},
		},
	}
}

func toolParams(available []tools.Tool) []anthropic.ToolUnionParam {
	params := make([]anthropic.ToolUnionParam, len(available))
	for i, tool := range available {
		// The library writes "type": "object" itself.
		schema := anthropic.ToolInputSchemaParam{ExtraFields: map[string]any{}}
		for key, value := range tool.Schema {
			if key != "type" {
				schema.ExtraFields[key] = value
			}
		}
		params[i] = anthropic.ToolUnionParam{OfTool: &anthropic.ToolParam{
			Name:        tool.Name,
			Description: anthropic.String(tool.Description),
			InputSchema: schema,
			Strict:      anthropic.Bool(true),
		}}
	}
	return params
}

// conversation only adds to its messages. Claude refuses a conversation in which
// its earlier turns were changed.
type conversation struct {
	llm    *LLM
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
		message, err := c.llm.client.Messages.New(ctx, c.params)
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
			return message, nil
		case anthropic.StopReasonSchemaEnforcementFailed:
			continue
		default:
			return nil, fmt.Errorf("Claude stopped early: %s", message.StopReason)
		}
	}
	return nil, errors.New("Claude's answers don't follow the schema of its tools")
}
