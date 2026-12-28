// Package delivery decides which messages a person gets, and what can happen to a
// message in the queue.
package delivery

import (
	"errors"
	"strings"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/message"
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
	ID      int64
	UserID  int64
	Channel Channel
	Subject string
	Body    string
	Attempt int    // 1 for the first attempt
	Claim   string // proves that this worker still has the message
}

// Result is what happened to a message. Queued means trying again after RetryIn.
type Result struct {
	Status  Status
	Reason  string
	RetryIn time.Duration
}

// ErrClaimLost means that the worker no longer has the message, because it took
// too long and another worker may have it. Its result isn't saved.
var ErrClaimLost = errors.New("another worker may have this message")

// Prepare writes the messages that one person gets, only on channels they agreed to.
// "SMS first" and "email first" are about consent: a skipped message isn't replaced
// by one on the other channel.
func Prepare(m message.Message, p Person) []NewMessage {
	d := m.Draft()
	sms, email := p.SMSOptIn, p.EmailOptIn
	switch d.Channels {
	case message.Both:
	case message.SMSOnly:
		email = false
	case message.EmailOnly:
		sms = false
	case message.SMSFirst:
		email = email && !sms
	case message.EmailFirst:
		sms = sms && !email
	default:
		return nil
	}

	withName := func(text string) string {
		return strings.ReplaceAll(text, message.FirstNameVariable, p.FirstName)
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
	draft := message.Draft{Channels: message.SMSOnly, SMS: m.Body}
	if m.Channel == Email {
		draft = message.Draft{Channels: message.EmailOnly, EmailSubject: m.Subject, EmailBody: m.Body}
	}
	if _, err := message.New(draft); err != nil {
		return err.Error()
	}
	return ""
}
