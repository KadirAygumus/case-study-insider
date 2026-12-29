package delivery

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"
)

// Store is what the worker needs from the database, whichever one it is.
type Store interface {
	// Claim takes messages that are due. Nobody else gets them until the lease ends.
	Claim(ctx context.Context, channel Channel, limit int, lease time.Duration) ([]Message, error)
	// Finish returns ErrClaimLost if another worker may have the message by now.
	Finish(ctx context.Context, m Message, r Result) error
	// Recipient reads the consent and the address as they are right now.
	Recipient(ctx context.Context, userID int64) (Recipient, error)
}

const (
	maxAttempts = 6
	// maxAge is how long after approval a message may still be sent. An older offer
	// may no longer be true.
	maxAge = 24 * time.Hour

	batchSize   = 10
	maxInFlight = 50 // per channel, so that slow answers don't hold up the others
	// lease is much longer than one attempt takes, including saving its result.
	lease = time.Minute

	idleWait        = 500 * time.Millisecond // when there is nothing to send
	unreachableWait = 5 * time.Second
	databaseWait    = 2 * time.Second

	saveTries   = 4
	saveTimeout = 2 * time.Second
	saveWait    = 500 * time.Millisecond
)

// Worker sends the messages in the queue. Several can run at the same time.
type Worker struct {
	store     Store
	providers Providers
}

func NewWorker(store Store, providers Providers) *Worker {
	return &Worker{store: store, providers: providers}
}

// Run sends messages until ctx is cancelled. Then it takes no new ones, and returns
// when those it is sending are done.
func (w *Worker) Run(ctx context.Context) {
	var channels sync.WaitGroup
	for _, channel := range []Channel{SMS, Email} {
		channels.Go(func() { w.runChannel(ctx, channel) })
	}
	channels.Wait()
}

func (w *Worker) runChannel(ctx context.Context, channel Channel) {
	inFlight := make(chan struct{}, maxInFlight)
	var sending sync.WaitGroup
	defer sending.Wait()

	for {
		// Room comes first, so that a claimed message never waits for its turn.
		room := reserve(ctx, inFlight)
		if room == 0 {
			return
		}
		messages, err := w.store.Claim(ctx, channel, room, lease)
		for range room - len(messages) {
			<-inFlight
		}
		for _, m := range messages {
			sending.Go(func() {
				defer func() { <-inFlight }()
				// A message that is being sent is finished, even while stopping.
				w.deliver(context.WithoutCancel(ctx), m)
			})
		}
		if err != nil && ctx.Err() == nil {
			slog.Error("could not take messages", "channel", channel, "error", err)
		}
		if err != nil || len(messages) == 0 {
			sleep(ctx, idleWait)
		}
	}
}

// reserve waits for room to send one message, and takes more if it is there. It
// returns 0 when ctx is cancelled.
func reserve(ctx context.Context, inFlight chan struct{}) int {
	if ctx.Err() != nil {
		return 0
	}
	select {
	case inFlight <- struct{}{}:
	case <-ctx.Done():
		return 0
	}
	for room := 1; room < batchSize; room++ {
		select {
		case inFlight <- struct{}{}:
		default:
			return room
		}
	}
	return batchSize
}

func (w *Worker) deliver(ctx context.Context, m Message) {
	result := w.attempt(ctx, m)
	if result.Status != Sent {
		slog.Warn("message not sent", "message", m.ID, "attempt", m.Attempt, "status", result.Status,
			"reason", result.Reason, "retry_in", result.RetryIn)
	}
	w.save(ctx, m, result)
}

// attempt tries to send a message once, if it may still be sent.
func (w *Worker) attempt(ctx context.Context, m Message) Result {
	// This happens when the worker crashes at every attempt.
	if m.Attempt > maxAttempts {
		return Result{Status: Failed, Reason: fmt.Sprintf("no result after %d attempts", maxAttempts)}
	}
	if time.Since(m.QueuedAt) > maxAge {
		return Result{Status: Skipped, Reason: "not sent within 24 hours after approval"}
	}

	// As late as possible, because people can withdraw their consent at any time.
	recipient, err := w.store.Recipient(ctx, m.UserID)
	if err != nil {
		slog.Error("could not read consent", "message", m.ID, "error", err)
		return Result{Status: Queued, Reason: "consent could not be read", RetryIn: databaseWait, Uncounted: true}
	}
	provider, to, agreed := w.providers.SMS, recipient.Phone, recipient.SMSOptIn
	if m.Channel == Email {
		provider, to, agreed = w.providers.Email, recipient.Email, recipient.EmailOptIn
	}
	if !agreed {
		return Result{Status: Skipped, Reason: "consent was withdrawn"}
	}

	answer := provider.Send(ctx, Outgoing{
		// The same for every attempt, so that a repeat isn't sent again.
		Key: fmt.Sprintf("message-%d", m.ID), Channel: m.Channel, To: to, Subject: m.Subject, Body: m.Body,
	})
	switch answer.Kind {
	case Accepted:
		return Result{Status: Sent}
	case Rejected:
		return Result{Status: Failed, Reason: answer.Reason}
	case TooMany:
		return Result{Status: Queued, Reason: answer.Reason, RetryIn: answer.RetryAfter, Uncounted: true}
	case Unreachable:
		return Result{Status: Queued, Reason: answer.Reason, RetryIn: unreachableWait, Uncounted: true}
	}
	if m.Attempt >= maxAttempts {
		return Result{Status: Failed, Reason: fmt.Sprintf("gave up after %d attempts: %s", maxAttempts, answer.Reason)}
	}
	return Result{Status: Queued, Reason: answer.Reason, RetryIn: waitBefore(m.Attempt + 1)}
}

// waitBefore is about 2 seconds before the second attempt, and doubles each time. It
// varies by 20%, so that messages that failed together don't come back together.
func waitBefore(attempt int) time.Duration {
	wait := time.Second << (attempt - 1)
	return time.Duration(float64(wait) * (0.8 + 0.4*rand.Float64()))
}

// save tries a few times. If it can't save the result, the message is sent again with
// the same key when the lease ends, and the provider recognizes it.
func (w *Worker) save(ctx context.Context, m Message, r Result) {
	var err error
	for try := range saveTries {
		if try > 0 {
			sleep(ctx, saveWait)
		}
		if err = w.finish(ctx, m, r); err == nil {
			return
		}
		if errors.Is(err, ErrClaimLost) {
			break
		}
	}
	slog.Error("could not save a result", "message", m.ID, "status", r.Status, "error", err)
}

func (w *Worker) finish(ctx context.Context, m Message, r Result) error {
	ctx, cancel := context.WithTimeout(ctx, saveTimeout)
	defer cancel()
	return w.store.Finish(ctx, m, r)
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
}
