package delivery

import (
	"context"
	"time"
)

// Provider is a company that delivers messages.
type Provider interface {
	// Send tries once. It never repeats a request by itself, because that would
	// bypass the rate limit.
	Send(ctx context.Context, o Outgoing) Answer
}

// Providers has the company for each channel. It can be the same one for both.
type Providers struct {
	SMS   Provider
	Email Provider
}

// Outgoing is a message with the address it goes to.
type Outgoing struct {
	// Key is the same for every attempt, so that the provider can recognize a
	// message it has already sent.
	Key     string
	Channel Channel
	To      string
	Subject string
	Body    string
}

// Answer is what one attempt told us.
type Answer struct {
	Kind   AnswerKind
	Reason string // empty when the message was accepted
	// RetryAfter is how long the provider wants us to wait, after TooMany.
	RetryAfter time.Duration
}

type AnswerKind string

const (
	Accepted AnswerKind = "accepted"
	// Rejected means that trying again is pointless.
	Rejected AnswerKind = "rejected"
	// Unclear means that it failed or that no answer came. The message may have been
	// sent, so the next attempt needs the same key.
	Unclear AnswerKind = "unclear"
	TooMany AnswerKind = "too_many"
	// Unreachable means that the request never got to the provider.
	Unreachable AnswerKind = "unreachable"
)
