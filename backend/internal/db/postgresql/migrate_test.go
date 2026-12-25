package postgresql

import "testing"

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
