package queries

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/chat"
)

// ChatStore runs the queries of the chat module.
type ChatStore struct {
	db *gorm.DB
}

var _ chat.Store = (*ChatStore)(nil)

func NewChatStore(db *gorm.DB) *ChatStore {
	return &ChatStore{db: db}
}

func (s *ChatStore) Save(ctx context.Context, c chat.Chat) error {
	messages, err := json.Marshal(c.Messages)
	if err != nil {
		return fmt.Errorf("messages as JSON: %w", err)
	}
	replace := clause.OnConflict{
		Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"messages": gorm.Expr("excluded.messages"),
			// A late save may not know about the campaign yet.
			"campaign_id": gorm.Expr("COALESCE(excluded.campaign_id, chats.campaign_id)"),
			"updated_at":  gorm.Expr("now()"),
		}),
	}
	row := models.Chat{ID: c.ID, CampaignID: c.CampaignID, Messages: string(messages)}
	err = s.db.WithContext(ctx).Clauses(replace).Omit("CreatedAt", "UpdatedAt").Create(&row).Error
	if translator, ok := s.db.Dialector.(gorm.ErrorTranslator); ok && errors.Is(translator.Translate(err), gorm.ErrForeignKeyViolated) {
		return fmt.Errorf("chat %s: %w", c.ID, chat.ErrUnknownCampaign)
	}
	if err != nil {
		return fmt.Errorf("save chat %s: %w", c.ID, err)
	}
	return nil
}

func (s *ChatStore) Get(ctx context.Context, id string) (chat.Chat, error) {
	return oneChat(s.db.WithContext(ctx).Where("id = ?", id))
}

func (s *ChatStore) OfCampaign(ctx context.Context, campaignID int64) (chat.Chat, error) {
	return oneChat(s.db.WithContext(ctx).Where("campaign_id = ?", campaignID).Order("updated_at DESC"))
}

func (s *ChatStore) Unfinished(ctx context.Context, limit int) ([]chat.Chat, error) {
	return readChats(s.db.WithContext(ctx).Where("campaign_id IS NULL").Order("created_at DESC, id").Limit(limit))
}

func oneChat(query *gorm.DB) (chat.Chat, error) {
	chats, err := readChats(query.Limit(1))
	if err != nil {
		return chat.Chat{}, err
	}
	if len(chats) == 0 {
		return chat.Chat{}, chat.ErrNotFound
	}
	return chats[0], nil
}

func readChats(query *gorm.DB) ([]chat.Chat, error) {
	var rows []models.Chat
	if err := query.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read chats: %w", err)
	}
	chats := make([]chat.Chat, 0, len(rows))
	for _, row := range rows {
		c := chat.Chat{ID: row.ID, CampaignID: row.CampaignID, CreatedAt: row.CreatedAt}
		if err := json.Unmarshal([]byte(row.Messages), &c.Messages); err != nil {
			return nil, fmt.Errorf("messages of chat %s: %w", row.ID, err)
		}
		chats = append(chats, c)
	}
	return chats, nil
}
