// Command worker sends the messages in the queue to the SMS and email providers.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/config"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/queries"
	"github.com/KadirAygumus/case-study-insider/backend/internal/health"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
	"github.com/KadirAygumus/case-study-insider/backend/internal/provider"
)

// PostgreSQL allows 100 connections by default, and the other programs need some.
const maxConnections = 20

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	databaseURL, err := config.DatabaseURL()
	if err != nil {
		return err
	}
	smsURL, err := config.SMSProviderURL()
	if err != nil {
		return err
	}
	emailURL, err := config.EmailProviderURL()
	if err != nil {
		return err
	}
	var speeds delivery.PerSecond
	if speeds.SMS, err = config.SMSPerSecond(); err != nil {
		return err
	}
	if speeds.Email, err = config.EmailPerSecond(); err != nil {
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
	sqlDB.SetMaxOpenConns(maxConnections)
	sqlDB.SetMaxIdleConns(maxConnections)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The worker has no API. This is only for the health check.
	checks := echo.New()
	checks.GET("/health", health.Handler(sqlDB))
	served := make(chan error, 1)
	go func() {
		start := echo.StartConfig{Address: config.HTTPAddr(), HideBanner: true, HidePort: true}
		err := start.Start(ctx, checks)
		// Without the health check nobody would know how the worker is doing.
		stop()
		served <- err
	}()

	// Another company needs its own client next to provider, and is chosen here.
	providers := delivery.Providers{SMS: provider.New(smsURL), Email: provider.New(emailURL)}

	slog.Info("worker started", "sms_provider", smsURL, "email_provider", emailURL,
		"sms_per_second", speeds.SMS, "email_per_second", speeds.Email)
	delivery.NewWorker(queries.NewDeliveryStore(db), providers, speeds).Run(ctx)
	if err := <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	slog.Info("worker stopped")
	return nil
}
