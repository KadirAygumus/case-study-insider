package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/guardrails/content"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/campaign"
)

const (
	draftFields = `"rule":` + bursaRule + `,"channels":"sms_only","sms":"Merhaba","email_subject":"","email_body":""`
	savedDraft  = `{"id":12,"version":3,"status":"draft",` + draftFields + `,"created_at":"2026-12-29T10:00:00Z","approved_at":null}`
)

var draftForTest = content.Draft{Channels: content.SMSOnly, SMS: "Merhaba"}

// fakeCampaigns returns what it was given, as campaign 12 with version 3.
type fakeCampaigns struct {
	err      error
	none     bool
	approved *time.Time
	calls    []string
	details  campaign.Details
}

func (f *fakeCampaigns) answer(call string, d campaign.Details) (campaign.Campaign, error) {
	f.calls = append(f.calls, call)
	if f.err != nil {
		return campaign.Campaign{}, f.err
	}
	return campaign.Campaign{ID: 12, Version: 3, Details: d,
		CreatedAt: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC), ApprovedAt: f.approved}, nil
}

func (f *fakeCampaigns) Create(_ context.Context, key string, d campaign.Details) (campaign.Campaign, error) {
	return f.answer("create "+key, d)
}

func (f *fakeCampaigns) Update(_ context.Context, id int64, version int, d campaign.Details) (campaign.Campaign, error) {
	return f.answer(fmt.Sprintf("update %d version %d", id, version), d)
}

func (f *fakeCampaigns) Get(_ context.Context, id int64) (campaign.Campaign, error) {
	return f.answer(fmt.Sprintf("get %d", id), f.details)
}

func (f *fakeCampaigns) Latest(_ context.Context, limit int) ([]campaign.Campaign, error) {
	return f.list(fmt.Sprintf("latest %d", limit))
}

func (f *fakeCampaigns) LastApproved(_ context.Context, limit int) ([]campaign.Campaign, error) {
	return f.list(fmt.Sprintf("last approved %d", limit))
}

func (f *fakeCampaigns) list(call string) ([]campaign.Campaign, error) {
	saved, err := f.answer(call, f.details)
	if err != nil || f.none {
		return nil, err
	}
	return []campaign.Campaign{saved}, nil
}

func (f *fakeCampaigns) Approve(_ context.Context, id int64, version int) (campaign.Campaign, error) {
	return f.answer(fmt.Sprintf("approve %d version %d", id, version), f.details)
}

func send(store campaign.Store, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	New(Parts{Campaigns: store}).ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestDraftIsSavedEditedAndRead(t *testing.T) {
	store := &fakeCampaigns{}
	checkResponse(t, send(store, http.MethodPost, "/campaigns", `{`+draftFields+`}`), http.StatusCreated, savedDraft)
	checkResponse(t, send(store, http.MethodPut, "/campaigns/12", `{"version":2,`+draftFields+`}`), http.StatusOK, savedDraft)

	store.details = checkedDetails(t)
	checkResponse(t, send(store, http.MethodGet, "/campaigns/12", ""), http.StatusOK, savedDraft)

	if got := strings.Join(store.calls, ", "); got != "create , update 12 version 2, get 12" {
		t.Errorf("calls = %s", got)
	}
}

func TestApprovedCampaignSaysSo(t *testing.T) {
	at := time.Date(2026, 12, 29, 11, 0, 0, 0, time.UTC)
	store := &fakeCampaigns{approved: &at, details: checkedDetails(t)}
	want := strings.NewReplacer(`"draft"`, `"approved"`, `"approved_at":null`, `"approved_at":"2026-12-29T11:00:00Z"`).Replace(savedDraft)

	checkResponse(t, send(store, http.MethodPost, "/campaigns/12/approve", `{"version":3}`), http.StatusOK, want)
	checkResponse(t, send(store, http.MethodGet, "/campaigns/12", ""), http.StatusOK, want)

	if got := strings.Join(store.calls, ", "); got != "approve 12 version 3, get 12" {
		t.Errorf("calls = %s", got)
	}
}

func TestBadDraftIsNotSaved(t *testing.T) {
	long := strings.Replace(draftFields, "Merhaba", strings.Repeat("a", 161), 1)
	tests := []struct {
		name, method, path, body string
		status                   int
		want                     string
	}{
		{"text too long", http.MethodPost, "/campaigns", `{` + long + `}`, http.StatusBadRequest, "sms has 161 characters"},
		{"edited text too long", http.MethodPut, "/campaigns/12", `{"version":1,` + long + `}`, http.StatusBadRequest, "sms has 161 characters"},
		{"no rule", http.MethodPost, "/campaigns", `{"channels":"sms_only","sms":"Merhaba"}`, http.StatusBadRequest, "rule is missing"},
		{"no version", http.MethodPut, "/campaigns/12", `{` + draftFields + `}`, http.StatusBadRequest, "version is missing"},
		{"approval without a version", http.MethodPost, "/campaigns/12/approve", `{}`, http.StatusBadRequest, "version is missing"},
		{"approval of no number", http.MethodPost, "/campaigns/abc/approve", `{"version":1}`, http.StatusNotFound, "campaign not found"},
		{"unknown field", http.MethodPost, "/campaigns", `{"approved_at":"2026-12-29T10:00:00Z",` + draftFields + `}`, http.StatusBadRequest, "unknown field"},
		{"not JSON", http.MethodPost, "/campaigns", `sms`, http.StatusBadRequest, "read request as JSON"},
		{"too large", http.MethodPost, "/campaigns", strings.Repeat(" ", 65*1024), http.StatusRequestEntityTooLarge, "64 KB"},
		{"not a number", http.MethodPut, "/campaigns/abc", `{"version":1,` + draftFields + `}`, http.StatusNotFound, "campaign not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeCampaigns{}
			rec := send(store, tt.method, tt.path, tt.body)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("status %d with %s, want %d with %q", rec.Code, rec.Body, tt.status, tt.want)
			}
			if len(store.calls) != 0 {
				t.Errorf("called %v", store.calls)
			}
		})
	}
}

