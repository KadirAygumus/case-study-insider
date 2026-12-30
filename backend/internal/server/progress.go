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

type channelProgressResponse struct {
	Channel        delivery.Channel        `json:"channel"`
	Paused         bool                    `json:"paused"`
	Stopped        bool                    `json:"stopped"`
	Messages       map[delivery.Status]int `json:"messages"`
	MayHaveArrived int                     `json:"may_have_arrived"`
	Problems       []problemResponse       `json:"problems"`
}

type problemResponse struct {
	Status   delivery.Status `json:"status"`
	Reason   string          `json:"reason"`
	Messages int             `json:"messages"`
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
		if c.Messages[delivery.Queued]+c.Messages[delivery.Sending] > 0 {
			response.Finished = false
		}
		channel := channelProgressResponse{
			Channel: c.Channel, Paused: c.Paused, Stopped: c.Stopped,
			Messages: map[delivery.Status]int{}, MayHaveArrived: c.MayHaveArrived, Problems: []problemResponse{},
		}
		for _, status := range delivery.Statuses {
			channel.Messages[status] = c.Messages[status]
		}
		for _, p := range c.Problems {
			channel.Problems = append(channel.Problems, problemResponse(p))
		}
		response.Channels = append(response.Channels, channel)
	}
	return response
}
