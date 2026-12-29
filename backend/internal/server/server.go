// Package server defines the HTTP routes and handlers.
package server

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/KadirAygumus/case-study-insider/backend/internal/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/campaign"
	"github.com/KadirAygumus/case-study-insider/backend/internal/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/delivery"
	"github.com/KadirAygumus/case-study-insider/backend/internal/health"
)

// Parts is everything the routes use. A test only needs the parts of its route.
type Parts struct {
	DB         health.Pinger
	People     audience.Store
	Assistant  *composer.Composer
	Campaigns  campaign.Store
	Deliveries delivery.OverviewStore
}

func New(p Parts) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/health", health.Handler(p.DB))
	e.GET("/metrics", showMetrics(p.Deliveries))
	e.POST("/segments/preview", previewSegment(p.People))
	e.POST("/campaigns/compose", composeCampaign(p.Assistant))
	e.POST("/campaigns", createCampaign(p.Campaigns))
	e.GET("/campaigns/:id", getCampaign(p.Campaigns))
	e.PUT("/campaigns/:id", updateCampaign(p.Campaigns))
	e.POST("/campaigns/:id/approve", approveCampaign(p.Campaigns))
	e.GET("/campaigns/:id/delivery", showProgress(p.Campaigns, p.Deliveries))
	return e
}
