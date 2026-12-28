// Command setup prepares the database before the API starts: it creates or updates
// the tables, and adds the fake users the first time.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/config"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/migrations"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/queries"
	"github.com/KadirAygumus/case-study-insider/backend/internal/fakeusers"
)

func main() {
	if err := run(); err != nil {
		slog.Error("setup failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	databaseURL, err := config.DatabaseURL()
	if err != nil {
		return err
	}

	db, err := postgresql.Open(databaseURL)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := migrations.Run(ctx, db); err != nil {
		return err
	}
	added, err := queries.AddFakeUsers(ctx, db, fakeusers.Generate(time.Now()))
	if err != nil {
		return err
	}
	slog.Info("database is ready", "added_fake_users", added)
	return nil
}
