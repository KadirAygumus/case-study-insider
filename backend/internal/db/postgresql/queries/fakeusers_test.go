package queries

import (
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/fakeusers"
)

func TestFakeUsersAreAddedOnce(t *testing.T) {
	db := testdb.New(t)
	users := fakeusers.Generate(time.Now())
	events := 0
	for _, user := range users {
		events += len(user.Events)
	}

	for run, wantAdded := range []bool{true, false} {
		added, err := AddFakeUsers(t.Context(), db, users)
		if err != nil {
			t.Fatalf("run %d: AddFakeUsers() error = %v", run+1, err)
		}
		if added != wantAdded {
			t.Errorf("run %d: added = %v, want %v", run+1, added, wantAdded)
		}
		if got := countRows(t, db, "users"); got != len(users) {
			t.Errorf("run %d: %d users, want %d", run+1, got, len(users))
		}
		if got := countRows(t, db, "user_events"); got != events {
			t.Errorf("run %d: %d events, want %d", run+1, got, events)
		}
	}
}

func TestFakeUserIsSavedCompletely(t *testing.T) {
	db := testdb.New(t)
	addedAt := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	users := []fakeusers.User{
		{FirstName: "Ayşe", LastName: "Yılmaz", Email: "ayse@example.com", Phone: "+999000000001", City: "İstanbul", SMSOptIn: true},
		{FirstName: "Mehmet", LastName: "Kaya", Email: "mehmet@example.com", Phone: "+999000000002", City: "Ankara", EmailOptIn: true,
			Events: []fakeusers.Event{{Type: "cart_add", OccurredAt: addedAt}}},
	}

	if _, err := AddFakeUsers(t.Context(), db, users); err != nil {
		t.Fatalf("AddFakeUsers() error = %v", err)
	}

	for _, user := range users {
		var found int64
		err := db.Table("users").Where(`first_name = ? AND last_name = ? AND email = ? AND phone = ?
			AND city = ? AND sms_opt_in = ? AND email_opt_in = ?`, user.FirstName, user.LastName,
			user.Email, user.Phone, user.City, user.SMSOptIn, user.EmailOptIn).Count(&found).Error
		if err != nil {
			t.Fatal(err)
		}
		if found != 1 {
			t.Errorf("%s wasn't saved with every value", user.FirstName)
		}
	}

	var event struct {
		Email      string
		Type       string
		OccurredAt time.Time
	}
	err := db.Raw(`SELECT u.email, e.type, e.occurred_at
		FROM user_events e JOIN users u ON u.id = e.user_id`).Scan(&event).Error
	if err != nil {
		t.Fatal(err)
	}
	if event.Email != "mehmet@example.com" || event.Type != "cart_add" || !event.OccurredAt.Equal(addedAt) {
		t.Errorf("saved event = %+v, want Mehmet's cart_add at %v", event, addedAt)
	}
}

func TestFailedFakeUsersLeaveNothingBehind(t *testing.T) {
	db := testdb.New(t)
	users := []fakeusers.User{{
		FirstName: "Ayşe", LastName: "Yılmaz", Email: "ayse@example.com", Phone: "+999000000001", City: "İstanbul",
		Events: []fakeusers.Event{{Type: "not_an_event", OccurredAt: time.Now()}},
	}}

	if _, err := AddFakeUsers(t.Context(), db, users); err == nil {
		t.Fatal("AddFakeUsers() error = nil, want an error for the unknown event")
	}
	if got := countRows(t, db, "users"); got != 0 {
		t.Errorf("%d users left behind, want 0", got)
	}
}

func TestFakeUsersFitTheExampleRequest(t *testing.T) {
	db := testdb.New(t)
	if _, err := AddFakeUsers(t.Context(), db, fakeusers.Generate(time.Now())); err != nil {
		t.Fatalf("AddFakeUsers() error = %v", err)
	}

	reach := count(t, db, exampleRule)

	// Enough people to be useful in a demo, and four numbers that differ.
	if reach.Matched < 100 || reach.Matched > 500 {
		t.Errorf("matched = %d, want 100 to 500", reach.Matched)
	}
	if !(reach.Matched > reach.Email && reach.Email > reach.SMS && reach.SMS > reach.Both && reach.Both > 0) {
		t.Errorf("reach = %+v, want matched > email > SMS > both > 0", reach)
	}
}

func countRows(t *testing.T, db *gorm.DB, table string) int {
	t.Helper()
	var rows int64
	if err := db.Table(table).Count(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return int(rows)
}
