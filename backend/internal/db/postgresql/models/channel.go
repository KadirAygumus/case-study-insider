package models

import "time"

// Channel is the speed limit and the pauses of SMS or email.
type Channel struct {
	Name        string `gorm:"primaryKey"`
	NextSendAt  time.Time
	PausedUntil time.Time
	NextProbeAt *time.Time
}
