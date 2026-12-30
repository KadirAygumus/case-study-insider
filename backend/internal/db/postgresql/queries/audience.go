// Package queries reads and writes the tables. Each module has its own file, and a
// module never writes to another module's tables.
package queries

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
)

// AudienceStore runs the queries of the audience module.
type AudienceStore struct {
	db *gorm.DB
}

var _ audience.Store = (*AudienceStore)(nil)

func NewAudienceStore(db *gorm.DB) *AudienceStore {
	return &AudienceStore{db: db}
}

// CountReach counts the people who match a rule, and how many of them agreed to
// each channel.
func (s *AudienceStore) CountReach(ctx context.Context, rule segment.Rule) (audience.Reach, error) {
	people, err := peopleMatching(s.db.WithContext(ctx), rule, time.Now())
	if err != nil {
		return audience.Reach{}, err
	}

	var reach audience.Reach
	err = people.Select(`count(*) AS matched,
		count(*) FILTER (WHERE sms_opt_in) AS sms,
		count(*) FILTER (WHERE email_opt_in) AS email,
		count(*) FILTER (WHERE sms_opt_in AND email_opt_in) AS both`).Scan(&reach).Error
	if err != nil {
		return audience.Reach{}, fmt.Errorf("count people: %w", err)
	}
	return reach, nil
}

// peopleMatching turns a rule into a query on users. The SQL is written here, and
// the values from the rule are sent separately, so they can't become commands.
func peopleMatching(db *gorm.DB, rule segment.Rule, now time.Time) (*gorm.DB, error) {
	conditions := rule.Conditions()
	if len(conditions) == 0 {
		return nil, errors.New("a rule without conditions would match everyone")
	}

	people := db.Model(&models.User{})
	for _, c := range conditions {
		isEvent := c.Field == segment.CartAdd || c.Field == segment.Purchase
		switch {
		case c.Field == segment.City && c.Op == segment.In:
			people = people.Where("city IN ?", c.Values)
		case isEvent && c.Op == segment.WithinDays:
			people = people.Where("EXISTS (?)", recentEvents(db, c, now))
		case isEvent && c.Op == segment.NotWithinDays:
			people = people.Where("NOT EXISTS (?)", recentEvents(db, c, now))
		default:
			// Skipping the condition would reach the wrong people.
			return nil, fmt.Errorf("no query for %s %s", c.Field, c.Op)
		}
	}
	return people, nil
}

// recentEvents finds a person's cart adds or purchases in the last c.Days days.
func recentEvents(db *gorm.DB, c segment.Condition, now time.Time) *gorm.DB {
	return db.Model(&models.UserEvent{}).Select("1").
		Where("user_id = users.id AND type = ? AND occurred_at >= ?", c.Field, audience.PeriodStart(now, c.Days))
}
