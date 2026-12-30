package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

// overviewTimeout is for reading the state of the queue.
const overviewTimeout = 5 * time.Second

// showMetrics writes the text format that Prometheus reads. The numbers come from the
// database, because each worker only knows about its own messages.
func showMetrics(store delivery.OverviewStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), overviewTimeout)
		defer cancel()
		channels, err := store.Overview(ctx)
		if err != nil {
			c.Logger().Error("could not read the metrics", "error", err)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "the metrics can't be read right now"})
		}
		return c.Blob(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(prometheusText(channels)))
	}
}

func prometheusText(channels []delivery.ChannelOverview) string {
	var text strings.Builder
	header := func(name, help string) {
		fmt.Fprintf(&text, "# HELP %s %s\n# TYPE %s gauge\n", name, help, name)
	}

	header("campaign_messages", "Messages of all campaigns, by channel and status.")
	for _, c := range channels {
		// Also those without messages, so that a graph shows 0 and not a hole.
		for _, status := range delivery.Statuses {
			fmt.Fprintf(&text, "campaign_messages{channel=%q,status=%q} %d\n", c.Channel, status, c.Messages[status])
		}
	}
	header("campaign_channel_paused", "1 while the provider has asked us to wait.")
	for _, c := range channels {
		fmt.Fprintf(&text, "campaign_channel_paused{channel=%q} %d\n", c.Channel, oneIf(c.Paused))
	}
	header("campaign_channel_stopped", "1 while the provider can't be reached.")
	for _, c := range channels {
		fmt.Fprintf(&text, "campaign_channel_stopped{channel=%q} %d\n", c.Channel, oneIf(c.Stopped))
	}
	return text.String()
}

func oneIf(yes bool) int {
	if yes {
		return 1
	}
	return 0
}
