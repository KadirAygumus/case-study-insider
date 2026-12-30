package queries

import (
	"errors"
	"sync"
	"testing"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

var smsFirst = content.Draft{Channels: content.SMSFirst, SMS: "Merhaba {{first_name}}", EmailSubject: "Konu", EmailBody: "Selam {{first_name}}"}

func TestApprovalQueuesTheRightMessages(t *testing.T) {
	db := testdb.New(t)
	addPerson(t, db, person{city: "Bursa", sms: true, email: true})
	addPerson(t, db, person{city: "Bursa", email: true})
	addPerson(t, db, person{city: "Bursa"})
	addPerson(t, db, person{city: "Ankara", sms: true, email: true})
	addPerson(t, db, person{city: "Bursa", sms: true, purchase: daysAgo(1)})
	other := createDraft(t, db, smsFirst)
	c := createDraft(t, db, smsFirst)

	approved, err := NewCampaignStore(db).Approve(t.Context(), c.ID, 1)
	if err != nil {
		t.Fatalf("Approve() error = %v", err)
	}
	if approved.ApprovedAt == nil || approved.ID != c.ID || approved.Version != 1 || approved.Content.Draft() != smsFirst {
		t.Errorf("Approve() = %+v, want the approved campaign", approved)
	}

	messages := messagesOf(t, db)
	if len(messages) != 2 {
		t.Fatalf("%d messages, want 2: %+v", len(messages), messages)
	}
	sms, email := messages[0], messages[1]
	if sms.UserID != 1 || sms.Channel != "sms" || sms.Body != "Merhaba Ayşe" || sms.Status != "queued" || sms.CampaignID != c.ID {
		t.Errorf("first message = %+v", sms)
	}
	if email.UserID != 2 || email.Channel != "email" || email.Subject != "Konu" || email.Body != "Selam Ayşe" {
		t.Errorf("second message = %+v", email)
	}
	if got := claim(t, db, delivery.SMS, 10); len(got) != 1 {
		t.Errorf("a worker gets %d SMS, want 1", len(got))
	}
	if untouched := read(t, db, other.ID); untouched.ApprovedAt != nil {
		t.Error("another campaign was approved too")
	}
}

// The people who match are read in parts.
func TestApprovalReachesEveryoneInALargeAudience(t *testing.T) {
	db := testdb.New(t)
	err := db.Exec(`INSERT INTO users (first_name, last_name, email, phone, city, sms_opt_in)
		SELECT 'Ayşe', 'Yılmaz', 'user' || n || '@example.com', '+999' || lpad(n::text, 9, '0'), 'Bursa', true
		FROM generate_series(1, 2500) n`).Error
	if err != nil {
		t.Fatal(err)
	}
	approve(t, db, createDraft(t, db, smsFirst))
	if got := countRows(t, db, "messages"); got != 2500 {
		t.Errorf("%d messages, want 2500", got)
	}
}

// Such as a double click, or a click after the answer got lost.
func TestApprovingTwiceQueuesOnce(t *testing.T) {
	db := testdb.New(t)
	addPerson(t, db, person{city: "Bursa", sms: true})
	c := createDraft(t, db, smsFirst)
	store := NewCampaignStore(db)

	var clicks sync.WaitGroup
	answers := make([]campaign.Campaign, 8)
	for i := range answers {
		clicks.Go(func() {
			var err error
			if answers[i], err = store.Approve(t.Context(), c.ID, 1); err != nil {
				t.Errorf("Approve() error = %v", err)
			}
		})
	}
	clicks.Wait()
	// Someone who joins the audience later doesn't get a message.
	addPerson(t, db, person{city: "Bursa", sms: true})
	answers = append(answers, approve(t, db, c))

	saved := read(t, db, c.ID)
	if saved.ApprovedAt == nil {
		t.Fatal("the campaign isn't approved")
	}
	for _, got := range answers {
		if got.ApprovedAt == nil || !got.ApprovedAt.Equal(*saved.ApprovedAt) {
			t.Errorf("an answer has approval time %v, want %v", got.ApprovedAt, saved.ApprovedAt)
		}
	}
	if got := countRows(t, db, "messages"); got != 1 {
		t.Errorf("%d messages, want 1", got)
	}
}

func TestApprovalIsRefused(t *testing.T) {
	db := testdb.New(t)
	longName := content.Draft{Channels: content.EmailOnly, EmailSubject: "{{first_name}}", EmailBody: "Selam"}
	addPerson(t, db, person{city: "Bursa", email: true})
	if err := db.Exec("UPDATE users SET first_name = repeat('a', 81)").Error; err != nil {
		t.Fatal(err)
	}
	draft := createDraft(t, db, emailDraft)
	smsOnly := createDraft(t, db, content.Draft{Channels: content.SMSOnly, SMS: "Merhaba"})
	onlySkipped := createDraft(t, db, longName)

	for _, tt := range []struct {
		name    string
		id      int64
		version int
		want    error
	}{
		{"old version", draft.ID, 0, campaign.ErrChanged},
		{"unknown", 99, 1, campaign.ErrNotFound},
		{"nobody agreed to the channel", smsOnly.ID, 1, campaign.ErrNobody},
		{"every message is skipped", onlySkipped.ID, 1, campaign.ErrNobody},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := NewCampaignStore(db).Approve(t.Context(), tt.id, tt.version); !errors.Is(err, tt.want) {
				t.Errorf("Approve() = %+v, %v, want %v", got, err, tt.want)
			}
		})
	}
	for _, id := range []int64{draft.ID, smsOnly.ID, onlySkipped.ID} {
		if read(t, db, id).ApprovedAt != nil {
			t.Errorf("campaign %d is approved", id)
		}
	}
	if got := countRows(t, db, "messages"); got != 0 {
		t.Errorf("%d messages, want 0", got)
	}

	// Asking for another version of an approved campaign isn't a second click.
	approve(t, db, draft)
	if _, err := NewCampaignStore(db).Approve(t.Context(), draft.ID, 2); !errors.Is(err, campaign.ErrChanged) {
		t.Errorf("Approve() with another version: error = %v, want %v", err, campaign.ErrChanged)
	}
}

