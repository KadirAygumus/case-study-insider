package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/message"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// A proposal that fails its check gets one more try.
const maxProposals = 2

var proposeCampaignTool = Tool{
	Name:        "propose_campaign",
	Description: "Gives the marketer a finished campaign to review, and ends your work.",
	Schema: object(map[string]any{
		"rule": ruleSchema,
		"channels": map[string]any{
			"type": "string",
			"enum": []message.Channels{message.Both, message.SMSOnly, message.EmailOnly, message.SMSFirst, message.EmailFirst},
			"description": "both: every channel a person agreed to. sms_only, email_only: only that channel. " +
				"sms_first: SMS, or email for people who didn't agree to SMS. email_first: the other way around.",
		},
		"sms":           text("At most 160 characters. Empty with email_only."),
		"email_subject": text("One line of at most 80 characters. Empty with sms_only."),
		"email_body":    text("Plain text. Empty with sms_only."),
		"notes": map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": "What the marketer should know: your assumptions, and any part of the request you couldn't follos. In the marketer's language, each at most 500 characters.",
		},
	}),
}

func (s *Session) proposeCampaign(ctx context.Context, input json.RawMessage) error {
	s.proposals++
	proposal, err := parseProposal(input)
	if err != nil {
		if s.proposals >= maxProposals {
			return fmt.Errorf("%w: %w", ErrNoAnswer, err)
		}
		return Mistake{err}
	}
	if proposal.Reach, err = s.people.CountReach(ctx, proposal.Rule); err != nil {
		return err
	}
	s.Result.Proposal = &proposal
	return nil
}

// parseProposal reports every problem, because the model gets only one more try.
func parseProposal(input json.RawMessage) (Proposal, error) {
	var proposed struct {
		Rule json.RawMessage `json:"rule"`
		message.Draft
		Notes []string `json:"notes"`
	}
	if err := decode(input, &proposed); err != nil {
		return Proposal{}, err
	}

	rule, ruleErr := segment.ParseRule(proposed.Rule)
	if ruleErr != nil {
		ruleErr = fmt.Errorf("rule: %w", ruleErr)
	}
	text, textErr := message.New(proposed.Draft)
	err := errors.Join(ruleErr, textErr)
	for i, note := range proposed.Notes {
		if noteErr := message.CheckNote(note); noteErr != nil {
			err = errors.Join(err, fmt.Errorf("note %d: %w", i+1, noteErr))
		}
	}
	return Proposal{Rule: rule, Message: text, Notes: proposed.Notes}, err
}
