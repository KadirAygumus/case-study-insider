package migrations_test

import (
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/migrations"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
)

func TestRunTwiceKeepsData(t *testing.T) {
	db := testdb.New(t)
	if _, err := testdb.AddUser(db, "ayse@example.com", "+999000000001"); err != nil {
		t.Fatalf("add user: %v", err)
	}

	if err := migrations.Run(t.Context(), db); err != nil {
		t.Fatalf("second Run() error = %v", err)
	}

	var users int64
	if err := db.Table("users").Count(&users).Error; err != nil {
		t.Fatal(err)
	}
	if users != 1 {
		t.Errorf("users after the second Run() = %d, want 1", users)
	}
}

func TestMigrationsCanBeUndone(t *testing.T) {
	db := testdb.New(t)
	migrator, err := migrations.NewMigrator(db)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := migrator.DownTo(t.Context(), 0); err != nil {
		t.Fatalf("undo migrations: %v", err)
	}

	// This fails if undoing left a table behind.
	if err := migrations.Run(t.Context(), db); err != nil {
		t.Errorf("Run() after undoing: error = %v, want nil", err)
	}
}
