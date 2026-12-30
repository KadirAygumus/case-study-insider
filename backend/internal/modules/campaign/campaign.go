// Package campaign keeps the campaigns that marketers save. A campaign is a draft
// until someone approves it.
package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

// Details is what a marketer can edit. Both parts passed their guardrail.
type Details struct {
	Rule    segment.Rule
	Content content.Content
}

type Campaign struct {
	ID int64
	// Version goes up with every edit.
	Version int
	Details
	CreatedAt  time.Time
	ApprovedAt *time.Time // nil for a draft
}

var (
	ErrNotFound = errors.New("campaign not found")
	// ErrChanged means that someone else saved the campaign in the meantime.
	ErrChanged  = errors.New("the campaign was changed in the meantime")
	ErrApproved = errors.New("the campaign is already approved")
	ErrNobody   = errors.New("nobody can be reached: no one matches the audience and agreed to the channels")
)

// Store is what this module needs from the database.
type Store interface {
	// Create saves a new draft. If the key was used before, it changes nothing and
	// returns the campaign that was saved then. An empty key is never the same.
	Create(ctx context.Context, key string, d Details) (Campaign, error)
	// Update only changes a draft that still has this version. It returns
	// ErrNotFound, ErrChanged or ErrApproved otherwise.
	Update(ctx context.Context, id int64, version int, d Details) (Campaign, error)
	Get(ctx context.Context, id int64) (Campaign, error)
	// Latest returns the newest campaigns first, at most limit.
	Latest(ctx context.Context, limit int) ([]Campaign, error)
	// LastApproved returns the campaigns that were approved last first, at most limit.
	LastApproved(ctx context.Context, limit int) ([]Campaign, error)
	// Approve puts the campaign's messages in the queue. Everything is saved together
	// or not at all. Approving the same version again changes nothing and returns the
	// approved campaign. It can return ErrNotFound, ErrChanged or ErrNobody.
	Approve(ctx context.Context, id int64, version int) (Campaign, error)
}

// Check runs both guardrails, because the marketer may have edited everything. Its
// error lists every problem, one per line.
func Check(rule json.RawMessage, draft content.Draft) (Details, error) {
	var problems []error
	var checked Details
	var err error
	if len(rule) == 0 {
		problems = append(problems, errors.New("rule is missing"))
	} else if checked.Rule, err = segment.ParseRule(rule); err != nil {
		problems = append(problems, err)
	}
	if checked.Content, err = content.New(draft); err != nil {
		problems = append(problems, err)
	}
	if len(problems) > 0 {
		return Details{}, errors.Join(problems...)
	}
	return checked, nil
}
