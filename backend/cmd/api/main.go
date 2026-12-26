// Command api serves the campaign composer HTTP API.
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

	"github.com/KadirAygumus/case-study-insider/backend/internal/ai/claude"
	"github.com/KadirAygumus/case-study-insider/backend/internal/ai/mock"
	"github.com/KadirAygumus/case-study-insider/backend/internal/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/config"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/queries"
	"github.com/KadirAygumus/case-study-insider/backend/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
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

	// Docker stops a container with SIGTERM. Cancelling the context lets
	// requests that are already running finish first.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	start := echo.StartConfig{
		Address:         cfg.HTTPAddr,
		HideBanner:      true,
		GracefulTimeout: 5 * time.Second,
	}
	people := queries.NewAudienceStore(db)
	llm := chooseLLM(cfg)
	slog.Info("llm chosen", "llm", llm.Name())
	campaigns := composer.New(llm, people, composer.Limits{Counts: cfg.MaxCounts, Questions: cfg.MaxQuestions})
	if err := start.Start(ctx, server.New(sqlDB, people, campaigns)); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// chooseLLM uses the mock without an API key, so the app always works. Turning the
// AI off does the same with a key, so that testing costs nothing.
func chooseLLM(cfg config.Config) composer.LLM {
	if !cfg.AIEnabled || cfg.AnthropicAPIKey == "" {
		return mock.LLM{}
	}
	return claude.New(cfg.AnthropicAPIKey, cfg.LLMModel, cfg.LLMEffort)
}
