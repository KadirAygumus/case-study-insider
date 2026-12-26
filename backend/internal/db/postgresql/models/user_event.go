package models

import "time"

// UserEvent is something a user did in the shop: a cart add or a purchase.
type UserEvent struct {
	ID         int64
	UserID     int64
	Type       string
	OccurredAt time.Time
}
