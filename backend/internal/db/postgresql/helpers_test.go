package postgresql

import (
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"gorm.io/gorm"
)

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

// addUser leaves out consent, so the table's defaults apply.
func addUser(db *gorm.DB, email, phone string) (id int64, err error) {
	err = db.Raw(`INSERT INTO users (first_name, last_name, email, phone, city)
		VALUES ('Ayşe', 'Yılmaz', ?, ?, 'İstanbul') RETURNING id`, email, phone).Scan(&id).Error
	return id, err
}
