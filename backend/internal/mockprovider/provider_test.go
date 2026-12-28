package mockprovider_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/providerstore"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/mockprovider"
)

const sms = `{"channel": "sms", "to": "+999000000001", "body": "Merhaba Ayşe"}`

func TestMessageIsSentOnce(t *testing.T) {
	db := testdb.New(t)
	provider := newProvider(db)

	for i := range 2 {
		if got := send(provider, "key-1", sms); got.Code != http.StatusAccepted {
			t.Fatalf("request %d: status = %d, want 202: %s", i+1, got.Code, got.Body)
		}
	}
	// A new provider with the same table is a provider that restarted.
	if got := send(newProvider(db), "key-1", sms); got.Code != http.StatusAccepted {
		t.Errorf("after a restart: status = %d, want 202", got.Code)
	}
	wantSent(t, db, 1)

	// The key decides, not the text.
	if got := send(provider, "key-2", sms); got.Code != http.StatusAccepted {
		t.Errorf("another key: status = %d, want 202", got.Code)
	}
	wantSent(t, db, 2)
}

func TestMessageIsSavedCompletely(t *testing.T) {
	db := testdb.New(t)
	got := send(newProvider(db), "key-1", `{"channel": "email", "to": "ayse@example.com", "subject": "Konu", "body": "Selam"}`)
	if got.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202: %s", got.Code, got.Body)
	}

	saved, found, err := providerstore.New(db).Find(t.Context(), "key-1")
	want := mockprovider.Message{Key: "key-1", Channel: "email", To: "ayse@example.com", Subject: "Konu", Body: "Selam"}
	if err != nil || !found || saved != want {
		t.Errorf("Find() = %+v, %v, %v, want %+v", saved, found, err, want)
	}
}

func TestSameKeyAtTheSameTime(t *testing.T) {
	db := testdb.New(t)
	provider := newProvider(db)
	var requests sync.WaitGroup
	for range 10 {
		requests.Go(func() {
			if got := send(provider, "key-1", sms); got.Code != http.StatusAccepted {
				t.Errorf("status = %d, want 202", got.Code)
			}
		})
	}
	requests.Wait()
	wantSent(t, db, 1)
}

func TestSameKeyWithAnotherTextIsRefused(t *testing.T) {
	db := testdb.New(t)
	provider := newProvider(db)
	send(provider, "key-1", sms)

	got := send(provider, "key-1", strings.Replace(sms, "Ayşe", "Mehmet", 1))

	if got.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", got.Code)
	}
	wantSent(t, db, 1)
}

