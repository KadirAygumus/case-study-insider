package tools

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
)

// It has no field for the rule or the channels, so a change to the texts can never
// change who gets them.
var rewriteMessagesTool = Tool{
	Name: "rewrite_messages",
	Description: "Changes the texts of the campaign the marketer already has, and ends your work. " +
		"The audience and the channels stay the same. Give every text the campaign uses, also one you didn't change.",
	WritesTexts: true,
	Schema: object(map[string]any{
		"sms":           smsSchema,
		"email_subject": emailSubjectSchema,
		"email_body":    emailBodySchema,
		"notes":         notesSchema,
		"reply":         replySchema,
	}),
}

func (s *Session) rewriteMessages(ctx context.Context, input json.RawMessage) error {
	if s.campaign == nil {
		return Mistake{errors.New("there is no campaign to change yet, so use propose_campaign")}
	}
	proposal, err := parseRewrite(input, *s.campaign)
	return s.finish(ctx, proposal, err)
}

func parseRewrite(input json.RawMessage, campaign Campaign) (Proposal, error) {
	var rewritten struct {
		SMS          string   `json:"sms"`
		EmailSubject string   `json:"email_subject"`
		EmailBody    string   `json:"email_body"`
		Notes        []string `json:"notes"`
		Reply        string   `json:"reply"`
	}
	if err := decode(input, &rewritten); err != nil {
		return Proposal{}, err
	}
	text, err := content.New(content.Draft{
		Channels:     campaign.Channels,
		SMS:          rewritten.SMS,
		EmailSubject: rewritten.EmailSubject,
		EmailBody:    rewritten.EmailBody,
	})
	return Proposal{Rule: campaign.Rule, Content: text, Notes: rewritten.Notes, Reply: rewritten.Reply},
		errors.Join(err, checkNotes(rewritten.Notes), checkReply(rewritten.Reply))
}
