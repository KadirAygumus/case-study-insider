package tools

import (
	"slices"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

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

// The texts and the notes, which two tools take.
var (
	smsSchema          = text("At most 160 characters. Empty with email_only.")
	emailSubjectSchema = text("One line of at most 80 characters. Empty with sms_only.")
	emailBodySchema    = text("Plain text. Empty with sms_only.")
	notesSchema        = map[string]any{
		"type":        "array",
		"items":       map[string]any{"type": "string"},
		"description": "What the marketer should know: your assumptions, and any part of the request you couldn't follow. In the marketer's language, each at most 500 characters.",
	}
	replySchema = map[string]any{
		"type": "string",
		"description": "Your reply in the chat, in the marketer's language: one or two short sentences on what you made or changed, and what stayed the same. " +
			"Give no number of people, because the page shows it. At most 500 characters.",
	}
)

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
