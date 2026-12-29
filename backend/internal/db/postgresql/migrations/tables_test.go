package migrations_test

import (
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
)

func TestConsentIsOffUnlessGiven(t *testing.T) {
	db := testdb.New(t)
	if _, err := testdb.AddUser(db, "ayse@example.com", "+999000000001"); err != nil {
		t.Fatalf("add user: %v", err)
	}

	var withoutConsent int64
	err := db.Table("users").Where("NOT sms_opt_in AND NOT email_opt_in").Count(&withoutConsent).Error
	if err != nil {
		t.Fatal(err)
	}
	if withoutConsent != 1 {
		t.Errorf("users without consent = %d, want 1", withoutConsent)
	}
}

// Two users with the same email or phone would mean one person is messaged twice.
func TestContactBelongsToOneUser(t *testing.T) {
	db := testdb.New(t)
	if _, err := testdb.AddUser(db, "ayse@example.com", "+999000000001"); err != nil {
		t.Fatalf("add user: %v", err)
	}

	tests := []struct {
		name       string
		email      string
		phone      string
		constraint string
	}{
		{"same email", "ayse@example.com", "+999000000002", "users_email_key"},
		{"same email in capitals", "AYSE@example.com", "+999000000002", "users_email_check"},
		{"same phone", "mehmet@example.com", "+999000000001", "users_phone_key"},
		{"same phone with spaces", "mehmet@example.com", "+999 000 000 001", "users_phone_check"},
		{"different contact", "mehmet@example.com", "+999000000002", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := testdb.AddUser(db, tt.email, tt.phone)
			checkConstraint(t, err, tt.constraint)
		})
	}
}

func TestEventNeedsKnownTypeAndUser(t *testing.T) {
	db := testdb.New(t)
	userID, err := testdb.AddUser(db, "ayse@example.com", "+999000000001")
	if err != nil {
		t.Fatalf("add user: %v", err)
	}

	tests := []struct {
		name       string
		userID     int64
		eventType  string
		constraint string
	}{
		{"cart add", userID, "cart_add", ""},
		{"purchase", userID, "purchase", ""},
		{"unknown type", userID, "refund", "user_events_type_check"},
		{"unknown user", userID + 1, "purchase", "user_events_user_id_fkey"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := db.Exec("INSERT INTO user_events (user_id, type, occurred_at) VALUES (?, ?, now())",
				tt.userID, tt.eventType).Error
			checkConstraint(t, err, tt.constraint)
		})
	}
}

func TestMessageRules(t *testing.T) {
	db := testdb.New(t)
	userID, err := testdb.AddUser(db, "ayse@example.com", "+999000000001")
	if err != nil {
		t.Fatalf("add user: %v", err)
	}
	if err := testdb.AddCampaign(db, 1); err != nil {
		t.Fatal(err)
	}
	token := "token"

	tests := []struct {
		name       string
		campaignID int64
		userID     int64
		channel    string
		status     string
		reason     string
		claim      *string
		constraint string
	}{
		{"queued SMS", 1, userID, "sms", "queued", "", nil, ""},
		{"the same SMS again", 1, userID, "sms", "queued", "", nil, "messages_once_per_person"},
		{"email to the same person", 1, userID, "email", "sending", "", &token, ""},
		{"unknown campaign", 2, userID, "sms", "queued", "", nil, "messages_campaign_id_fkey"},
		{"unknown user", 1, userID + 1, "sms", "queued", "", nil, "messages_user_id_fkey"},
		{"unknown channel", 1, userID, "push", "queued", "", nil, "messages_channel_check"},
		{"unknown status", 1, userID, "sms", "lost", "", nil, "messages_status_check"},
		{"sending without a worker", 1, userID, "sms", "sending", "", nil, "messages_claimed_while_sending"},
		{"sent but still claimed", 1, userID, "sms", "sent", "", &token, "messages_claimed_while_sending"},
		{"skipped without a reason", 1, userID, "sms", "skipped", "", nil, "messages_reason_given"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := db.Exec(`INSERT INTO messages (campaign_id, user_id, channel, subject, body, status, reason, claim)
				VALUES (?, ?, ?, '', 'Merhaba', ?, ?, ?)`, tt.campaignID, tt.userID, tt.channel, tt.status, tt.reason, tt.claim).Error
			checkConstraint(t, err, tt.constraint)
		})
	}
}

// checkConstraint expects err to come from the named constraint, or to be nil
// when the name is empty.
func checkConstraint(t *testing.T, err error, name string) {
	t.Helper()
	if name == "" {
		if err != nil {
			t.Errorf("error = %v, want nil", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), `"`+name+`"`) {
		t.Errorf("error = %v, want a violation of %s", err, name)
	}
}
