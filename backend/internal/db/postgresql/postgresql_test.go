package postgresql

import (
	"os"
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
