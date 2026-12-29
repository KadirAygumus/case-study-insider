package queries

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/delivery"
)

// DeliveryStore is the message queue. It only uses PostgreSQL's clock, so workers
// on machines with different clocks still agree on what is due.
type DeliveryStore struct {
	db *gorm.DB
}

var _ delivery.Store = (*DeliveryStore)(nil)

func NewDeliveryStore(db *gorm.DB) *DeliveryStore {
	return &DeliveryStore{db: db}
}

// Enqueue adds the messages of a campaign. A message that is already there stays
// as it is, so calling this twice doesn't send anything twice.
func (s *DeliveryStore) Enqueue(ctx context.Context, campaignID int64, messages []delivery.NewMessage) error {
	if len(messages) == 0 {
		return nil
	}

	rows := make([]models.Message, len(messages))
	for i, m := range messages {
		status := delivery.Queued
		if m.SkipReason != "" {
			status = delivery.Skipped
		}
		rows[i] = models.Message{
			CampaignID: campaignID,
			UserID:     m.UserID,
			Channel:    string(m.Channel),
			Subject:    m.Subject,
			Body:       m.Body,
			Status:     string(status),
			Reason:     m.SkipReason,
		}
	}
	err := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{OnConstraint: "messages_once_per_person", DoNothing: true}).
		// The table fills these in.
		Omit("NextAttemptAt", "CreatedAt").
		CreateInBatches(rows, rowsPerInsert).Error
	if err != nil {
		return fmt.Errorf("queue messages: %w", err)
	}
	return nil
}

// Claim takes the next messages that are due. No other worker gets them until the
// lease ends. If this worker crashes, another one can take them after that.
func (s *DeliveryStore) Claim(ctx context.Context, channel delivery.Channel, limit int, lease time.Duration) ([]delivery.Message, error) {
	claim := rand.Text()
	var rows []models.Message

	// The rows stay locked until the transaction ends, so nobody can take them
	// between the two steps.
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Find the next messages. SKIP LOCKED passes over those that another
		// worker is taking right now. A message that is still "sending" when it is
		// due belongs to a worker that crashed or is too slow.
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("channel = ?", channel).
			Where("status IN ?", []delivery.Status{delivery.Queued, delivery.Sending}).
			Where("next_attempt_at <= now()").
			Order("next_attempt_at, id").
			Limit(limit).
			Find(&rows).Error
		if err != nil || len(rows) == 0 {
			return err
		}

		// 2. Mark them as taken by this worker.
		ids := make([]int64, len(rows))
		for i, row := range rows {
			ids[i] = row.ID
		}
		return tx.Model(&models.Message{}).Where("id IN ?", ids).Updates(map[string]any{
			"status":          delivery.Sending,
			"claim":           claim,
			"attempts":        gorm.Expr("attempts + 1"),
			"next_attempt_at": fromNow(lease),
		}).Error
	})
	if err != nil {
		return nil, fmt.Errorf("take messages: %w", err)
	}

	messages := make([]delivery.Message, len(rows))
	for i, row := range rows {
		messages[i] = delivery.Message{
			ID:       row.ID,
			UserID:   row.UserID,
			Channel:  delivery.Channel(row.Channel),
			Subject:  row.Subject,
			Body:     row.Body,
			Attempt:  row.Attempts + 1,
			Claim:    claim,
			QueuedAt: row.CreatedAt,
		}
	}
	return messages, nil
}

// Finish saves what happened to a message. It returns delivery.ErrClaimLost, and
// saves nothing, if the worker no longer has the message.
func (s *DeliveryStore) Finish(ctx context.Context, m delivery.Message, r delivery.Result) error {
	attempts := gorm.Expr("attempts")
	if r.Uncounted {
		attempts = gorm.Expr("attempts - 1")
	}
	update := s.db.WithContext(ctx).Model(&models.Message{}).
		Where("id = ? AND claim = ?", m.ID, m.Claim).
		Updates(map[string]any{
			"status":          r.Status,
			"reason":          r.Reason,
			"claim":           nil,
			"attempts":        attempts,
			"next_attempt_at": fromNow(r.RetryIn),
		})
	if update.Error != nil {
		return fmt.Errorf("save result of message %d: %w", m.ID, update.Error)
	}
	if update.RowsAffected == 0 {
		return fmt.Errorf("message %d: %w", m.ID, delivery.ErrClaimLost)
	}
	return nil
}

// fromNow is a moment on PostgreSQL's clock.
func fromNow(d time.Duration) clause.Expr {
	return gorm.Expr("now() + make_interval(secs => ?)", d.Seconds())
}

// Recipient only reads users, which belongs to another module.
func (s *DeliveryStore) Recipient(ctx context.Context, userID int64) (delivery.Recipient, error) {
	var user models.User
	if err := s.db.WithContext(ctx).Take(&user, userID).Error; err != nil {
		return delivery.Recipient{}, fmt.Errorf("find recipient: %w", err)
	}
	return delivery.Recipient{
		Phone:      user.Phone,
		Email:      user.Email,
		SMSOptIn:   user.SMSOptIn,
		EmailOptIn: user.EmailOptIn,
	}, nil
}
