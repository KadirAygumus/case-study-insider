package models

import "time"

// Campaign is a draft until ApprovedAt is set.
type Campaign struct {
	ID           int64
	Version      int
	Rule         string // JSON
	Channels     string
	SMS          string
	EmailSubject string
	EmailBody    string
	CreatedAt    time.Time
	ApprovedAt   *time.Time
	SaveKey      *string // nil when it was saved without a key
}
