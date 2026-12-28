// Command mockprovider pretends to be the company that delivers SMS and email.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/providerstore"
	"github.com/KadirAygumus/case-study-insider/backend/internal/health"
	"github.com/KadirAygumus/case-study-insider/backend/internal/mockprovider"
)

func main() {
	if err := run(); err != nil {
		slog.Error("mock provider stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := mockprovider.LoadConfig()
	if err != nil {
		return err
	}
	db, err := postgresql.Open(cfg.DatabaseURL)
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

	slog.Info("mock provider goes wrong on purpose", "percent", cfg.Rates)
	api := mockprovider.New(providerstore.New(db), mockprovider.Random(cfg.Rates))
	api.GET("/health", health.Handler(sqlDB))
	// Long enough for the slowest answer.
	start := echo.StartConfig{Address: cfg.HTTPAddr, HideBanner: true, GracefulTimeout: 5 * time.Second}
	if err := start.Start(ctx, api); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
