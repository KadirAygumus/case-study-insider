package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// A proposal that fails its check gets one more try.
const maxProposals = 2

var proposeCampaignTool = Tool{
	Name:        "propose_campaign",
	Description: "Gives the marketer a finished campaign to review, and ends your work.",
	WritesTexts: true,
	Schema: object(map[string]any{
		"rule": ruleSchema,
		"channels": map[string]any{
			"type": "string",
			"enum": []content.Channels{content.Both, content.SMSOnly, content.EmailOnly, content.SMSFirst, content.EmailFirst},
			"description": "both: every channel a person agreed to. sms_only, email_only: only that channel. " +
				"sms_first: SMS, or email for people who didn't agree to SMS. email_first: the other way around.",
		},
		"sms":           smsSchema,
		"email_subject": emailSubjectSchema,
		"email_body":    emailBodySchema,
		"notes":         notesSchema,
		"reply":         replySchema,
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
	if proposal.Notes == nil {
		proposal.Notes = []string{}
	}
	s.Result.Proposal = &proposal
	return nil
}

// parseProposal reports every problem, because the model gets only one more try.
func parseProposal(input json.RawMessage) (Proposal, error) {
	var proposed struct {
		Rule json.RawMessage `json:"rule"`
		content.Draft
		Notes []string `json:"notes"`
		Reply string   `json:"reply"`
	}
	if err := decode(input, &proposed); err != nil {
		return Proposal{}, err
	}

	rule, ruleErr := segment.ParseRule(proposed.Rule)
	if ruleErr != nil {
		ruleErr = fmt.Errorf("rule: %w", ruleErr)
	}
	text, textErr := content.New(proposed.Draft)
	return Proposal{Rule: rule, Content: text, Notes: proposed.Notes, Reply: proposed.Reply},
		errors.Join(ruleErr, textErr, checkNotes(proposed.Notes), checkReply(proposed.Reply))
}

func checkNotes(notes []string) error {
	var err error
	for i, note := range notes {
		if noteErr := content.CheckNote(note); noteErr != nil {
			err = errors.Join(err, fmt.Errorf("note %d: %w", i+1, noteErr))
		}
	}
	return err
}

// checkReply allows an empty reply, because a good campaign shouldn't fail over it.
func checkReply(reply string) error {
	if strings.TrimSpace(reply) == "" {
		return nil
	}
	if err := content.CheckNote(reply); err != nil {
		return fmt.Errorf("reply: %w", err)
	}
	return nil
}
