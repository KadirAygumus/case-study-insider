package models

import "time"

type Chat struct {
	ID         string
	CampaignID *int64 // nil until the AI has made a campaign
	Messages   string // JSON
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
