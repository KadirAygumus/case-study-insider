// Package server defines the HTTP routes and handlers.
package server

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/KadirAygumus/case-study-insider/backend/internal/health"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/chat"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/composer"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

// Parts is everything the routes use. A test only needs the parts of its route.
type Parts struct {
	DB         health.Pinger
	People     audience.Store
	Assistant  *composer.Composer
	Campaigns  campaign.Store
	Chats      chat.Store
	Deliveries delivery.OverviewStore
}

func New(p Parts) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(refuseOtherWebsites)

	e.GET("/health", health.Handler(p.DB))
	e.GET("/metrics", showMetrics(p.Deliveries))
	e.POST("/segments/preview", previewSegment(p.People))
	e.POST("/campaigns/compose", composeCampaign(p.Assistant))
	e.POST("/campaigns", createCampaign(p.Campaigns))
	e.GET("/campaigns", listCampaigns(p.Campaigns))
	e.GET("/campaigns/:id", getCampaign(p.Campaigns))
	e.PUT("/campaigns/:id", updateCampaign(p.Campaigns))
	e.POST("/campaigns/:id/approve", approveCampaign(p.Campaigns))
	e.GET("/campaigns/:id/delivery", showProgress(p.Campaigns, p.Deliveries))
	e.GET("/delivery", showOverview(p.Deliveries))
	e.GET("/campaigns/:id/chat", getCampaignChat(p.Chats))
	e.GET("/chats", listUnfinishedChats(p.Chats))
	e.GET("/chats/:id", getChat(p.Chats))
	e.PUT("/chats/:id", saveChat(p.Chats))
	return e
}

// refuseOtherWebsites stops a page in another tab from changing or approving a
// campaign with the marketer's browser. Reading stays possible, because the browser
// doesn't show the answer to the other page. Programs such as curl aren't affected.
func refuseOtherWebsites(next echo.HandlerFunc) echo.HandlerFunc {
	protection := http.NewCrossOriginProtection()
	return func(c *echo.Context) error {
		if err := protection.Check(c.Request()); err != nil {
			return sendError(c, http.StatusForbidden, "this request came from another website")
		}
		return next(c)
	}
}
