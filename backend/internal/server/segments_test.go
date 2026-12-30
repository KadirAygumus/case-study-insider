package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/segment"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/audience"
)

const validRule = `{"conditions": [{"field": "city", "op": "in", "values": ["İstanbul"]}]}`

type countFunc func(ctx context.Context, rule segment.Rule) (audience.Reach, error)

func (f countFunc) CountReach(ctx context.Context, rule segment.Rule) (audience.Reach, error) {
	return f(ctx, rule)
}

func postPreview(ctx context.Context, people audience.Store, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/segments/preview", strings.NewReader(body))
	New(Parts{People: people}).ServeHTTP(rec, req)
	return rec
}

func checkResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status {
		t.Errorf("status = %d, want %d", rec.Code, status)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != body {
		t.Errorf("body = %s, want %s", got, body)
	}
}

func TestPreviewReturnsTheFourNumbers(t *testing.T) {
	var counted []segment.Condition
	rec := postPreview(t.Context(), countFunc(func(_ context.Context, rule segment.Rule) (audience.Reach, error) {
		counted = rule.Conditions()
		return audience.Reach{Matched: 40, SMS: 30, Email: 20, Both: 10}, nil
	}), validRule)

	checkResponse(t, rec, http.StatusOK, `{"matched":40,"sms":30,"email":20,"both":10}`)
	want := []segment.Condition{{Field: segment.City, Op: segment.In, Values: []string{"İstanbul"}}}
	if !reflect.DeepEqual(counted, want) {
		t.Errorf("counted %+v, want %+v", counted, want)
	}
}

func TestPreviewRefusesBadRequestsWithoutCounting(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
		want   string
	}{
		{"unknown city", strings.Replace(validRule, "İstanbul", "Istanbul", 1),
			http.StatusBadRequest, `{"error":"condition 1: unknown city \"Istanbul\""}`},
		{"no conditions", `{"conditions": []}`,
			http.StatusBadRequest, `{"error":"rule has no conditions"}`},
		// A valid rule followed by spaces, so only its size is wrong.
		{"too large", validRule + strings.Repeat(" ", 16*1024),
			http.StatusRequestEntityTooLarge, `{"error":"request is larger than 16 KB"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postPreview(t.Context(), countFunc(func(context.Context, segment.Rule) (audience.Reach, error) {
				t.Error("counted people for a bad request")
				return audience.Reach{}, nil
			}), tt.body)

			checkResponse(t, rec, tt.status, tt.want)
		})
	}
}

func TestPreviewFailsWithoutLeakingTheCause(t *testing.T) {
	rec := postPreview(t.Context(), countFunc(func(context.Context, segment.Rule) (audience.Reach, error) {
		return audience.Reach{}, errors.New("dial db:5432 as secret-user")
	}), validRule)

	checkResponse(t, rec, http.StatusInternalServerError, `{"error":"could not count people"}`)
}

func TestPreviewStopsCountingWhenTheClientLeaves(t *testing.T) {
	ctx, leave := context.WithCancel(t.Context())
	rec := postPreview(ctx, countFunc(func(ctx context.Context, _ segment.Rule) (audience.Reach, error) {
		leave()
		if ctx.Err() == nil {
			t.Error("the count wasn't told that the client left")
		}
		return audience.Reach{}, context.Canceled
	}), validRule)

	checkResponse(t, rec, statusClientClosedRequest, "")
}