func TestBadRequestsAreRefused(t *testing.T) {
	db := testdb.New(t)
	provider := newProvider(db)
	tests := []struct{ name, key, body string }{
		{"no key", "", sms},
		{"no JSON", "key", "hello"},
		{"unknown channel", "key", `{"channel": "push", "to": "+999000000001", "body": "Merhaba"}`},
		{"no text", "key", `{"channel": "sms", "to": "+999000000001", "body": ""}`},
		{"invalid phone", "key", `{"channel": "sms", "to": "0555", "body": "Merhaba"}`},
		{"email address for an SMS", "key", `{"channel": "sms", "to": "ayse@example.com", "body": "Merhaba"}`},
		{"phone for an email", "key", `{"channel": "email", "to": "+999000000001", "subject": "Konu", "body": "Merhaba"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := send(provider, tt.key, tt.body); got.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", got.Code)
			}
		})
	}
	wantSent(t, db, 0)
}

func TestTemporaryError(t *testing.T) {
	db := testdb.New(t)
	provider := newProvider(db, mockprovider.Fault{Kind: mockprovider.Error})

	if got := send(provider, "key-1", sms); got.Code != http.StatusInternalServerError && got.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 500 or 503", got.Code)
	}
	wantSent(t, db, 0)
	if got := send(provider, "key-1", sms); got.Code != http.StatusAccepted {
		t.Errorf("second attempt: status = %d, want 202", got.Code)
	}
	wantSent(t, db, 1)
}

func TestRejectedAddress(t *testing.T) {
	db := testdb.New(t)
	if got := send(newProvider(db, mockprovider.Fault{Kind: mockprovider.Reject}), "key-1", sms); got.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", got.Code)
	}
	wantSent(t, db, 0)
}

// The hardest case: the person got the message, but we never hear about it.
func TestDroppedConnection(t *testing.T) {
	db := testdb.New(t)
	// The repeat would be rejected, but the message was already sent. Saying that it
	// failed would be wrong.
	server := httptest.NewServer(newProvider(db,
		mockprovider.Fault{Kind: mockprovider.Drop}, mockprovider.Fault{Kind: mockprovider.Reject}))
	defer server.Close()
	post := func() (*http.Response, error) {
		req := request(t.Context(), "key-1", sms)
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+"/messages", req.Body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Idempotency-Key", "key-1")
		return server.Client().Do(req)
	}

	if resp, err := post(); err == nil {
		resp.Body.Close()
		t.Fatalf("status = %d, want no answer at all", resp.StatusCode)
	}
	wantSent(t, db, 1)

	resp, err := post()
	if err != nil {
		t.Fatalf("repeat: error = %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Errorf("repeat: status = %d, want 202", resp.StatusCode)
	}
	wantSent(t, db, 1)
}

func TestSlowAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := memoryStore{}
		provider := mockprovider.New(store, faults(mockprovider.Fault{Kind: mockprovider.Slow, Wait: 2 * time.Second}))
		start := time.Now()
		got := send(provider, "key-1", sms)
		if took := time.Since(start); got.Code != http.StatusAccepted || took != 2*time.Second {
			t.Errorf("status %d after %v, want 202 after 2s", got.Code, took)
		}
	})
}

// Someone who gives up waiting still gets the message sent, as with a real provider.
func TestSlowAnswerThatNobodyWaitsFor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := memoryStore{}
		provider := mockprovider.New(store, faults(mockprovider.Fault{Kind: mockprovider.Slow, Wait: time.Minute}))
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		start := time.Now()
		provider.ServeHTTP(httptest.NewRecorder(), request(ctx, "key-1", sms))
		if took := time.Since(start); took != time.Second {
			t.Errorf("the provider kept going for %v, want 1s", took)
		}
		if len(store) != 1 {
			t.Errorf("%d messages sent, want 1", len(store))
		}
	})
}

func TestTooManyRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		provider := mockprovider.New(memoryStore{}, faults())
		for i := range 100 {
			if got := send(provider, fmt.Sprint("key-", i), sms); got.Code != http.StatusAccepted {
				t.Fatalf("request %d: status = %d, want 202", i+1, got.Code)
			}
		}

		// Both ways to write Retry-After have to appear.
		first, second := send(provider, "key-x", sms), send(provider, "key-x", sms)
		var seconds, dates int
		for _, got := range []*httptest.ResponseRecorder{first, second} {
			header := got.Header().Get("Retry-After")
			if got.Code != http.StatusTooManyRequests {
				t.Fatalf("status = %d, want 429", got.Code)
			}
			if n, err := strconv.Atoi(header); err == nil {
				seconds++
				if n != 1 {
					t.Errorf("Retry-After = %q, want 1", header)
				}
			} else if at, err := http.ParseTime(header); err == nil {
				dates++
				if wait := time.Until(at); wait < time.Second || wait > 2*time.Second {
					t.Errorf("Retry-After = %q, in %v, want 1 to 2 seconds", header, wait)
				}
			} else {
				t.Errorf("Retry-After = %q, want seconds or a date", header)
			}
		}
		if seconds != 1 || dates != 1 {
			t.Errorf("%d in seconds and %d as a date, want one of each", seconds, dates)
		}

		time.Sleep(time.Second)
		if got := send(provider, "key-x", sms); got.Code != http.StatusAccepted {
			t.Errorf("after waiting: status = %d, want 202", got.Code)
		}
	})
}

func TestExtraRateLimitAsksForItsWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := memoryStore{}
		provider := mockprovider.New(store, faults(mockprovider.Fault{Kind: mockprovider.RateLimit, Wait: 1500 * time.Millisecond}))
		got := send(provider, "key-1", sms)
		// Rounded up, because coming back too early would only cause another 429.
		if got.Code != http.StatusTooManyRequests || got.Header().Get("Retry-After") != "2" {
			t.Errorf("status = %d, Retry-After = %q, want 429 and 2", got.Code, got.Header().Get("Retry-After"))
		}
		if len(store) != 0 {
			t.Errorf("%d messages sent, want 0", len(store))
		}
	})
}

func newProvider(db *gorm.DB, next ...mockprovider.Fault) http.Handler {
	return mockprovider.New(providerstore.New(db), faults(next...))
}

// faults returns these one after the other, and then none.
func faults(next ...mockprovider.Fault) func() mockprovider.Fault {
	return func() mockprovider.Fault {
		if len(next) == 0 {
			return mockprovider.Fault{}
		}
		fault := next[0]
		next = next[1:]
		return fault
	}
}

func send(provider http.Handler, key, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	provider.ServeHTTP(recorder, request(context.Background(), key, body))
	return recorder
}

func request(ctx context.Context, key, body string) *http.Request {
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/messages", strings.NewReader(body))
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	return req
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

// memoryStore is for tests where time stands still, which a database can't do.
type memoryStore map[string]mockprovider.Message

func (s memoryStore) Find(_ context.Context, key string) (mockprovider.Message, bool, error) {
	m, found := s[key]
	return m, found, nil
}

func (s memoryStore) Save(ctx context.Context, m mockprovider.Message) (mockprovider.Message, error) {
	if ctx.Err() != nil {
		return mockprovider.Message{}, ctx.Err()
	}
	s[m.Key] = m
	return m, nil
}