func TestFailedApprovalLeavesNothingBehind(t *testing.T) {
	db := testdb.New(t)
	// 1,500 people are more than one part, and the last one can't be saved.
	err := db.Exec(`INSERT INTO users (first_name, last_name, email, phone, city, sms_opt_in)
		SELECT 'Ayşe', 'Yılmaz', 'user' || n || '@example.com', '+999' || lpad(n::text, 9, '0'), 'Bursa', true
		FROM generate_series(1, 1500) n`).Error
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("ALTER TABLE messages ADD CONSTRAINT broken CHECK (user_id <> 1500)").Error; err != nil {
		t.Fatal(err)
	}
	c := createDraft(t, db, smsFirst)

	if _, err := NewCampaignStore(db).Approve(t.Context(), c.ID, 1); err == nil {
		t.Fatal("Approve() error = nil, want the database's error")
	}
	if got := countRows(t, db, "messages"); got != 0 || read(t, db, c.ID).ApprovedAt != nil {
		t.Errorf("%d messages and approval time %v left behind", got, read(t, db, c.ID).ApprovedAt)
	}

	if err := db.Exec("ALTER TABLE messages DROP CONSTRAINT broken").Error; err != nil {
		t.Fatal(err)
	}
	approve(t, db, c)
	if got := countRows(t, db, "messages"); got != 1500 {
		t.Errorf("%d messages after trying again, want 1500", got)
	}
}

// Whichever comes first wins, and people only get a text that was approved.
func TestEditDuringApproval(t *testing.T) {
	db := testdb.New(t)
	addPerson(t, db, person{city: "Bursa", sms: true})
	store := NewCampaignStore(db)
	edited := checked(t, "Bursa", content.Draft{Channels: content.SMSOnly, SMS: "Yeni"})

	for range 20 {
		c := createDraft(t, db, content.Draft{Channels: content.SMSOnly, SMS: "Eski"})
		var approveErr, editErr error
		var both sync.WaitGroup
		both.Go(func() { _, approveErr = store.Approve(t.Context(), c.ID, 1) })
		both.Go(func() { _, editErr = store.Update(t.Context(), c.ID, 1, edited) })
		both.Wait()

		var bodies []string
		if err := db.Model(&models.Message{}).Where("campaign_id = ?", c.ID).Pluck("body", &bodies).Error; err != nil {
			t.Fatal(err)
		}
		approvalWon := approveErr == nil && errors.Is(editErr, campaign.ErrApproved) && len(bodies) == 1 && bodies[0] == "Eski"
		editWon := errors.Is(approveErr, campaign.ErrChanged) && editErr == nil && len(bodies) == 0
		if !approvalWon && !editWon {
			t.Fatalf("approval: %v, edit: %v, messages: %q", approveErr, editErr, bodies)
		}
	}
}

// createDraft is for people in Bursa who bought nothing in the last 30 days.
func createDraft(t *testing.T, db *gorm.DB, draft content.Draft) campaign.Campaign {
	t.Helper()
	c, err := NewCampaignStore(db).Create(t.Context(), "", checked(t, "Bursa", draft))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	return c
}

func approve(t *testing.T, db *gorm.DB, c campaign.Campaign) campaign.Campaign {
	t.Helper()
	approved, err := NewCampaignStore(db).Approve(t.Context(), c.ID, c.Version)
	if err != nil {
		t.Fatalf("Approve() error = %v", err)
	}
	return approved
}

func read(t *testing.T, db *gorm.DB, id int64) campaign.Campaign {
	t.Helper()
	c, err := NewCampaignStore(db).Get(t.Context(), id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	return c
}

func messagesOf(t *testing.T, db *gorm.DB) []models.Message {
	t.Helper()
	var messages []models.Message
	if err := db.Order("user_id, channel").Find(&messages).Error; err != nil {
		t.Fatal(err)
	}
	return messages
}
