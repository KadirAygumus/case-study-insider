package delivery

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var (
	reachable = Recipient{Phone: "+999000000001", Email: "ayse@example.com", SMSOptIn: true, EmailOptIn: true}
	errDown   = errors.New("database is down")
	speeds    = PerSecond{SMS: 100, Email: 5}
)

func TestAnswerDecidesWhatHappens(t *testing.T) {
	tests := []struct {
		name    string
		attempt int
		answer  Answer
		want    Result // RetryIn is checked separately
	}{
		{"accepted", 1, Answer{Kind: Accepted}, Result{Status: Sent}},
		{"rejected", 1, Answer{Kind: Rejected, Reason: "bad number"}, Result{Status: Failed, Reason: "bad number"}},
		{"unclear", 5, Answer{Kind: Unclear, Reason: "no answer"}, Result{Status: Queued, Reason: "no answer", Unclear: true}},
		{"unclear at the last attempt", 6, Answer{Kind: Unclear, Reason: "no answer"}, Result{Status: Failed, Reason: "gave up after 6 attempts: no answer", Unclear: true}},
		{"too many, even at the last attempt", 6, Answer{Kind: TooMany, Reason: "429", RetryAfter: 7 * time.Second}, Result{Status: Queued, Reason: "429", RetryIn: 7 * time.Second, Uncounted: true}},
		{"unreachable, even at the last attempt", 6, Answer{Kind: Unreachable, Reason: "down"}, Result{Status: Queued, Reason: "down", RetryIn: unreachableWait, Uncounted: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &fakeProvider{answer: tt.answer}
			got := NewWorker(&fakeStore{recipient: reachable}, both(provider), speeds).attempt(t.Context(), newMessage(1, tt.attempt))
			if tt.answer.Kind == Unclear && tt.want.Status == Queued {
				if got.RetryIn < 25*time.Second || got.RetryIn > 39*time.Second {
					t.Errorf("tries again in %v, want about 32s", got.RetryIn)
				}
				got.RetryIn = 0
			}
			if got != tt.want {
				t.Errorf("attempt() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestOutgoingMessage(t *testing.T) {
	sms, email := &fakeProvider{answer: Answer{Kind: Accepted}}, &fakeProvider{answer: Answer{Kind: Accepted}}
	worker := NewWorker(&fakeStore{recipient: reachable}, Providers{SMS: sms, Email: email}, speeds)
	first := newMessage(7, 1)
	second := first
	second.Attempt, second.Claim = 2, "another claim"
	third := Message{ID: 8, Channel: Email, Subject: "Konu", Body: "Selam", Attempt: 1, QueuedAt: time.Now()}
	for _, m := range []Message{first, second, third} {
		worker.attempt(t.Context(), m)
	}

	text := Outgoing{Key: "message-7", Channel: SMS, To: "+999000000001", Body: "Merhaba"}
	if want := []Outgoing{text, text}; fmt.Sprint(sms.got) != fmt.Sprint(want) {
		t.Errorf("the SMS provider got %+v, want %+v", sms.got, want)
	}
	want := []Outgoing{{Key: "message-8", Channel: Email, To: "ayse@example.com", Subject: "Konu", Body: "Selam"}}
	if fmt.Sprint(email.got) != fmt.Sprint(want) {
		t.Errorf("the email provider got %+v, want %+v", email.got, want)
	}
}

func TestMessageThatMayNotBeSent(t *testing.T) {
	old, crashed := newMessage(1, 1), newMessage(1, 7)
	old.QueuedAt = time.Now().Add(-24*time.Hour - time.Minute)
	email := newMessage(1, 1)
	email.Channel = Email

	tests := []struct {
		name    string
		message Message
		store   *fakeStore
		want    Result
	}{
		{"no SMS consent", newMessage(1, 1), &fakeStore{recipient: Recipient{Phone: "+999000000001", EmailOptIn: true}}, Result{Status: Skipped, Reason: "consent"}},
		{"no email consent", email, &fakeStore{recipient: Recipient{Email: "a@example.com", SMSOptIn: true}}, Result{Status: Skipped, Reason: "consent"}},
		{"older than a day", old, &fakeStore{recipient: reachable}, Result{Status: Skipped, Reason: "24 hours"}},
		{"crashed at every attempt", crashed, &fakeStore{recipient: reachable}, Result{Status: Failed, Reason: "6 attempts"}},
		{"consent can't be read", newMessage(1, 1), &fakeStore{recipientErr: errDown}, Result{Status: Queued, Reason: "consent", Uncounted: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &fakeProvider{answer: Answer{Kind: Accepted}}
			got := NewWorker(tt.store, both(provider), speeds).attempt(t.Context(), tt.message)
			if len(provider.got) != 0 {
				t.Errorf("sent %+v, want nothing", provider.got)
			}
			if got.Status != tt.want.Status || !strings.Contains(got.Reason, tt.want.Reason) || got.Uncounted != tt.want.Uncounted {
				t.Errorf("attempt() = %+v, want %+v", got, tt.want)
			}
			if got.Status == Queued && got.RetryIn <= 0 {
				t.Error("it would try again without waiting")
			}
		})
	}
}

func TestMessageJustUnderADayOldIsSent(t *testing.T) {
	m := newMessage(1, 1)
	m.QueuedAt = time.Now().Add(-24*time.Hour + time.Minute)
	provider := &fakeProvider{answer: Answer{Kind: Accepted}}
	if got := NewWorker(&fakeStore{recipient: reachable}, both(provider), speeds).attempt(t.Context(), m); got.Status != Sent {
		t.Errorf("attempt() = %+v, want sent", got)
	}
}

func TestWaitsGetLonger(t *testing.T) {
	for attempt, seconds := range map[int]float64{1: 2, 2: 4, 3: 8, 4: 16, 5: 32} {
		different := map[time.Duration]bool{}
		for range 200 {
			got := waitBefore(attempt + 1)
			different[got] = true
			if got.Seconds() < seconds*0.8 || got.Seconds() > seconds*1.2 {
				t.Fatalf("after attempt %d: %v, want about %vs", attempt, got, seconds)
			}
		}
		if len(different) < 100 {
			t.Errorf("after attempt %d: only %d different waits, so failed messages come back together", attempt, len(different))
		}
	}
}

func TestSlowAnswerDoesNotHoldUpTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &fakeStore{recipient: reachable, queue: messages(30)}
		provider := &fakeProvider{answer: Answer{Kind: Accepted}, slow: map[string]time.Duration{"message-1": 5 * time.Second}}
		stop := start(t, NewWorker(store, both(provider), speeds))
		defer stop()

		time.Sleep(time.Second)
		synctest.Wait()
		if got := store.count(Sent); got != 29 {
			t.Errorf("%d messages sent after a second, want 29", got)
		}
		time.Sleep(5 * time.Second)
		synctest.Wait()
		if got := store.count(Sent); got != 30 {
			t.Errorf("%d messages sent, want 30", got)
		}
	})
}

func TestWorkerLimitsWhatItSendsAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &fakeStore{recipient: reachable, queue: messages(200)}
		provider := &fakeProvider{answer: Answer{Kind: Accepted}, slowAll: time.Second}
		stop := start(t, NewWorker(store, both(provider), speeds))
		defer stop()

		time.Sleep(10 * time.Second)
		synctest.Wait()
		if provider.most != maxInFlight {
			t.Errorf("at most %d at once, want %d", provider.most, maxInFlight)
		}
		if got := store.count(Sent); got != 200 {
			t.Errorf("%d messages sent, want 200", got)
		}
	})
}