func TestCampaignErrors(t *testing.T) {
	for _, tt := range []struct {
		err    error
		status int
		want   string
	}{
		{campaign.ErrNotFound, http.StatusNotFound, `{"error":"campaign not found"}`},
		{campaign.ErrChanged, http.StatusConflict, `{"error":"the campaign was changed in the meantime"}`},
		{campaign.ErrApproved, http.StatusConflict, `{"error":"the campaign is already approved"}`},
		{campaign.ErrNobody, http.StatusUnprocessableEntity,
			`{"error":"nobody can be reached: no one matches the audience and agreed to the channels"}`},
		{errors.New("dial db:5432 as secret-user"), http.StatusInternalServerError, `{"error":"could not save or read the campaign"}`},
	} {
		store := &fakeCampaigns{err: fmt.Errorf("campaign 12: %w", tt.err)}
		checkResponse(t, send(store, http.MethodPost, "/campaigns", `{`+draftFields+`}`), tt.status, tt.want)
		checkResponse(t, send(store, http.MethodPut, "/campaigns/12", `{"version":1,`+draftFields+`}`), tt.status, tt.want)
		checkResponse(t, send(store, http.MethodGet, "/campaigns/12", ""), tt.status, tt.want)
		checkResponse(t, send(store, http.MethodPost, "/campaigns/12/approve", `{"version":1}`), tt.status, tt.want)
	}
}

func checkedDetails(t *testing.T) campaign.Details {
	t.Helper()
	details, err := campaign.Check([]byte(bursaRule), draftForTest)
	if err != nil {
		t.Fatal(err)
	}
	return details
}

func TestSavePassesOnItsKey(t *testing.T) {
	for _, tt := range []struct {
		key    string
		status int
		calls  string
	}{
		{"key-1", http.StatusCreated, "create key-1"},
		{strings.Repeat("k", 100), http.StatusCreated, "create " + strings.Repeat("k", 100)},
		{strings.Repeat("k", 101), http.StatusBadRequest, ""},
	} {
		store := &fakeCampaigns{}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/campaigns", strings.NewReader(`{`+draftFields+`}`))
		req.Header.Set("Idempotency-Key", tt.key)
		New(Parts{Campaigns: store}).ServeHTTP(rec, req)
		if got := strings.Join(store.calls, ", "); rec.Code != tt.status || got != tt.calls {
			t.Errorf("%d characters: status %d, calls %q, want %d and %q", len(tt.key), rec.Code, got, tt.status, tt.calls)
		}
	}
}

func TestCampaignsAreListed(t *testing.T) {
	store := &fakeCampaigns{details: checkedDetails(t)}
	checkResponse(t, send(store, http.MethodGet, "/campaigns", ""), http.StatusOK, `{"campaigns":[`+savedDraft+`]}`)
	send(store, http.MethodGet, "/campaigns?status=approved", "")
	checkResponse(t, send(store, http.MethodGet, "/campaigns?status=sent", ""), http.StatusBadRequest, `{"error":"status can only be approved"}`)
	if got := strings.Join(store.calls, ", "); got != "latest 20, last approved 20" {
		t.Errorf("calls = %s", got)
	}

	checkResponse(t, send(&fakeCampaigns{none: true}, http.MethodGet, "/campaigns", ""), http.StatusOK, `{"campaigns":[]}`)
	checkResponse(t, send(&fakeCampaigns{err: errors.New("password=x")}, http.MethodGet, "/campaigns", ""),
		http.StatusInternalServerError, `{"error":"could not save or read the campaign"}`)
}
