package provider

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/providerstore"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/mockprovider"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

var sms = delivery.Outgoing{Key: "message-1", Channel: delivery.SMS, To: "+999000000001", Body: "Merhaba Ayşe"}

// These run against our own mock provider, so they show that both sides agree.
func TestAnswersOfTheMockProvider(t *testing.T) {
	email := delivery.Outgoing{Key: "message-1", Channel: delivery.Email, To: "ayse@example.com", Subject: "Konu", Body: "Selam"}
	badPhone := sms
	badPhone.To = "0555"

	tests := []struct {
		name     string
		fault    mockprovider.Fault
		outgoing delivery.Outgoing
		want     delivery.AnswerKind
		reason   string
		sent     int64
	}{
		{"SMS", mockprovider.Fault{}, sms, delivery.Accepted, "", 1},
		{"email", mockprovider.Fault{}, email, delivery.Accepted, "", 1},
		{"temporary error", mockprovider.Fault{Kind: mockprovider.Error}, sms, delivery.Unclear, "temporary error", 0},
		{"rejected address", mockprovider.Fault{Kind: mockprovider.Reject}, sms, delivery.Rejected, "nobody can be reached", 0},
		{"invalid address", mockprovider.Fault{}, badPhone, delivery.Rejected, "isn't a phone number", 0},
		// Sent, although we never hear about it.
		{"dropped connection", mockprovider.Fault{Kind: mockprovider.Drop}, sms, delivery.Unclear, "no answer", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := testdb.New(t)
			client := New(startMockProvider(t, db, tt.fault))

			got := client.Send(t.Context(), tt.outgoing)

			if got.Kind != tt.want || !strings.Contains(got.Reason, tt.reason) || (tt.reason == "") != (got.Reason == "") {
				t.Errorf("Send() = %+v, want %s with the reason %q", got, tt.want, tt.reason)
			}
			wantSent(t, db, tt.sent)
		})
	}
}

func TestEveryPartOfTheMessageArrives(t *testing.T) {
	db := testdb.New(t)
	email := delivery.Outgoing{Key: "message-7", Channel: delivery.Email, To: "ayse@example.com", Subject: "Konu", Body: "Selam"}
	New(startMockProvider(t, db)).Send(t.Context(), email)

	got, _, err := providerstore.New(db).Find(t.Context(), "message-7")
	want := mockprovider.Message{Key: "message-7", Channel: "email", To: "ayse@example.com", Subject: "Konu", Body: "Selam"}
	if err != nil || got != want {
		t.Errorf("the provider got %+v, %v, want %+v", got, err, want)
	}
}

func TestTheSameKeyIsSentOnce(t *testing.T) {
	db := testdb.New(t)
	client := New(startMockProvider(t, db, mockprovider.Fault{Kind: mockprovider.Drop}))

	first, second := client.Send(t.Context(), sms), client.Send(t.Context(), sms)
	if first.Kind != delivery.Unclear || second.Kind != delivery.Accepted {
		t.Errorf("answers = %+v and %+v, want unclear and then accepted", first, second)
	}
	wantSent(t, db, 1)

	changed := sms
	changed.Body = "Another text"
	if got := client.Send(t.Context(), changed); got.Kind != delivery.Rejected {
		t.Errorf("the same key with another text: %+v, want rejected", got)
	}
	wantSent(t, db, 1)
}

