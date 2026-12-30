package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

type overviewFunc func(ctx context.Context) ([]delivery.ChannelOverview, error)

func (f overviewFunc) Overview(ctx context.Context) ([]delivery.ChannelOverview, error) {
	return f(ctx)
}

func (f overviewFunc) Progress(context.Context, int64) ([]delivery.ChannelProgress, error) {
	return nil, errors.New("not used here")
}

func getMetrics(store delivery.OverviewStore) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	New(Parts{Deliveries: store}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	return rec
}

func TestMetricsAreInThePrometheusFormat(t *testing.T) {
	rec := getMetrics(overviewFunc(func(ctx context.Context) ([]delivery.ChannelOverview, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("no time limit, so a database that hangs would block the request")
		}
		return []delivery.ChannelOverview{
			{Channel: delivery.SMS, Messages: map[delivery.Status]int{delivery.Queued: 3, delivery.Sent: 12}, Paused: true},
			{Channel: delivery.Email, Stopped: true},
		}, nil
	}))

	want := `# HELP campaign_messages Messages of all campaigns, by channel and status.
# TYPE campaign_messages gauge
campaign_messages{channel="sms",status="queued"} 3
campaign_messages{channel="sms",status="sending"} 0
campaign_messages{channel="sms",status="sent"} 12
campaign_messages{channel="sms",status="failed"} 0
campaign_messages{channel="sms",status="skipped"} 0
campaign_messages{channel="email",status="queued"} 0
campaign_messages{channel="email",status="sending"} 0
campaign_messages{channel="email",status="sent"} 0
campaign_messages{channel="email",status="failed"} 0
campaign_messages{channel="email",status="skipped"} 0
# HELP campaign_channel_paused 1 while the provider has asked us to wait.
# TYPE campaign_channel_paused gauge
campaign_channel_paused{channel="sms"} 1
campaign_channel_paused{channel="email"} 0
# HELP campaign_channel_stopped 1 while the provider can't be reached.
# TYPE campaign_channel_stopped gauge
campaign_channel_stopped{channel="sms"} 0
campaign_channel_stopped{channel="email"} 1
`
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("status %d with\n%s\nwant 200 with\n%s", rec.Code, rec.Body, want)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain; version=0.0.4") {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestMetricsWithoutADatabase(t *testing.T) {
	rec := getMetrics(overviewFunc(func(context.Context) ([]delivery.ChannelOverview, error) {
		return nil, errors.New("dial db:5432 as secret-user")
	}))
	if rec.Code != http.StatusServiceUnavailable || strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("status %d with %s, want 503 without the cause", rec.Code, rec.Body)
	}
}
