package postgresql

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

func TestOpenConnectsToPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_URL is not set")
	}

	db, err := Open(url)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	var got int
	if err := db.Raw("SELECT 1").Scan(&got).Error; err != nil {
		t.Fatalf("query error = %v", err)
	}
	if got != 1 {
		t.Errorf("SELECT 1 = %d, want 1", got)
	}
}

func TestOpenSucceedsWhenPostgresIsDown(t *testing.T) {
	// Nothing listens on port 1, so any attempt to connect fails.
	db, err := Open("postgres://user:pass@127.0.0.1:1/composer?sslmode=disable")
	if err != nil {
		t.Fatalf("Open() error = %v, want nil", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	if err := sqlDB.PingContext(t.Context()); err == nil {
		t.Error("PingContext() error = nil, want a connection error")
	}
}

// Messages, names and phone numbers are values in our queries.
func TestLoggedQueryHasNoValues(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	db, err := Open(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	for query, reason := range map[string]string{
		"SELECT ?::text FROM missing_table": "missing_table", // fails
		"SELECT ?::text, pg_sleep(0.3)":     "SLOW SQL",
	} {
		logged.Reset()
		db.Exec(query, "Merhaba Ayşe")
		if got := logged.String(); !strings.Contains(got, reason) || strings.Contains(got, "Ayşe") {
			t.Errorf("logged %q, want %q without the value", got, reason)
		}
	}
}
