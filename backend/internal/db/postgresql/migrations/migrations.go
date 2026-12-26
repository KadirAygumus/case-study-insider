// Package migrations creates and changes the tables. Each SQL file runs once, in
// the order of its number.
package migrations

import (
	"context"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
	"gorm.io/gorm"
)

//go:embed *.sql
var files embed.FS

// Run creates or updates the tables. It skips files that have already run,
// so calling it again changes nothing.
func Run(ctx context.Context, db *gorm.DB) error {
	migrator, err := newMigrator(db)
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	if _, err := migrator.Up(ctx); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}

func newMigrator(db *gorm.DB) (*goose.Provider, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	return goose.NewProvider(goose.DialectPostgres, sqlDB, files)
}
