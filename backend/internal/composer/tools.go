package composer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// tools is everything the model can do. None of them sends, approves or changes
// anything. Each has its own file, with its description and its code.
var tools = []Tool{countPeopleTool, askMarketerTool, proposeCampaignTool}

func (w *work) run(ctx context.Context, call ToolCall) (string, error) {
	switch call.Name {
	case countPeopleTool.Name:
		return w.count(ctx, call.Input)
	case askMarketerTool.Name:
		return "", w.ask(call.Input)
	case proposeCampaignTool.Name:
		return "", w.propose(ctx, call.Input)
	default:
		return "", mistake{fmt.Errorf("unknown tool %q", call.Name)}
	}
}

// mistake is an error the model can correct, so it gets the reason back.
type mistake struct{ error }

func decode(input json.RawMessage, target any) error {
	dec := json.NewDecoder(bytes.NewReader(input))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("read input as JSON: %w", err)
	}
	return nil
}

// ruleSchema describes a segment rule, which two tools take.
var ruleSchema = object(map[string]any{
	"conditions": map[string]any{
		"type":        "array",
		"description": "A person has to match all of them. At least one.",
		"items": object(map[string]any{
			"field": map[string]any{
				"type":        "string",
				"enum":        []segment.Field{segment.City, segment.CartAdd, segment.Purchase},
				"description": "city: where the person lives. cart_add: added something to their cart. purchase: bought something.",
			},
			"op": map[string]any{
				"type":        "string",
				"enum":        []segment.Op{segment.In, segment.WithinDays, segment.NotWithinDays},
				"description": "in: only for city. within_days, not_within_days: did, or didn't do it, in the last days.",
			},
			"values": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string", "enum": segment.Cities()},
				"description": "The cities, any of which matches. Empty for cart_add and purchase.",
			},
			"days": map[string]any{
				"type":        "integer",
				"description": "From 1 to 3650, counted back from today. 0 for city.",
			},
		}),
	},
})

// object requires every property and allows no others.
func object(properties map[string]any) map[string]any {
	required := make([]string, 0, len(properties))
	for name := range properties {
		required = append(required, name)
	}
	slices.Sort(required)
	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": false,
	}
}

func text(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}
