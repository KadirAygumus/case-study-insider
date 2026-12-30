// Package chat keeps what the marketer and the AI said, so that a chat can go on after
// the page was closed. The AI never reads it from here.
package chat

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

type Sender string

const (
	Marketer  Sender = "marketer"
	Assistant Sender = "assistant"
)

// Message has the form in which it is saved and sent to the page.
type Message struct {
	From Sender `json:"from"`
	Text string `json:"text"`
	// Question means that the AI waits for an answer to this message.
	Question bool `json:"question,omitempty"`
	// Suspicious means that the request before this answer may contain instructions to the AI.
	Suspicious bool `json:"suspicious,omitempty"`
	// Unanswered says why the AI never answered this message.
	Unanswered Reason `json:"unanswered,omitempty"`
}

type Reason string

const (
	Stopped Reason = "stopped"
	Failed  Reason = "failed"
)

type Chat struct {
	ID string
	// CampaignID is nil until the AI has made a campaign.
	CampaignID *int64
	Messages   []Message
	CreatedAt  time.Time
}

var (
	ErrNotFound        = errors.New("chat not found")
	ErrUnknownCampaign = errors.New("the campaign of this chat doesn't exist")
)

// Store is what this module needs from the database.
type Store interface {
	// Save creates the chat or replaces its messages. A chat keeps its campaign when
	// it is saved without one. It can return ErrUnknownCampaign.
	Save(ctx context.Context, c Chat) error
	Get(ctx context.Context, id string) (Chat, error)
	// OfCampaign returns the chat that was used last, or ErrNotFound.
	OfCampaign(ctx context.Context, campaignID int64) (Chat, error)
	// Unfinished returns the newest chats without a campaign first, at most limit.
	Unfinished(ctx context.Context, limit int) ([]Chat, error)
}

var validID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Check says what is wrong with a chat from the page.
func Check(c Chat) error {
	if !validID.MatchString(c.ID) {
		return errors.New("the chat id must have 32 characters from 0-9 and a-f")
	}
	if len(c.Messages) == 0 {
		return errors.New("messages is empty")
	}
	for i, m := range c.Messages {
		if m.From != Marketer && m.From != Assistant {
			return fmt.Errorf("message %d is from %q, which is unknown", i+1, m.From)
		}
		if strings.TrimSpace(m.Text) == "" {
			return fmt.Errorf("message %d has no text", i+1)
		}
		// PostgreSQL can't save this character.
		if strings.ContainsRune(m.Text, 0) {
			return fmt.Errorf("message %d has a character that can't be saved", i+1)
		}
		if m.Unanswered != "" && m.Unanswered != Stopped && m.Unanswered != Failed {
			return fmt.Errorf("message %d has the unknown reason %q", i+1, m.Unanswered)
		}
	}
	return nil
}
