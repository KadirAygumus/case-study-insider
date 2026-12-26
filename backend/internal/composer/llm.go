package composer

import (
	"context"
	"encoding/json"

	"github.com/KadirAygumus/case-study-insider/backend/internal/composer/tools"
)

// LLM is what this module needs from a language model, whichever one it is.
type LLM interface {
	// Name tells the marketer whether the real model or the mock answered.
	Name() string
	Start(instructions string, available []tools.Tool, request string) Conversation
}

// Conversation remembers what was said, in the form its model needs.
type Conversation interface {
	// Next sends a reply to the model's last tool calls and returns its next ones.
	// The first reply is empty, because Start already has the request.
	Next(ctx context.Context, reply Reply) ([]ToolCall, error)
}

// ToolCall is written by the model, so Input is untrusted.
type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage
}

// Reply has a result for every tool call. Text is only for a model that called no
// tool.
type Reply struct {
	Results []ToolResult
	Text    string
}

type ToolResult struct {
	CallID  string
	Content string
	IsError bool
}
