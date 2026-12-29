package models

import "time"

// Message is one message to one person on one channel, and its place in the queue.
type Message struct {
	ID             int64
	CampaignID     int64
	UserID         int64
	Channel        string
	Subject        string
	Body           string
	Status         string
	Reason         string
	Attempts       int
	NextAttemptAt  time.Time
	Claim          *string
	CreatedAt      time.Time
	UnclearAttempt bool
}
