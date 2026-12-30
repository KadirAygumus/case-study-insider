package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

type fakeProgress struct {
	overviewFunc
	t        *testing.T
	channels []delivery.ChannelProgress
	err      error
}

func (f fakeProgress) Progress(ctx context.Context, campaignID int64) ([]delivery.ChannelProgress, error) {
	if _, ok := ctx.Deadline(); !ok || campaignID != 12 {
		f.t.Errorf("asked for campaign %d with a time limit: %v, want 12 and true", campaignID, ok)
	}
	return f.channels, f.err
}

func getProgress(campaigns campaign.Store, deliveries delivery.OverviewStore) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	New(Parts{Campaigns: campaigns, Deliveries: deliveries}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/campaigns/12/delivery", nil))
	return rec
}

func TestProgressOfACampaign(t *testing.T) {
	at := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	approved := &fakeCampaigns{approved: &at, details: checkedDetails(t)}
	rec := getProgress(approved, fakeProgress{t: t, channels: []delivery.ChannelProgress{
		{
			ChannelOverview: delivery.ChannelOverview{Channel: delivery.SMS, Paused: true,
				Messages: map[delivery.Status]int{delivery.Queued: 3, delivery.Sent: 12, delivery.Failed: 2}},
			MayHaveArrived: 1,
			Problems:       []delivery.Problem{{Status: delivery.Failed, Reason: "bad number", Messages: 2}},
		},
		{ChannelOverview: delivery.ChannelOverview{Channel: delivery.Email, Stopped: true}},
	}})

	checkResponse(t, rec, http.StatusOK, `{"finished":false,"channels":[`+
		`{"channel":"sms","paused":true,"stopped":false,"messages":{"failed":2,"queued":3,"sending":0,"sent":12,"skipped":0},`+
		`"may_have_arrived":1,"problems":[{"status":"failed","reason":"bad number","messages":2}]},`+
		`{"channel":"email","paused":false,"stopped":true,"messages":{"failed":0,"queued":0,"sending":0,"sent":0,"skipped":0},`+
		`"may_have_arrived":0,"problems":[]}]}`)
}

func TestCampaignIsFinishedWhenNothingIsWaiting(t *testing.T) {
	at := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name     string
		approved *time.Time
		messages map[delivery.Status]int
		finished string
	}{
		{"all done", &at, map[delivery.Status]int{delivery.Sent: 5, delivery.Failed: 1, delivery.Skipped: 1}, `"finished":true`},
		{"one waiting", &at, map[delivery.Status]int{delivery.Sent: 5, delivery.Queued: 1}, `"finished":false`},
		{"one being sent", &at, map[delivery.Status]int{delivery.Sent: 5, delivery.Sending: 1}, `"finished":false`},
		{"draft", nil, nil, `"finished":false`},
	} {
		rec := getProgress(&fakeCampaigns{approved: tt.approved, details: checkedDetails(t)}, fakeProgress{t: t, channels: []delivery.ChannelProgress{
			{ChannelOverview: delivery.ChannelOverview{Channel: delivery.SMS, Messages: tt.messages}},
			{ChannelOverview: delivery.ChannelOverview{Channel: delivery.Email}},
		}})
		if !strings.Contains(rec.Body.String(), tt.finished) {
			t.Errorf("%s: %s, want %s", tt.name, rec.Body, tt.finished)
		}
	}
}

func TestProgressErrors(t *testing.T) {
	unknown := getProgress(&fakeCampaigns{err: campaign.ErrNotFound}, fakeProgress{t: t})
	checkResponse(t, unknown, http.StatusNotFound, `{"error":"campaign not found"}`)

	broken := getProgress(&fakeCampaigns{details: checkedDetails(t)}, fakeProgress{t: t, err: errors.New("dial db:5432 as secret-user")})
	checkResponse(t, broken, http.StatusInternalServerError, `{"error":"could not save or read the campaign"}`)
}

func getOverview(store delivery.OverviewStore) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	New(Parts{Deliveries: store}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/delivery", nil))
	return rec
}

func TestOverviewOfAllCampaigns(t *testing.T) {
	for _, tt := range []struct {
		messages map[delivery.Status]int
		want     string
	}{
		{map[delivery.Status]int{delivery.Sent: 12, delivery.Sending: 1}, `{"finished":false,"channels":[{"channel":"sms","paused":true,"stopped":false,"messages":{"failed":0,"queued":0,"sending":1,"sent":12,"skipped":0}}]}`},
		{map[delivery.Status]int{delivery.Sent: 13}, `{"finished":true,"channels":[{"channel":"sms","paused":true,"stopped":false,"messages":{"failed":0,"queued":0,"sending":0,"sent":13,"skipped":0}}]}`},
	} {
		rec := getOverview(overviewFunc(func(ctx context.Context) ([]delivery.ChannelOverview, error) {
			if _, ok := ctx.Deadline(); !ok {
				t.Error("no time limit")
			}
			return []delivery.ChannelOverview{{Channel: delivery.SMS, Paused: true, Messages: tt.messages}}, nil
		}))
		checkResponse(t, rec, http.StatusOK, tt.want)
	}
}

func TestOverviewWithoutADatabase(t *testing.T) {
	rec := getOverview(overviewFunc(func(context.Context) ([]delivery.ChannelOverview, error) { return nil, errors.New("password=secret") }))
	checkResponse(t, rec, http.StatusServiceUnavailable, `{"error":"the delivery status can't be read right now"}`)
}
