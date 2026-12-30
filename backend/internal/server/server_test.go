package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type workingDB struct{}

func (workingDB) PingContext(context.Context) error { return nil }

func TestHealthCheckIsAvailable(t *testing.T) {
	rec := httptest.NewRecorder()
	New(Parts{DB: workingDB{}}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

// The app has no login, so a page the marketer opens in another tab could otherwise
// approve a campaign with their browser.
func TestOtherWebsitesCannotChangeAnything(t *testing.T) {
	const approval = "/campaigns/12/approve"
	for _, tt := range []struct {
		name, method, path string
		headers            map[string]string
		status             int
	}{
		{"another website", http.MethodPost, approval, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"another program on this computer", http.MethodPost, approval, map[string]string{"Sec-Fetch-Site": "same-site"}, http.StatusForbidden},
		{"another website in an old browser", http.MethodPost, approval, map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
		{"a sandboxed page", http.MethodPost, approval, map[string]string{"Origin": "null"}, http.StatusForbidden},
		{"our page", http.MethodPost, approval, map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "http://example.com"}, http.StatusOK},
		{"our page in an old browser", http.MethodPost, approval, map[string]string{"Origin": "http://example.com"}, http.StatusOK},
		{"the terminal", http.MethodPost, approval, nil, http.StatusOK},
		{"a link from another website", http.MethodGet, "/campaigns/12", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeCampaigns{details: checkedDetails(t)}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{"version":3}`))
			for name, value := range tt.headers {
				req.Header.Set(name, value)
			}
			rec := httptest.NewRecorder()
			New(Parts{Campaigns: store}).ServeHTTP(rec, req)
			if rec.Code != tt.status || (len(store.calls) == 0) != (tt.status == http.StatusForbidden) {
				t.Errorf("status %d, calls %v, want %d", rec.Code, store.calls, tt.status)
			}
			if tt.status == http.StatusForbidden {
				checkResponse(t, rec, tt.status, `{"error":"this request came from another website"}`)
			}
		})
	}
}
