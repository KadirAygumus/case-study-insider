package queries

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

// peoplePerPart keeps a large audience from being in memory all at once.
const peoplePerPart = 1000

// Approve is the one place where two modules share a transaction. Without it, a
// crash could leave an approved campaign that never sends.
func (s *CampaignStore) Approve(ctx context.Context, id int64, version int) (campaign.Campaign, error) {
	var approved campaign.Campaign
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock the campaign, so that a second click or an edit waits.
		var row models.Campaign
		found := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Limit(1).Find(&row)
		if found.Error != nil {
			return found.Error
		}
		if found.RowsAffected == 0 {
			return campaign.ErrNotFound
		}
		if row.Version != version {
			return campaign.ErrChanged
		}
		var err error
		if row.ApprovedAt != nil {
			approved, err = newCampaign(row)
			return err
		}

		// 2. Mark it as approved.
		if err := tx.Model(&row).Clauses(clause.Returning{}).Update("approved_at", gorm.Expr("now()")).Error; err != nil {
			return err
		}
		if approved, err = newCampaign(row); err != nil {
			return err
		}

		// 3. Queue the messages. With nobody to reach, the error also undoes step 2.
		queued, err := queueMessages(ctx, tx, approved)
		if err == nil && queued == 0 {
			err = campaign.ErrNobody
		}
		return err
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("approve campaign %d: %w", id, err)
	}
	return approved, nil
}

// queueMessages finds the people who match right now, because the audience may have
// changed since the marketer saw it. It returns how many messages will be sent, so
// without the skipped ones.
func queueMessages(ctx context.Context, tx *gorm.DB, c campaign.Campaign) (queued int, err error) {
	matching, err := peopleMatching(tx, c.Rule, time.Now())
	if err != nil {
		return 0, err
	}
	var people []models.User
	err = matching.FindInBatches(&people, peoplePerPart, func(*gorm.DB, int) error {
		var messages []delivery.NewMessage
		for _, p := range people {
			messages = append(messages, delivery.Prepare(c.Content, delivery.Person{
				ID: p.ID, FirstName: p.FirstName, SMSOptIn: p.SMSOptIn, EmailOptIn: p.EmailOptIn,
			})...)
		}
		for _, m := range messages {
			if m.SkipReason == "" {
				queued++
			}
		}
		return NewDeliveryStore(tx).Enqueue(ctx, c.ID, messages)
	}).Error
	return queued, err
}
