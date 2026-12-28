// Package health has the health check that every program with an HTTP API uses.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

const timeout = 2 * time.Second

// Pinger is the part of *sql.DB that the health check needs.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// Handler reports 503 when the database can't be reached. The cause is logged
// and not returned, because it can contain connection details.
func Handler(db Pinger) echo.HandlerFunc {
	return func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), timeout)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			c.Logger().Error("health check failed", "error", err)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		}
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	}
}
