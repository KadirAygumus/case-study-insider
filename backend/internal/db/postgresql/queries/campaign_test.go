package queries

import (
	"errors"
	"math"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
)

var emailDraft = content.Draft{Channels: content.EmailOnly, EmailSubject: "Konu", EmailBody: "Selam {{first_name}}\n\"%30\""}

func TestCampaignIsSavedCompletely(t *testing.T) {
	store := NewCampaignStore(testdb.New(t))
	details := checked(t, "Bursa", emailDraft)

	created, err := store.Create(t.Context(), "", details)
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
	c, err := store.Create(t.Context(), "", checked(t, "Bursa", emailDraft))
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

// The page repeats a save when it got no answer. A second draft could be approved too,
// and then everyone would get the message twice.
func TestSavingAgainWithTheSameKeyReturnsTheSameDraft(t *testing.T) {
	db := testdb.New(t)
	store := NewCampaignStore(db)
	first, err := store.Create(t.Context(), "key-1", checked(t, "Bursa", emailDraft))
	if err != nil {
		t.Fatal(err)
	}

	var tabs sync.WaitGroup
	for range 8 {
		tabs.Go(func() {
			// The marketer may have edited it in the meantime, but this isn't an edit.
			again, err := store.Create(t.Context(), "key-1", checked(t, "Ankara", emailDraft))
			if err != nil || again.ID != first.ID || again.Version != 1 || again.Rule.Conditions()[0].Values[0] != "Bursa" {
				t.Errorf("Create() with the same key = %+v, %v, want the first draft", again, err)
			}
		})
	}
	tabs.Wait()

	other, err := store.Create(t.Context(), "key-2", checked(t, "Bursa", emailDraft))
	if err != nil || other.ID == first.ID {
		t.Errorf("Create() with another key = %+v, %v, want a new draft", other, err)
	}
	if again, err := store.Create(t.Context(), "key-2", checked(t, "Bursa", emailDraft)); err != nil || again.ID != other.ID {
		t.Errorf("Create() with the second key again = %+v, %v, want campaign %d", again, err, other.ID)
	}
	// Without a key, every save is a new draft.
	if a, b := create(t, store), create(t, store); a.ID == b.ID {
		t.Errorf("two saves without a key are both campaign %d", a.ID)
	}
	var rows int64
	if err := db.Table("campaigns").Count(&rows).Error; err != nil || rows != 4 {
		t.Errorf("%d campaigns, %v, want 4", rows, err)
	}
}

func TestSavesAtTheSameTimeMakeOneDraft(t *testing.T) {
	store := NewCampaignStore(testdb.New(t))
	details := checked(t, "Bursa", emailDraft)
	ids := make([]int64, 8)
	var saves sync.WaitGroup
	for i := range ids {
		saves.Go(func() {
			c, err := store.Create(t.Context(), "key", details)
			if err != nil {
				t.Errorf("Create() error = %v", err)
			}
			ids[i] = c.ID
		})
	}
	saves.Wait()
	for _, id := range ids {
		if id == 0 || id != ids[0] {
			t.Fatalf("campaigns %v, want the same one every time", ids)
		}
	}
}

func TestLastApprovedLeavesOutDrafts(t *testing.T) {
	db := testdb.New(t)
	store := NewCampaignStore(db)
	first, second, third := create(t, store), create(t, store), create(t, store)
	create(t, store)
	// The newest campaign isn't the one that was approved last.
	for id, minutesAgo := range map[int64]int{first.ID: 1, second.ID: 3, third.ID: 2} {
		if err := db.Exec("UPDATE campaigns SET approved_at = now() - make_interval(mins => ?) WHERE id = ?", minutesAgo, id).Error; err != nil {
			t.Fatal(err)
		}
	}

	got, err := store.LastApproved(t.Context(), 2)
	if err != nil || len(got) != 2 || got[0].ID != first.ID || got[1].ID != third.ID {
		t.Errorf("LastApproved() = %+v, %v, want campaigns %d and %d", got, err, first.ID, third.ID)
	}
}

func TestLatestCampaignsComeFirst(t *testing.T) {
	db := testdb.New(t)
	store := NewCampaignStore(db)
	if none, err := store.Latest(t.Context(), 2); err != nil || len(none) != 0 {
		t.Fatalf("Latest() without campaigns = %+v, %v", none, err)
	}
	create(t, store)
	second, third := create(t, store), create(t, store)
	if err := db.Exec("UPDATE campaigns SET approved_at = now() WHERE id = ?", second.ID).Error; err != nil {
		t.Fatal(err)
	}

	got, err := store.Latest(t.Context(), 2)
	if err != nil || len(got) != 2 || got[0].ID != third.ID || got[1].ID != second.ID {
		t.Fatalf("Latest() = %+v, %v, want campaigns %d and %d", got, err, third.ID, second.ID)
	}
	if got[0].ApprovedAt != nil || got[1].ApprovedAt == nil || got[0].Content.Draft() != emailDraft {
		t.Errorf("Latest() = %+v, want a complete draft and an approved campaign", got)
	}
}