func TestStoppingFinishesWhatIsBeingSent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &fakeStore{recipient: reachable, queue: messages(100)}
		provider := &fakeProvider{answer: Answer{Kind: Accepted}, slowAll: 3 * time.Second}
		stop := start(t, NewWorker(store, both(provider), speeds))
		time.Sleep(time.Second)

		began := time.Now()
		stop()

		if took := time.Since(began); took != 2*time.Second {
			t.Errorf("stopping took %v, want 2s for the messages in progress", took)
		}
		if sent, waiting := store.count(Sent), len(store.queue); sent != maxInFlight || waiting != 100-maxInFlight {
			t.Errorf("%d sent and %d waiting, want %d and %d", sent, waiting, maxInFlight, 100-maxInFlight)
		}
	})
}

func TestWorkerSurvivesADatabaseOutage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &fakeStore{recipient: reachable, queue: messages(1), claimErrs: 3, finishErrs: 2}
		provider := &fakeProvider{answer: Answer{Kind: Accepted}}
		stop := start(t, NewWorker(store, both(provider), speeds))
		defer stop()

		time.Sleep(20 * time.Second)
		synctest.Wait()
		if store.count(Sent) != 1 || len(provider.got) != 1 {
			t.Errorf("%d saved as sent after %d requests, want 1 and 1", store.count(Sent), len(provider.got))
		}
	})
}

func TestLostClaimIsNotSavedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &fakeStore{recipient: reachable, queue: messages(1), lostClaim: true}
		stop := start(t, NewWorker(store, both(&fakeProvider{answer: Answer{Kind: Accepted}}), speeds))
		time.Sleep(20 * time.Second)
		stop()
		if store.finishes != 1 {
			t.Errorf("tried to save %d times, want 1, because another worker has the message", store.finishes)
		}
	})
}

func TestAnswerChangesTheChannel(t *testing.T) {
	tests := []struct {
		name   string
		answer Answer
		probe  bool
		want   []string
	}{
		{"accepted", Answer{Kind: Accepted}, false, nil},
		{"unclear", Answer{Kind: Unclear}, false, nil},
		{"429", Answer{Kind: TooMany, RetryAfter: 7 * time.Second}, false, []string{"pause sms 7s"}},
		{"unreachable", Answer{Kind: Unreachable}, false, []string{"stop sms 10s"}},
		{"accepted probe", Answer{Kind: Accepted}, true, []string{"restart sms"}},
		{"rejected probe", Answer{Kind: Rejected}, true, []string{"restart sms"}},
		{"429 for a probe", Answer{Kind: TooMany, RetryAfter: 7 * time.Second}, true, []string{"pause sms 7s", "restart sms"}},
		{"unreachable probe", Answer{Kind: Unreachable}, true, []string{"stop sms 10s"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{recipient: reachable}
			m := newMessage(1, 1)
			m.Probe = tt.probe
			NewWorker(store, both(&fakeProvider{answer: tt.answer}), speeds).attempt(t.Context(), m)
			if !slices.Equal(store.changes, tt.want) {
				t.Errorf("changes = %q, want %q", store.changes, tt.want)
			}
		})
	}
}

// Otherwise every message that became too old during a long outage would cost 10
// seconds.
func TestSkippedProbeIsFollowedByAnother(t *testing.T) {
	store := &fakeStore{recipient: Recipient{}}
	m := newMessage(1, 1)
	m.Probe = true
	got := NewWorker(store, both(&fakeProvider{}), speeds).attempt(t.Context(), m)
	if got.Status != Skipped || !slices.Equal(store.changes, []string{"stop sms 0s"}) {
		t.Errorf("attempt() = %+v with changes %q, want it skipped and a new probe right away", got, store.changes)
	}
}

func TestPausedMessageGoesBack(t *testing.T) {
	for name, store := range map[string]*fakeStore{
		"paused":           {recipient: reachable, paused: true},
		"can't be checked": {recipient: reachable, pausedErr: errDown},
	} {
		t.Run(name, func(t *testing.T) {
			provider := &fakeProvider{answer: Answer{Kind: Accepted}}
			got := NewWorker(store, both(provider), speeds).attempt(t.Context(), newMessage(1, 6))
			if len(provider.got) != 0 || got.Status != Queued || !got.Uncounted || got.Reason == "" {
				t.Errorf("attempt() = %+v after %d requests, want it back in the queue without a request", got, len(provider.got))
			}
		})
	}
}

func TestMessageWaitsForItsSendingTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := messages(3)
		for i := range queue {
			queue[i].SendAt = time.Now().Add(time.Duration(i) * time.Second)
		}
		store := &fakeStore{recipient: reachable, queue: queue}
		stop := start(t, NewWorker(store, both(&fakeProvider{answer: Answer{Kind: Accepted}}), speeds))
		defer stop()
		for want := 1; want <= 3; want++ {
			time.Sleep(500 * time.Millisecond)
			synctest.Wait()
			if got := store.count(Sent); got != want {
				t.Errorf("%d sent, want %d", got, want)
			}
			time.Sleep(500 * time.Millisecond)
		}
	})
}

func TestStoppingGivesBackWhatIsWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := messages(2)
		queue[1].SendAt = time.Now().Add(10 * time.Second)
		store := &fakeStore{recipient: reachable, queue: queue}
		provider := &fakeProvider{answer: Answer{Kind: Accepted}, slowAll: 3 * time.Second}
		stop := start(t, NewWorker(store, both(provider), speeds))
		time.Sleep(time.Second)

		began := time.Now()
		stop()

		if took := time.Since(began); took != 2*time.Second || len(provider.got) != 1 {
			t.Errorf("stopping took %v and %d requests, want 2s and 1", took, len(provider.got))
		}
		if store.count(Sent) != 1 || store.count(Queued) != 1 {
			t.Errorf("results = %+v, want 1 sent and 1 back in the queue", store.results)
		}
		for _, r := range store.results {
			if r.Status == Queued && (!r.Uncounted || r.RetryIn != 0) {
				t.Errorf("given back as %+v, want it uncounted and without a wait", r)
			}
		}
	})
}

