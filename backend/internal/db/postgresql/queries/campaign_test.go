package queries

import (
	"errors"
	"math"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/campaign"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
)

var emailDraft = content.Draft{Channels: content.EmailOnly, EmailSubject: "Konu", EmailBody: "Selam {{first_name}}\n\"%30\""}

func TestCampaignIsSavedCompletely(t *testing.T) {
	store := NewCampaignStore(testdb.New(t))
	details := checked(t, "Bursa", emailDraft)

	created, err := store.Create(t.Context(), details)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID == 0 || created.Version != 1 || created.ApprovedAt != nil || time.Since(created.CreatedAt).Abs() > time.Minute {
		t.Errorf("Create() = %+v, want a new draft with version 1", created)
	}
	got, err := store.Get(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	for _, c := range []campaign.Campaign{created, got} {
		if !reflect.DeepEqual(c.Rule.Conditions(), details.Rule.Conditions()) || c.Content.Draft() != emailDraft {
			t.Errorf("got %+v with %+v", c.Rule.Conditions(), c.Content.Draft())
		}
	}
	if !got.CreatedAt.Equal(created.CreatedAt) || got.ID != created.ID || got.Version != 1 {
		t.Errorf("Get() = %+v, want %+v", got, created)
	}
}

func TestEditReplacesEverythingInOneCampaign(t *testing.T) {
	store := NewCampaignStore(testdb.New(t))
	first := create(t, store)
	other := create(t, store)
	sms := content.Draft{Channels: content.SMSOnly, SMS: "Kısa"}

	got, err := store.Update(t.Context(), first.ID, 1, checked(t, "Ankara", sms))
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	saved, err := store.Get(t.Context(), first.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []campaign.Campaign{got, saved} {
		// The email texts are gone, because this channel isn't used anymore.
		if c.ID != first.ID || c.Version != 2 || c.Content.Draft() != sms || c.Rule.Conditions()[0].Values[0] != "Ankara" ||
			!c.CreatedAt.Equal(first.CreatedAt) {
			t.Errorf("after the edit: %+v", c)
		}
	}
	if untouched, err := store.Get(t.Context(), other.ID); err != nil || untouched.Version != 1 || untouched.Content.Draft() != emailDraft {
		t.Errorf("the other campaign is %+v, %v", untouched, err)
	}
}

func TestEditIsRefused(t *testing.T) {
	db := testdb.New(t)
	store := NewCampaignStore(db)
	draft, approved := create(t, store), create(t, store)
	if err := db.Exec("UPDATE campaigns SET approved_at = now() WHERE id = ?", approved.ID).Error; err != nil {
		t.Fatal(err)
	}
	details := checked(t, "Ankara", content.Draft{Channels: content.SMSOnly, SMS: "Kısa"})

	for _, tt := range []struct {
		name    string
		id      int64
		version int
		want    error
	}{
		{"old version", draft.ID, 0, campaign.ErrChanged},
		{"huge version", draft.ID, math.MaxInt64, campaign.ErrChanged},
		{"approved", approved.ID, 1, campaign.ErrApproved},
		{"approved with an old version", approved.ID, 0, campaign.ErrApproved},
		{"unknown", approved.ID + 1, 1, campaign.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := store.Update(t.Context(), tt.id, tt.version, details); !errors.Is(err, tt.want) {
				t.Errorf("Update() = %+v, %v, want %v", got, err, tt.want)
			}
		})
	}
	for _, id := range []int64{draft.ID, approved.ID} {
		if got, err := store.Get(t.Context(), id); err != nil || got.Version != 1 || got.Content.Draft() != emailDraft {
			t.Errorf("campaign %d is %+v, %v, want it unchanged", id, got, err)
		}
	}
	if got, err := store.Get(t.Context(), approved.ID); err != nil || got.ApprovedAt == nil {
		t.Errorf("Get() = %+v, %v, want an approved campaign", got, err)
	}
	if _, err := store.Get(t.Context(), approved.ID+1); !errors.Is(err, campaign.ErrNotFound) {
		t.Errorf("Get() of an unknown campaign: error = %v, want %v", err, campaign.ErrNotFound)
	}
}

// Such as the same campaign in two tabs.
func TestOnlyOneOfTwoEditsWins(t *testing.T) {
	store := NewCampaignStore(testdb.New(t))
	c := create(t, store)
	details := checked(t, "Ankara", emailDraft)
	var saved, refused atomic.Int32
	var tabs sync.WaitGroup
	for range 8 {
		tabs.Go(func() {
			switch _, err := store.Update(t.Context(), c.ID, 1, details); {
			case err == nil:
				saved.Add(1)
			case errors.Is(err, campaign.ErrChanged):
				refused.Add(1)
			default:
				t.Errorf("Update() error = %v", err)
			}
		})
	}
	tabs.Wait()
	if saved.Load() != 1 || refused.Load() != 7 {
		t.Errorf("%d edits saved and %d refused, want 1 and 7", saved.Load(), refused.Load())
	}
}

func create(t *testing.T, store *CampaignStore) campaign.Campaign {
	t.Helper()
	c, err := store.Create(t.Context(), checked(t, "Bursa", emailDraft))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	return c
}

func checked(t *testing.T, city string, draft content.Draft) campaign.Details {
	t.Helper()
	rule, err := segment.NewRule([]segment.Condition{
		{Field: segment.City, Op: segment.In, Values: []string{city}},
		{Field: segment.Purchase, Op: segment.NotWithinDays, Days: 30},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkedContent, err := content.New(draft)
	if err != nil {
		t.Fatal(err)
	}
	return campaign.Details{Rule: rule, Content: checkedContent}
}
