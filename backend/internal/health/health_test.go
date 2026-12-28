package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

type pingFunc func(ctx context.Context) error

func (f pingFunc) PingContext(ctx context.Context) error { return f(ctx) }

func getHealth(db Pinger) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e := echo.New()
	e.GET("/health", Handler(db))
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	return rec
}

func TestHealthReportsOK(t *testing.T) {
	rec := getHealth(pingFunc(func(context.Context) error { return nil }))

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"ok"}` {
		t.Errorf("body = %s", got)
	}
}

func TestHealthReportsUnavailableWithoutLeakingTheCause(t *testing.T) {
	rec := getHealth(pingFunc(func(context.Context) error {
		return errors.New("dial db:5432 as secret-user")
	}))

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"status":"unavailable"}` {
		t.Errorf("body = %s", got)
	}
}

func TestHealthLimitsHowLongItWaits(t *testing.T) {
	getHealth(pingFunc(func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("the ping has no deadline, so a stuck database would block the health check")
		}
		return nil
	}))
}
