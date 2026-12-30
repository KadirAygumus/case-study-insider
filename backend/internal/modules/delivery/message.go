// Package delivery decides which messages a person gets, and what can happen to a
// message in the queue.
package delivery

import (
	"errors"
	"strings"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
)

type Channel string

const (
	SMS   Channel = "sms"
	Email Channel = "email"
)

type Status string

const (
	Queued  Status = "queued"  // waiting for its first or next attempt
	Sending Status = "sending" // taken by a worker
	Sent    Status = "sent"
	Failed  Status = "failed"
	Skipped Status = "skipped" // we decided not to send it
)

// Person is someone the campaign's segment rule matches.
type Person struct {
	ID         int64
	FirstName  string
	SMSOptIn   bool
	EmailOptIn bool
}

// NewMessage is a message that isn't in the queue yet. With a SkipReason it is
// saved but never sent.
type NewMessage struct {
	UserID     int64
	Channel    Channel
	Subject    string
	Body       string
	SkipReason string
}

// Message is one that a worker has taken from the queue. ID stays the same for
// every attempt.
type Message struct {
	ID       int64
	UserID   int64
	Channel  Channel
	Subject  string
	Body     string
	Attempt  int       // 1 for the first attempt
	QueuedAt time.Time // when the campaign was approved
	Claim    string    // proves that this worker still has the message
	SendAt   time.Time // not before this, or the channel would go too fast
	// Probe means that the provider couldn't be reached, and that this one message
	// finds out whether it can be now.
	Probe bool
}

// ClaimRequest says which messages a worker wants, and how fast their channel may go.
type ClaimRequest struct {
	Channel Channel
	Limit   int
	// Lease is how long the worker keeps the messages.
	Lease time.Duration
	// Gap is the time between two messages, whichever workers send them.
	Gap time.Duration
	// MaxAhead is how far away the next sending time may be. If it is later, the
	// worker gets nothing yet.
	MaxAhead time.Duration
	// ProbeEvery is how often one message is tried while the provider can't be reached.
	ProbeEvery time.Duration
}

// Result is what happened to a message. Queued means trying again after RetryIn.
type Result struct {
	Status  Status
	Reason  string
	RetryIn time.Duration
	// Uncounted gives the attempt back, when it says nothing about the message.
	Uncounted bool
	// Unclear means that the provider may have sent the message, although we don't know.
	Unclear bool
}

// Recipient is where a person can be reached right now, and on which channels they
// still want that.
type Recipient struct {
	Phone      string
	Email      string
	SMSOptIn   bool
	EmailOptIn bool
}

// ErrClaimLost means that the worker no longer has the message, because it took
// too long and another worker may have it. Its result isn't saved.
var ErrClaimLost = errors.New("another worker may have this message")

// Prepare writes the messages that one person gets, only on channels they agreed to.
// "SMS first" and "email first" are about consent: a skipped message isn't replaced
// by one on the other channel.
func Prepare(m content.Content, p Person) []NewMessage {
	d := m.Draft()
	sms, email := p.SMSOptIn, p.EmailOptIn
	switch d.Channels {
	case content.Both:
	case content.SMSOnly:
		email = false
	case content.EmailOnly:
		sms = false
	case content.SMSFirst:
		email = email && !sms
	case content.EmailFirst:
		sms = sms && !email
	default:
		return nil
	}

	withName := func(text string) string {
		return strings.ReplaceAll(text, content.FirstNameVariable, p.FirstName)
	}
	var messages []NewMessage
	if sms {
		messages = append(messages, NewMessage{UserID: p.ID, Channel: SMS, Body: withName(d.SMS)})
	}
	if email {
		messages = append(messages, NewMessage{
			UserID: p.ID, Channel: Email, Subject: withName(d.EmailSubject), Body: withName(d.EmailBody),
		})
	}
	for i := range messages {
		messages[i].SkipReason = problemWith(messages[i])
	}
	return messages
}

// problemWith checks the text again now that it has the name. A long name can make
// it too long, and we don't cut a text that the marketer approved.
func problemWith(m NewMessage) string {
	draft := content.Draft{Channels: content.SMSOnly, SMS: m.Body}
	if m.Channel == Email {
		draft = content.Draft{Channels: content.EmailOnly, EmailSubject: m.Subject, EmailBody: m.Body}
	}
	if _, err := content.New(draft); err != nil {
		return err.Error()
	}
	return ""
}
