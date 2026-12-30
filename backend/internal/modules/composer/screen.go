package composer

import (
	"context"
	_ "embed"
	"errors"
	"log/slog"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer/tools"
)

// A marketer waits for the campaign, not for this check.
const screenTimeout = 10 * time.Second

//go:embed prompts/screen.md
var screenInstructions string

// WithScreener lets a second model, usually a small one, check every request for
// instructions to the AI. With nil the check is off.
func (c *Composer) WithScreener(screener LLM) *Composer {
	c.screener = screener
	return c
}

type verdict struct {
	suspicious bool
	err        error // why there is no verdict
}

// startScreening checks the request while the other model prepares the campaign, and
// returns a function that waits for the verdict. It only warns, so a check that
// failed doesn't stop the campaign either.
func (c *Composer) startScreening(ctx context.Context, request string) (wait func() verdict) {
	if c.screener == nil {
		return func() verdict { return verdict{} }
	}
	done := make(chan verdict, 1)
	go func() {
		limited, cancel := context.WithTimeout(ctx, c.screenTimeout)
		defer cancel()
		suspicious, err := c.isSuspicious(limited, request)
		if err != nil && ctx.Err() == nil {
			slog.Warn("request not screened", "error", err)
		}
		done <- verdict{suspicious, err}
	}()
	return func() verdict { return <-done }
}

// isSuspicious is false only when the model clearly says no. An honest request gives
// it no reason to refuse, or to skip its only tool.
func (c *Composer) isSuspicious(ctx context.Context, request string) (bool, error) {
	calls, err := c.screener.Start(Task{
		Instructions: screenInstructions,
		Tools:        []tools.Tool{tools.ReportVerdictTool},
		Request:      request,
	}).Next(ctx, Reply{})
	switch {
	case errors.Is(err, ErrRefused):
		return true, nil
	case err != nil:
		return false, err
	}
	for _, call := range calls {
		if !tools.IsHarmless(call.Name, call.Input) {
			return true, nil
		}
	}
	return len(calls) == 0, nil
}
