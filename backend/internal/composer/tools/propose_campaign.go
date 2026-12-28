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
		"sms":           smsSchema,
		"email_subject": emailSubjectSchema,
		"email_body":    emailBodySchema,
		"notes":         notesSchema,
	}),
}

func (s *Session) proposeCampaign(ctx context.Context, input json.RawMessage) error {
	proposal, err := parseProposal(input)
	return s.finish(ctx, proposal, err)
}

// finish hands the proposal to the marketer, unless its check failed.
func (s *Session) finish(ctx context.Context, proposal Proposal, err error) error {
	s.proposals++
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
	return Proposal{Rule: rule, Message: text, Notes: proposed.Notes}, errors.Join(ruleErr, textErr, checkNotes(proposed.Notes))
}

func checkNotes(notes []string) error {
	var err error
	for i, note := range notes {
		if noteErr := message.CheckNote(note); noteErr != nil {
			err = errors.Join(err, fmt.Errorf("note %d: %w", i+1, noteErr))
		}
	}
	return err
}
