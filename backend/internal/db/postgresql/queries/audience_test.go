package queries

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
)

// The example from the case brief: people in İstanbul who added something to
// their cart in the last 30 days but didn't buy.
const exampleRule = `
	{"field": "city", "op": "in", "values": ["İstanbul"]},
	{"field": "cart_add", "op": "within_days", "days": 30},
	{"field": "purchase", "op": "not_within_days", "days": 30}`

func TestCountExampleAudience(t *testing.T) {
	db := testdb.New(t)
	start := audience.PeriodStart(time.Now(), 30)

	tests := []struct {
		name   string
		person person
		want   int
	}{
		{"Ayşe never bought", person{city: "İstanbul", cartAdd: daysAgo(5)}, 1},
		{"Mehmet bought after the cart add", person{city: "İstanbul", cartAdd: daysAgo(25), purchase: daysAgo(10)}, 0},
		{"Zeynep bought before the cart add", person{city: "İstanbul", cartAdd: daysAgo(2), purchase: daysAgo(20)}, 0},
		{"old purchase", person{city: "İstanbul", cartAdd: daysAgo(5), purchase: daysAgo(45)}, 1},
		{"old cart add", person{city: "İstanbul", cartAdd: daysAgo(45)}, 0},
		{"no cart add", person{city: "İstanbul"}, 0},
		{"another city", person{city: "Ankara", cartAdd: daysAgo(5)}, 0},
		{"cart add when the period starts", person{city: "İstanbul", cartAdd: start}, 1},
		{"cart add one second too early", person{city: "İstanbul", cartAdd: start.Add(-time.Second)}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Undone after each case, so this person is the only one in the database.
			tx := db.Begin()
			defer tx.Rollback()
			addPerson(t, tx, tt.person)

			if got := count(t, tx, exampleRule).Matched; got != tt.want {
				t.Errorf("Matched = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCountEveryCondition(t *testing.T) {
	db := testdb.New(t)
	addPerson(t, db, person{city: "İzmir", purchase: daysAgo(10)})
	addPerson(t, db, person{city: "Ankara", purchase: daysAgo(60)})
	addPerson(t, db, person{city: "İstanbul", purchase: daysAgo(120)})
	addPerson(t, db, person{city: "İstanbul", cartAdd: daysAgo(3)})
	addPerson(t, db, person{city: "İstanbul", cartAdd: daysAgo(3), purchase: daysAgo(60)})

	tests := []struct {
		name       string
		conditions string
		want       int
	}{
		{"one of several cities", `{"field": "city", "op": "in", "values": ["İzmir", "Ankara"]}`, 2},
		{"bought", `{"field": "purchase", "op": "within_days", "days": 90}`, 3},
		{"didn't buy", `{"field": "purchase", "op": "not_within_days", "days": 90}`, 2},
		{"added to the cart", `{"field": "cart_add", "op": "within_days", "days": 7}`, 2},
		{"didn't add to the cart", `{"field": "cart_add", "op": "not_within_days", "days": 7}`, 3},
		{"bought in the last 90 days but not in the last 30",
			`{"field": "purchase", "op": "within_days", "days": 90},
			 {"field": "purchase", "op": "not_within_days", "days": 30}`, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := count(t, db, tt.conditions).Matched; got != tt.want {
				t.Errorf("Matched = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCountFollowsConsent(t *testing.T) {
	db := testdb.New(t)
	consents := []struct{ sms, email bool }{
		{true, true},
		{true, false}, {true, false}, {true, false},
		{false, true},
		{false, false},
	}
	for _, c := range consents {
		addPerson(t, db, person{city: "İstanbul", cartAdd: daysAgo(5), sms: c.sms, email: c.email})
	}
	// These two agreed to both channels but don't match the rule.
	addPerson(t, db, person{city: "İstanbul", cartAdd: daysAgo(25), purchase: daysAgo(10), sms: true, email: true})
	addPerson(t, db, person{city: "İstanbul", sms: true, email: true})

	want := audience.Reach{Matched: 6, SMS: 4, Email: 2, Both: 1}
	if got := count(t, db, exampleRule); got != want {
		t.Errorf("CountReach() = %+v, want %+v", got, want)
	}
}

// Without conditions the query would match everyone.
func TestCountRefusesAnEmptyRule(t *testing.T) {
	db := testdb.New(t)
	addPerson(t, db, person{city: "İstanbul"})

	reach, err := NewAudienceStore(db).CountReach(t.Context(), segment.Rule{})
	if err == nil {
		t.Errorf("CountReach() = %+v, want an error", reach)
	}
}

func TestCountStopsWhenNobodyIsWaiting(t *testing.T) {
	db := testdb.New(t)
	// Another connection holds the table, so the count gets stuck.
	lock := db.Begin()
	defer lock.Rollback()
	if err := lock.Exec("LOCK TABLE users IN ACCESS EXCLUSIVE MODE").Error; err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := NewAudienceStore(db).CountReach(ctx, parseRule(t, exampleRule))
		result <- err
	}()
	waitForStuckCounts(t, db, 1)

	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("CountReach() error = %v, want %v", err, context.Canceled)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("CountReach() kept running after it was cancelled")
	}
	waitForStuckCounts(t, db, 0)
}

// waitForStuckCounts asks PostgreSQL itself how many counts wait for the lock.
func waitForStuckCounts(t *testing.T, db *gorm.DB, want int) {
	t.Helper()
	var got int
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		err := db.Raw(`SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&got).Error
		if err != nil {
			t.Fatal(err)
		}
		if got == want {
			return
		}
	}
	t.Fatalf("counts waiting in PostgreSQL = %d, want %d", got, want)
}

func count(t *testing.T, db *gorm.DB, conditions string) audience.Reach {
	t.Helper()
	reach, err := NewAudienceStore(db).CountReach(t.Context(), parseRule(t, conditions))
	if err != nil {
		t.Fatalf("CountReach() error = %v", err)
	}
	return reach
}

func parseRule(t *testing.T, conditions string) segment.Rule {
	t.Helper()
	rule, err := segment.ParseRule([]byte(`{"conditions": [` + conditions + `]}`))
	if err != nil {
		t.Fatalf("ParseRule() error = %v", err)
	}
	return rule
}

// person has at most one cart add and one purchase. A zero time means never.
type person struct {
	city     string
	cartAdd  time.Time
	purchase time.Time
	sms      bool
	email    bool
}

func daysAgo(days int) time.Time {
	return time.Now().AddDate(0, 0, -days)
}

func addPerson(t *testing.T, db *gorm.DB, p person) {
	t.Helper()
	var n int64
	if err := db.Table("users").Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	id, err := testdb.AddUser(db, fmt.Sprintf("user%d@example.com", n), fmt.Sprintf("+999%09d", n))
	if err != nil {
		t.Fatalf("add user: %v", err)
	}
	err = db.Exec("UPDATE users SET city = ?, sms_opt_in = ?, email_opt_in = ? WHERE id = ?",
		p.city, p.sms, p.email, id).Error
	if err != nil {
		t.Fatalf("update user: %v", err)
	}

	events := map[segment.Field]time.Time{segment.CartAdd: p.cartAdd, segment.Purchase: p.purchase}
	for field, at := range events {
		if at.IsZero() {
			continue
		}
		err := db.Exec("INSERT INTO user_events (user_id, type, occurred_at) VALUES (?, ?, ?)", id, field, at).Error
		if err != nil {
			t.Fatalf("add %s: %v", field, err)
		}
	}
}
