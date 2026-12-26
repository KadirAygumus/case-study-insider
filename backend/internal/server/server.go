// Package server defines the HTTP routes and handlers.
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/KadirAygumus/case-study-insider/backend/internal/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/composer"
)

const healthTimeout = 2 * time.Second

// Pinger is the part of *sql.DB that the health check needs.
type Pinger interface {
	PingContext(ctx context.Context) error
}

func New(db Pinger, people audience.Store, campaigns *composer.Composer) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/health", health(db))
	e.POST("/segments/preview", previewSegment(people))
	e.POST("/campaigns/compose", composeCampaign(campaigns))
	return e
}

// health reports 503 when the database can't be reached. The cause is logged
// and not returned, because it can contain connection details.
func health(db Pinger) echo.HandlerFunc {
	return func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), healthTimeout)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			c.Logger().Error("health check failed", "error", err)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		}
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	}
}
