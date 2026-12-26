// Package postgresql opens the PostgreSQL connection. The folders below it have the
// migrations, the models and the queries.
package postgresql

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Open prepares a connection pool without connecting yet. The API can then
// start while PostgreSQL is down and report that through its health check.
func Open(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	return db, nil
}
