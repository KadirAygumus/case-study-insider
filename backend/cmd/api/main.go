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
	"github.com/KadirAygumus/case-study-insider/backend/internal/config"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/queries"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	databaseURL, err := config.DatabaseURL()
	if err != nil {
		return err
	}
	llmSettings, err := config.LoadLLM()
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

	// Docker stops a container with SIGTERM. Cancelling the context lets
	// requests that are already running finish first.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	start := echo.StartConfig{
		Address:         config.HTTPAddr(),
		HideBanner:      true,
		GracefulTimeout: 5 * time.Second,
	}
	people := queries.NewAudienceStore(db)
	llm := chooseLLM(llmSettings)
	slog.Info("llm chosen", "llm", llm.Name())
	assistant := composer.New(llm, people, composer.Limits{Counts: llmSettings.MaxCounts, Questions: llmSettings.MaxQuestions}).
		WithScreener(chooseScreener(llmSettings))
	api := server.New(server.Parts{
		DB:         sqlDB,
		People:     people,
		Assistant:  assistant,
		Campaigns:  queries.NewCampaignStore(db),
		Chats:      queries.NewChatStore(db),
		Deliveries: queries.NewDeliveryStore(db),
	})
	if err := start.Start(ctx, api); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// chooseLLM uses the mock without an API key, so the app always works. Turning the
// AI off does the same with a key, so that testing costs nothing.
func chooseLLM(settings config.LLM) composer.LLM {
	if !settings.Enabled || settings.APIKey == "" {
		return mock.LLM{WordPause: 40 * time.Millisecond}
	}
	return claude.New(settings.APIKey, settings.Model, settings.Effort)
}

// chooseScreener returns nil when the check of the requests is off.
func chooseScreener(settings config.LLM) composer.LLM {
	if !settings.ScreenEnabled {
		return nil
	}
	settings.Model, settings.Effort = settings.ScreenModel, config.ScreenEffort
	return chooseLLM(settings)
}
