package server

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

type progressResponse struct {
	// Finished means that nothing will change anymore, so the page can stop asking.
	Finished bool                      `json:"finished"`
	Channels []channelProgressResponse `json:"channels"`
}

type overviewResponse struct {
	// Finished means that no message of any campaign waits.
	Finished bool                      `json:"finished"`
	Channels []channelOverviewResponse `json:"channels"`
}

type channelOverviewResponse struct {
	Channel  delivery.Channel        `json:"channel"`
	Paused   bool                    `json:"paused"`
	Stopped  bool                    `json:"stopped"`
	Messages map[delivery.Status]int `json:"messages"`
}

type channelProgressResponse struct {
	channelOverviewResponse
	MayHaveArrived int               `json:"may_have_arrived"`
	Problems       []problemResponse `json:"problems"`
}

type problemResponse struct {
	Status   delivery.Status `json:"status"`
	Reason   string          `json:"reason"`
	Messages int             `json:"messages"`
}

// showOverview adds up the messages of all campaigns.
func showOverview(deliveries delivery.OverviewStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), overviewTimeout)
		defer cancel()
		channels, err := deliveries.Overview(ctx)
		if err != nil {
			c.Logger().Error("could not read the delivery status", "error", err)
			return sendError(c, http.StatusServiceUnavailable, "the delivery status can't be read right now")
		}
		response := overviewResponse{Finished: true, Channels: []channelOverviewResponse{}}
		for _, overview := range channels {
			if isUnfinished(overview) {
				response.Finished = false
			}
			response.Channels = append(response.Channels, newChannelOverviewResponse(overview))
		}
		return c.JSON(http.StatusOK, response)
	}
}

// showProgress is asked again and again while a campaign is being sent.
func showProgress(campaigns campaign.Store, deliveries delivery.OverviewStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		id, err := campaignID(c)
		if err != nil {
			return sendCampaignError(c, err)
		}
		ctx, cancel := context.WithTimeout(c.Request().Context(), overviewTimeout)
		defer cancel()
		saved, err := campaigns.Get(ctx, id)
		if err != nil {
			return sendCampaignError(c, err)
		}
		channels, err := deliveries.Progress(ctx, id)
		if err != nil {
			return sendCampaignError(c, err)
		}
		return c.JSON(http.StatusOK, newProgressResponse(saved, channels))
	}
}

func newProgressResponse(saved campaign.Campaign, channels []delivery.ChannelProgress) progressResponse {
	response := progressResponse{Finished: saved.ApprovedAt != nil, Channels: []channelProgressResponse{}}
	for _, c := range channels {
		if isUnfinished(c.ChannelOverview) {
			response.Finished = false
		}
		channel := channelProgressResponse{
			channelOverviewResponse: newChannelOverviewResponse(c.ChannelOverview),
			MayHaveArrived:          c.MayHaveArrived, Problems: []problemResponse{},
		}
		for _, p := range c.Problems {
			channel.Problems = append(channel.Problems, problemResponse(p))
		}
		response.Channels = append(response.Channels, channel)
	}
	return response
}

func isUnfinished(c delivery.ChannelOverview) bool {
	return c.Messages[delivery.Queued]+c.Messages[delivery.Sending] > 0
}

func newChannelOverviewResponse(c delivery.ChannelOverview) channelOverviewResponse {
	response := channelOverviewResponse{Channel: c.Channel, Paused: c.Paused, Stopped: c.Stopped, Messages: map[delivery.Status]int{}}
	// Also a status without messages, so that the page always finds a number.
	for _, status := range delivery.Statuses {
		response.Messages[status] = c.Messages[status]
	}
	return response
}
