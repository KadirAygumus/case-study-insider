// Package server defines the HTTP routes and handlers.
package server

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/KadirAygumus/case-study-insider/backend/internal/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/health"
)

func New(db health.Pinger, people audience.Store, campaigns *composer.Composer) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/health", health.Handler(db))
	e.POST("/segments/preview", previewSegment(people))
	e.POST("/campaigns/compose", composeCampaign(campaigns))
	return e
}