func TestWorkerAsksForTheSpeedOfTheChannel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &fakeStore{recipient: reachable}
		stop := start(t, NewWorker(store, both(&fakeProvider{}), speeds))
		time.Sleep(time.Second)
		stop()
		gaps := map[Channel]time.Duration{}
		for _, r := range store.requests {
			gaps[r.Channel] = r.Gap
			if r.Limit != batchSize || r.Lease != lease || r.MaxAhead != maxAhead || r.ProbeEvery != probeEvery {
				t.Errorf("request = %+v", r)
			}
		}
		if gaps[SMS] != 10*time.Millisecond || gaps[Email] != 200*time.Millisecond {
			t.Errorf("gaps = %v, want 10ms for 100 SMS and 200ms for 5 emails a second", gaps)
		}
	})
}

func newMessage(id int64, attempt int) Message {
	return Message{ID: id, UserID: id, Channel: SMS, Body: "Merhaba", Attempt: attempt, Claim: "claim", QueuedAt: time.Now()}
}

// both is for tests where the channel doesn't matter.
func both(p Provider) Providers {
	return Providers{SMS: p, Email: p}
}

func messages(n int) []Message {
	all := make([]Message, n)
	for i := range all {
		all[i] = newMessage(int64(i+1), 1)
	}
	return all
}

// start returns a function that stops the worker and waits for it.
func start(t *testing.T, w *Worker) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Run(ctx)
	}()
	return func() {
		cancel()
		<-done
	}
}

type fakeStore struct {
	mu           sync.Mutex
	queue        []Message // only SMS
	results      []Result
	finishes     int
	recipient    Recipient
	recipientErr error
	claimErrs    int // how many calls fail first
	finishErrs   int
	lostClaim    bool
	paused       bool
	pausedErr    error
	requests     []ClaimRequest
	changes      []string // to the channels
}

func (s *fakeStore) Claim(_ context.Context, r ClaimRequest) ([]Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, r)
	if r.Channel != SMS {
		return nil, nil
	}
	if s.claimErrs > 0 {
		s.claimErrs--
		return nil, errDown
	}
	n := min(r.Limit, len(s.queue))
	taken := s.queue[:n]
	s.queue = s.queue[n:]
	return taken, nil
}

func (s *fakeStore) Finish(_ context.Context, _ Message, r Result) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finishes++
	if s.lostClaim {
		return fmt.Errorf("message 1: %w", ErrClaimLost)
	}
	if s.finishErrs > 0 {
		s.finishErrs--
		return errDown
	}
	s.results = append(s.results, r)
	return nil
}

func (s *fakeStore) Recipient(context.Context, int64) (Recipient, error) {
	return s.recipient, s.recipientErr
}

func (s *fakeStore) Paused(context.Context, Message) (bool, error) {
	return s.paused, s.pausedErr
}

func (s *fakeStore) PauseChannel(_ context.Context, channel Channel, d time.Duration) error {
	return s.change(fmt.Sprintf("pause %s %v", channel, d))
}

func (s *fakeStore) StopChannel(_ context.Context, channel Channel, probeIn time.Duration) error {
	return s.change(fmt.Sprintf("stop %s %v", channel, probeIn))
}

func (s *fakeStore) RestartChannel(_ context.Context, channel Channel) error {
	return s.change(fmt.Sprintf("restart %s", channel))
}

func (s *fakeStore) change(what string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.changes = append(s.changes, what)
	return nil
}

func (s *fakeStore) count(status Status) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, r := range s.results {
		if r.Status == status {
			n++
		}
	}
	return n
}

type fakeProvider struct {
	mu        sync.Mutex
	answer    Answer
	slow      map[string]time.Duration // by key
	slowAll   time.Duration
	got       []Outgoing
	now, most int // how many requests at once
}

func (p *fakeProvider) Send(ctx context.Context, o Outgoing) Answer {
	p.mu.Lock()
	p.got = append(p.got, o)
	p.now++
	p.most = max(p.most, p.now)
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		p.now--
		p.mu.Unlock()
	}()
	select {
	case <-time.After(p.slowAll + p.slow[o.Key]):
		return p.answer
	case <-ctx.Done():
		return Answer{Kind: Unclear, Reason: "cancelled"}
	}
}
