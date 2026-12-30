package delivery_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/providerstore"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/queries"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/mockprovider"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
	"github.com/KadirAygumus/case-study-insider/backend/internal/provider"
)

// Everything is real here except the choice of what goes wrong: PostgreSQL, two
// workers, HTTP and our mock provider.
func TestNobodyGetsAMessageTwice(t *testing.T) {
	db := testdb.New(t)
	const people = 40
	var messages []delivery.NewMessage
	for i := range people {
		id, err := testdb.AddUser(db, fmt.Sprintf("user%d@example.com", i), fmt.Sprintf("+999%09d", i))
		if err != nil {
			t.Fatal(err)
		}
		messages = append(messages, delivery.NewMessage{UserID: id, Channel: delivery.SMS, Body: "Merhaba"})
	}
	store := queries.NewDeliveryStore(db)
	if err := testdb.AddCampaign(db, 1); err != nil {
		t.Fatal(err)
	}
	if err := store.Enqueue(t.Context(), 1, messages); err != nil {
		t.Fatal(err)
	}
	// Everyone agreed when the campaign was approved, but one person changed their mind.
	if err := db.Exec("UPDATE users SET sms_opt_in = (id <> ?)", messages[0].UserID).Error; err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	faults := []mockprovider.Kind{mockprovider.Drop, mockprovider.Drop, mockprovider.Drop, mockprovider.Error,
		mockprovider.Error, mockprovider.Reject, mockprovider.RateLimit}
	server := httptest.NewServer(mockprovider.New(providerstore.New(db), func() mockprovider.Fault {
		mu.Lock()
		defer mu.Unlock()
		if len(faults) == 0 {
			return mockprovider.Fault{}
		}
		kind := faults[0]
		faults = faults[1:]
		return mockprovider.Fault{Kind: kind, Wait: time.Second}
	}))
	defer server.Close()

	company := provider.New(server.URL)
	providers := delivery.Providers{SMS: company, Email: company}
	ctx, stop := context.WithCancel(t.Context())
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() { delivery.NewWorker(store, providers, delivery.PerSecond{SMS: 100, Email: 100}).Run(ctx) })
	}
	defer workers.Wait()
	defer stop()

	statuses := func() map[string]int {
		var rows []struct {
			Status string
			N      int
		}
		if err := db.Raw("SELECT status, count(*) AS n FROM messages GROUP BY status").Scan(&rows).Error; err != nil {
			t.Fatal(err)
		}
		counts := map[string]int{}
		for _, row := range rows {
			counts[row.Status] = row.N
		}
		return counts
	}
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if got := statuses(); got["queued"]+got["sending"] == 0 {
			break
		}
	}

	if got := statuses(); got["sent"] != people-2 || got["failed"] != 1 || got["skipped"] != 1 {
		t.Errorf("messages = %v, want %d sent, 1 failed and 1 skipped", got, people-2)
	}
	var received, receivers, withdrawn int
	err := db.Raw("SELECT count(*), count(DISTINCT recipient), count(*) FILTER (WHERE recipient = '+999000000000') FROM provider_messages").
		Row().Scan(&received, &receivers, &withdrawn)
	if err != nil {
		t.Fatal(err)
	}
	if received != people-2 || receivers != people-2 || withdrawn != 0 {
		t.Errorf("%d messages reached %d people, %d without consent, want %d, %d and 0", received, receivers, withdrawn, people-2, people-2)
	}
}

// The provider counts when requests arrive, so this looks at the arrivals too. A few
// more than 100 are allowed, because the network can push requests together.
func TestTwoWorkersShareTheSpeedLimit(t *testing.T) {
	db := testdb.New(t)
	const people = 250
	var messages []delivery.NewMessage
	for i := range people {
		id, err := testdb.AddUser(db, fmt.Sprintf("user%d@example.com", i), fmt.Sprintf("+999%09d", i))
		if err != nil {
			t.Fatal(err)
		}
		messages = append(messages, delivery.NewMessage{UserID: id, Channel: delivery.SMS, Body: "Merhaba"})
	}
	if err := db.Exec("UPDATE users SET sms_opt_in = true").Error; err != nil {
		t.Fatal(err)
	}
	store := queries.NewDeliveryStore(db)
	if err := testdb.AddCampaign(db, 1); err != nil {
		t.Fatal(err)
	}
	if err := store.Enqueue(t.Context(), 1, messages); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var arrivals []time.Time
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		arrivals = append(arrivals, time.Now())
		mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	company := provider.New(server.URL)
	ctx, stop := context.WithTimeout(t.Context(), 4*time.Second)
	defer stop()
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() {
			delivery.NewWorker(store, delivery.Providers{SMS: company, Email: company},
				delivery.PerSecond{SMS: 100, Email: 100}).Run(ctx)
		})
	}
	workers.Wait()

	if len(arrivals) != people {
		t.Fatalf("%d requests in 4 seconds, want %d", len(arrivals), people)
	}
	most := 0
	for i := range arrivals {
		n := 0
		for _, at := range arrivals[i:] {
			if at.Sub(arrivals[i]) < time.Second {
				n++
			}
		}
		most = max(most, n)
	}
	if most > 110 {
		t.Errorf("%d requests in one second, want about 100", most)
	}
}
