package postgresql

import (
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"gorm.io/gorm"
)

func TestMigrateTwiceKeepsData(t *testing.T) {
	db := newTestDB(t)
	if _, err := addUser(db, "ayse@example.com", "+999000000001"); err != nil {
		t.Fatalf("add user: %v", err)
	}

	if err := Migrate(t.Context(), db); err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}

	var users int64
	if err := db.Table("users").Count(&users).Error; err != nil {
		t.Fatal(err)
	}
	if users != 1 {
		t.Errorf("users after the second Migrate() = %d, want 1", users)
	}
}

func TestMigrationsCanBeUndone(t *testing.T) {
	db := newTestDB(t)
	migrator, err := newMigrator(db)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := migrator.DownTo(t.Context(), 0); err != nil {
		t.Fatalf("undo migrations: %v", err)
	}

	// This fails if undoing left a table behind.
	if err := Migrate(t.Context(), db); err != nil {
		t.Errorf("Migrate() after undoing: error = %v, want nil", err)
	}
}

func TestConsentIsOffUnlessGiven(t *testing.T) {
	db := newTestDB(t)
	if _, err := addUser(db, "ayse@example.com", "+999000000001"); err != nil {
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
	db := newTestDB(t)
	if _, err := addUser(db, "ayse@example.com", "+999000000001"); err != nil {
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
			_, err := addUser(db, tt.email, tt.phone)
			checkConstraint(t, err, tt.constraint)
		})
	}
}

func TestEventNeedsKnownTypeAndUser(t *testing.T) {
	db := newTestDB(t)
	userID, err := addUser(db, "ayse@example.com", "+999000000001")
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

// addUser leaves out consent, so the table's defaults apply.
func addUser(db *gorm.DB, email, phone string) (id int64, err error) {
	err = db.Raw(`INSERT INTO users (first_name, last_name, email, phone, city)
		VALUES ('Ayşe', 'Yılmaz', ?, ?, 'İstanbul') RETURNING id`, email, phone).Scan(&id).Error
	return id, err
}

// newTestDB returns a migrated database that only the calling test uses, so
// tests can't affect each other. It is dropped when the test ends.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	serverURL := os.Getenv("TEST_DATABASE_URL")
	if serverURL == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}
	server := openForTest(t, serverURL)

	name := "test_" + strings.ToLower(rand.Text())
	if err := server.Exec("CREATE DATABASE " + name).Error; err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		if err := server.Exec("DROP DATABASE " + name).Error; err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})

	u, err := url.Parse(serverURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	db := openForTest(t, u.String())
	if err := Migrate(t.Context(), db); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	return db
}

func openForTest(t *testing.T, url string) *gorm.DB {
	t.Helper()
	db, err := Open(url)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	return db
}
