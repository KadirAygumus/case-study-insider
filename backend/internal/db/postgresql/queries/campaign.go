package queries

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
)

// CampaignStore runs the queries of the campaign module.
type CampaignStore struct {
	db *gorm.DB
}

var _ campaign.Store = (*CampaignStore)(nil)

func NewCampaignStore(db *gorm.DB) *CampaignStore {
	return &CampaignStore{db: db}
}

func (s *CampaignStore) Create(ctx context.Context, key string, d campaign.Details) (campaign.Campaign, error) {
	rule, err := ruleAsJSON(d.Rule)
	if err != nil {
		return campaign.Campaign{}, err
	}
	draft := d.Content.Draft()
	row := models.Campaign{
		Rule:         rule,
		Channels:     string(draft.Channels),
		SMS:          draft.SMS,
		EmailSubject: draft.EmailSubject,
		EmailBody:    draft.EmailBody,
	}
	if key != "" {
		row.SaveKey = &key
	}
	// The table fills in the version and the date, and Returning reads them. The key is
	// checked in the same step, so two saves at the same time make one draft.
	sameKey := clause.OnConflict{Columns: []clause.Column{{Name: "save_key"}}, DoNothing: true}
	created := s.db.WithContext(ctx).Clauses(sameKey, clause.Returning{}).Omit("Version", "CreatedAt").Create(&row)
	if created.Error != nil {
		return campaign.Campaign{}, fmt.Errorf("save campaign: %w", created.Error)
	}
	if created.RowsAffected == 0 {
		var earlier models.Campaign
		if err := s.db.WithContext(ctx).Where("save_key = ?", key).Take(&earlier).Error; err != nil {
			return campaign.Campaign{}, fmt.Errorf("read the campaign that was saved before: %w", err)
		}
		return newCampaign(earlier)
	}
	return newCampaign(row)
}

// Update checks the version in the same step as it saves, so that only one of two
// edits at the same time wins.
func (s *CampaignStore) Update(ctx context.Context, id int64, version int, d campaign.Details) (campaign.Campaign, error) {
	rule, err := ruleAsJSON(d.Rule)
	if err != nil {
		return campaign.Campaign{}, err
	}
	draft := d.Content.Draft()
	var row models.Campaign
	update := s.db.WithContext(ctx).Model(&row).Clauses(clause.Returning{}).
		Where("id = ? AND version = ? AND approved_at IS NULL", id, version).
		Updates(map[string]any{
			"version":       gorm.Expr("version + 1"),
			"rule":          rule,
			"channels":      draft.Channels,
			"sms":           draft.SMS,
			"email_subject": draft.EmailSubject,
			"email_body":    draft.EmailBody,
		})
	if update.Error != nil {
		return campaign.Campaign{}, fmt.Errorf("save campaign %d: %w", id, update.Error)
	}
	if update.RowsAffected == 1 {
		return newCampaign(row)
	}

	// Nothing was saved, so find out why.
	current, err := s.Get(ctx, id)
	if err != nil {
		return campaign.Campaign{}, err
	}
	if current.ApprovedAt != nil {
		return campaign.Campaign{}, fmt.Errorf("campaign %d: %w", id, campaign.ErrApproved)
	}
	return campaign.Campaign{}, fmt.Errorf("campaign %d: %w", id, campaign.ErrChanged)
}

func (s *CampaignStore) Get(ctx context.Context, id int64) (campaign.Campaign, error) {
	var row models.Campaign
	// Find and not Take, because an unknown campaign isn't an error worth logging.
	found := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&row)
	if found.Error != nil {
		return campaign.Campaign{}, fmt.Errorf("read campaign %d: %w", id, found.Error)
	}
	if found.RowsAffected == 0 {
		return campaign.Campaign{}, fmt.Errorf("campaign %d: %w", id, campaign.ErrNotFound)
	}
	return newCampaign(row)
}

func (s *CampaignStore) Latest(ctx context.Context, limit int) ([]campaign.Campaign, error) {
	return readCampaigns(s.db.WithContext(ctx).Order("id DESC").Limit(limit))
}

func (s *CampaignStore) LastApproved(ctx context.Context, limit int) ([]campaign.Campaign, error) {
	return readCampaigns(s.db.WithContext(ctx).Where("approved_at IS NOT NULL").Order("approved_at DESC, id DESC").Limit(limit))
}

func readCampaigns(query *gorm.DB) ([]campaign.Campaign, error) {
	var rows []models.Campaign
	if err := query.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("read campaigns: %w", err)
	}
	campaigns := make([]campaign.Campaign, 0, len(rows))
	for _, row := range rows {
		saved, err := newCampaign(row)
		if err != nil {
			return nil, err
		}
		campaigns = append(campaigns, saved)
	}
	return campaigns, nil
}

// newCampaign checks a saved campaign again, because the types of the guardrails
// can't be made in any other way.
func newCampaign(row models.Campaign) (campaign.Campaign, error) {
	details, err := campaign.Check(json.RawMessage(row.Rule), content.Draft{
		Channels:     content.Channels(row.Channels),
		SMS:          row.SMS,
		EmailSubject: row.EmailSubject,
		EmailBody:    row.EmailBody,
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("saved campaign %d: %w", row.ID, err)
	}
	return campaign.Campaign{
		ID: row.ID, Version: row.Version, Details: details, CreatedAt: row.CreatedAt, ApprovedAt: row.ApprovedAt,
	}, nil
}

// ruleAsJSON has the form that segment.ParseRule reads.
func ruleAsJSON(rule segment.Rule) (string, error) {
	conditions := rule.Conditions()
	if len(conditions) == 0 {
		return "", errors.New("a rule without conditions would match everyone")
	}
	text, err := json.Marshal(map[string]any{"conditions": conditions})
	return string(text), err
}
