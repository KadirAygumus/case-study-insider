// Package providerstore is the mock provider's own data. It is apart from the app's
// queries, because with a real provider it would be another company's.
package providerstore

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/KadirAygumus/case-study-insider/backend/internal/mockprovider"
)

type Store struct {
	db *gorm.DB
}

var _ mockprovider.Store = (*Store)(nil)

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Find(ctx context.Context, key string) (mockprovider.Message, bool, error) {
	var row providerMessage
	// Not Take, because it logs an error for every new key.
	found := s.db.WithContext(ctx).Where("idempotency_key = ?", key).Limit(1).Find(&row)
	if found.Error != nil {
		return mockprovider.Message{}, false, fmt.Errorf("find provider message: %w", found.Error)
	}
	if found.RowsAffected == 0 {
		return mockprovider.Message{}, false, nil
	}
	return mockprovider.Message{
		Key:     row.IdempotencyKey,
		Channel: row.Channel,
		To:      row.Recipient,
		Subject: row.Subject,
		Body:    row.Body,
	}, true, nil
}

// Save keeps the first message with this key, even if two arrive at the same time.
func (s *Store) Save(ctx context.Context, m mockprovider.Message) (mockprovider.Message, error) {
	err := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "idempotency_key"}}, DoNothing: true}).
		// The table fills this in.
		Omit("AcceptedAt").
		Create(&providerMessage{
			IdempotencyKey: m.Key,
			Channel:        m.Channel,
			Recipient:      m.To,
			Subject:        m.Subject,
			Body:           m.Body,
		}).Error
	if err != nil {
		return mockprovider.Message{}, fmt.Errorf("save provider message: %w", err)
	}
	saved, _, err := s.Find(ctx, m.Key)
	return saved, err
}
