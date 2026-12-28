package providerstore

import "time"

// providerMessage is a row in provider_messages: a message that was sent.
type providerMessage struct {
	ID             int64
	IdempotencyKey string
	Channel        string
	Recipient      string
	Subject        string
	Body           string
	AcceptedAt     time.Time
}
