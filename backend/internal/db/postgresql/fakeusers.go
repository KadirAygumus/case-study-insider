package postgresql

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/fakeusers"
)

// PostgreSQL allows 65,535 values in one statement, so rows are added in groups.
const rowsPerInsert = 1000

type userRow struct {
	ID         int64
	FirstName  string
	LastName   string
	Email      string
	Phone      string
	City       string
	SMSOptIn   bool
	EmailOptIn bool
}

func (userRow) TableName() string { return "users" }

type userEventRow struct {
	ID         int64
	UserID     int64
	Type       string
	OccurredAt time.Time
}

func (userEventRow) TableName() string { return "user_events" }

// AddFakeUsers adds the users and their events, unless there are users already.
// It adds everything or nothing, so stopping halfway leaves no partial data.
func AddFakeUsers(ctx context.Context, db *gorm.DB, users []fakeusers.User) (added bool, err error) {
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists bool
		if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM users)").Scan(&exists).Error; err != nil {
			return err
		}
		if exists {
			return nil
		}

		userRows := make([]userRow, len(users))
		for i, user := range users {
			userRows[i] = userRow{
				FirstName:  user.FirstName,
				LastName:   user.LastName,
				Email:      user.Email,
				Phone:      user.Phone,
				City:       user.City,
				SMSOptIn:   user.SMSOptIn,
				EmailOptIn: user.EmailOptIn,
			}
		}
		// This also fills in the IDs, which the events need.
		if err := tx.CreateInBatches(userRows, rowsPerInsert).Error; err != nil {
			return err
		}

		var eventRows []userEventRow
		for i, user := range users {
			for _, event := range user.Events {
				eventRows = append(eventRows, userEventRow{
					UserID:     userRows[i].ID,
					Type:       event.Type,
					OccurredAt: event.OccurredAt,
				})
			}
		}
		if err := tx.CreateInBatches(eventRows, rowsPerInsert).Error; err != nil {
			return err
		}
		added = true
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("add fake users: %w", err)
	}
	return added, nil
}