// The mock provider writes Retry-After in seconds first, and then as a date.
func TestMockProviderAsksToWait(t *testing.T) {
	fault := mockprovider.Fault{Kind: mockprovider.RateLimit, Wait: 2 * time.Second}
	client := New(startMockProvider(t, testdb.New(t), fault, fault))
	for _, form := range []string{"seconds", "date"} {
		got := client.Send(t.Context(), sms)
		if got.Kind != delivery.TooMany || got.RetryAfter < 2*time.Second || got.RetryAfter > 4*time.Second {
			t.Errorf("%s: Send() = %+v, want too_many and about 2 seconds", form, got)
		}
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name, header string
		want         time.Duration
	}{
		{"seconds", "7", 7 * time.Second},
		{"zero", "0", 0},
		{"date", "Mon, 28 Dec 2026 12:00:30 GMT", 30 * time.Second},
		{"date in the past", "Mon, 28 Dec 2026 11:00:00 GMT", 0},
		{"missing", "", defaultWait},
		{"unclear", "soon", defaultWait},
		{"negative", "-5", defaultWait},
		{"far too long", "999999999", maxWait},
		{"too big for a number", "99999999999999999999999", defaultWait},
		{"date far away", "Tue, 28 Dec 2027 12:00:00 GMT", maxWait},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The provider's own clock decides, so ours may be wrong.
			header := http.Header{"Date": {now.Format(http.TimeFormat)}}
			if tt.header != "" {
				header.Set("Retry-After", tt.header)
			}
			if got := retryAfter(header); got != tt.want {
				t.Errorf("retryAfter(%q) = %v, want %v", tt.header, got, tt.want)
			}
		})
	}
}

func TestUnexpectedAnswersAreUnclear(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusUnauthorized, http.StatusNotFound, http.StatusBadGateway} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			w.Write([]byte("<html>" + strings.Repeat("ş", 5000)))
		}))
		got := New(server.URL).Send(t.Context(), sms)
		server.Close()
		if got.Kind != delivery.Unclear || got.Reason == "" || len(got.Reason) > 300 {
			t.Errorf("status %d: Send() = %+v, want unclear with a short reason", status, got)
		}
	}
}

// Following it would lose the message: Go sends a GET without the text.
func TestRedirectIsNotFollowed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/messages" {
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()
	if got := New(server.URL).Send(t.Context(), sms); got.Kind != delivery.Unclear {
		t.Errorf("Send() = %+v, want unclear", got)
	}
}

func TestNoAnswerInTime(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer server.Close()
	defer close(release)
	client := New(server.URL)
	client.timeout = 50 * time.Millisecond

	if got := client.Send(t.Context(), sms); got.Kind != delivery.Unclear || !strings.Contains(got.Reason, "no answer") {
		t.Errorf("Send() = %+v, want unclear, because the message may have been sent", got)
	}
}

func TestProviderThatIsDown(t *testing.T) {
	// Nothing listens on port 1.
	if got := New("http://127.0.0.1:1").Send(t.Context(), sms); got.Kind != delivery.Unreachable || got.Reason == "" {
		t.Errorf("Send() = %+v, want unreachable with a reason", got)
	}
}

// Go repeats a request with an Idempotency-Key by itself when a connection that was
// used before drops. That would bypass our rate limit.
func TestDroppedRequestIsNotRepeated(t *testing.T) {
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		panic(http.ErrAbortHandler)
	}))
	defer server.Close()
	client := New(server.URL)

	if got := client.Send(t.Context(), sms); got.Kind != delivery.Accepted {
		t.Fatalf("first Send() = %+v, want accepted", got)
	}
	if got := client.Send(t.Context(), sms); got.Kind != delivery.Unclear {
		t.Errorf("second Send() = %+v, want unclear", got)
	}
	if got := requests.Load(); got != 2 {
		t.Errorf("the provider got %d requests, want 2", got)
	}
}

func startMockProvider(t *testing.T, db *gorm.DB, faults ...mockprovider.Fault) string {
	t.Helper()
	server := httptest.NewServer(mockprovider.New(providerstore.New(db), func() mockprovider.Fault {
		if len(faults) == 0 {
			return mockprovider.Fault{}
		}
		fault := faults[0]
		faults = faults[1:]
		return fault
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func wantSent(t *testing.T, db *gorm.DB, want int64) {
	t.Helper()
	var got int64
	if err := db.Table("provider_messages").Count(&got).Error; err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("%d messages were sent, want %d", got, want)
	}
}
