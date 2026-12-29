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
	// Claim takes messages that are due and gives each a sending time. Nobody else
	// gets them until the lease ends. A paused channel gives nothing.
	Claim(ctx context.Context, r ClaimRequest) ([]Message, error)
	// Finish returns ErrClaimLost if another worker may have the message by now.
	Finish(ctx context.Context, m Message, r Result) error
	// Recipient reads the consent and the address as they are right now.
	Recipient(ctx context.Context, userID int64) (Recipient, error)

	// Paused tells whether the message has to wait because its channel is paused, or
	// stopped and this isn't the probe.
	Paused(ctx context.Context, m Message) (bool, error)
	// PauseChannel never makes a longer pause shorter.
	PauseChannel(ctx context.Context, channel Channel, d time.Duration) error
	// StopChannel is for a provider that can't be reached. One message is tried after probeIn.
	StopChannel(ctx context.Context, channel Channel, probeIn time.Duration) error
	RestartChannel(ctx context.Context, channel Channel) error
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

	// maxAhead keeps a slow channel from giving out messages whose lease ends before
	// their sending time.
	maxAhead = time.Second

	idleWait        = 500 * time.Millisecond // when there is nothing to send
	unreachableWait = 5 * time.Second        // for one message
	probeEvery      = 10 * time.Second       // for its whole channel
	databaseWait    = 2 * time.Second

	saveTries   = 4
	saveTimeout = 2 * time.Second
	saveWait    = 500 * time.Millisecond
)

// Worker sends the messages in the queue. Several can run at the same time.
type Worker struct {
	store     Store
	providers Providers
	speeds    PerSecond
}

// PerSecond is how many messages all workers together may send on each channel.
type PerSecond struct {
	SMS   int
	Email int
}

func NewWorker(store Store, providers Providers, speeds PerSecond) *Worker {
	return &Worker{store: store, providers: providers, speeds: speeds}
}

// Run sends messages until ctx is cancelled. Then it takes no new ones, and returns
// when those it is sending are done. Those that still wait for their time go back.
func (w *Worker) Run(ctx context.Context) {
	var channels sync.WaitGroup
	channels.Go(func() { w.runChannel(ctx, SMS, w.speeds.SMS) })
	channels.Go(func() { w.runChannel(ctx, Email, w.speeds.Email) })
	channels.Wait()
}

func (w *Worker) runChannel(ctx context.Context, channel Channel, perSecond int) {
	request := ClaimRequest{
		Channel: channel, Limit: batchSize, Lease: lease, Gap: time.Second / time.Duration(perSecond),
		MaxAhead: maxAhead, ProbeEvery: probeEvery,
	}
	inFlight := make(chan struct{}, maxInFlight)
	var sending sync.WaitGroup
	defer sending.Wait()

	// Room comes first, so that a claimed message only waits for its sending time.
	for reserve(ctx, inFlight) {
		messages, err := w.store.Claim(ctx, request)
		for range batchSize - len(messages) {
			<-inFlight
		}
		for _, m := range messages {
			sending.Go(func() {
				defer func() { <-inFlight }()
				w.deliver(ctx, m)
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

// reserve waits for room to send a whole batch. It returns false when ctx is cancelled.
func reserve(ctx context.Context, inFlight chan struct{}) bool {
	for range batchSize {
		select {
		case inFlight <- struct{}{}:
		case <-ctx.Done():
			return false
		}
	}
	return ctx.Err() == nil
}

func (w *Worker) deliver(ctx context.Context, m Message) {
	sleep(ctx, time.Until(m.SendAt))
	result := Result{Status: Queued, Reason: "the worker was stopped", Uncounted: true}
	stopping := ctx.Err() != nil
	// From here on the message is finished, even while stopping.
	ctx = context.WithoutCancel(ctx)
	if !stopping {
		result = w.attempt(ctx, m)
	}
	// An uncounted result is about the channel or the database, which has its own log.
	if result.Status != Sent && !result.Uncounted {
		slog.Warn("message not sent", "message", m.ID, "attempt", m.Attempt, "status", result.Status,
			"reason", result.Reason, "retry_in", result.RetryIn)
	}
	w.save(ctx, m, result)
}

// attempt tries to send a message once, if it may still be sent.
func (w *Worker) attempt(ctx context.Context, m Message) Result {
	provider, to, problem := w.prepare(ctx, m)
	if problem != nil {
		if m.Probe && problem.Status != Queued {
			// It told us nothing about the provider, so the next message tries right away.
			logChange(m.Channel, w.store.StopChannel(ctx, m.Channel, 0))
		}
		return *problem
	}

	answer := provider.Send(ctx, Outgoing{
		// The same for every attempt, so that a repeat isn't sent again.
		Key: fmt.Sprintf("message-%d", m.ID), Channel: m.Channel, To: to, Subject: m.Subject, Body: m.Body,
	})
	w.updateChannel(ctx, m, answer)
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

// prepare returns where the message goes, or a problem if it may not be sent now.
func (w *Worker) prepare(ctx context.Context, m Message) (provider Provider, to string, problem *Result) {
	// This happens when the worker crashes at every attempt.
	if m.Attempt > maxAttempts {
		return nil, "", &Result{Status: Failed, Reason: fmt.Sprintf("no result after %d attempts", maxAttempts)}
	}
	if time.Since(m.QueuedAt) > maxAge {
		return nil, "", &Result{Status: Skipped, Reason: "not sent within 24 hours after approval"}
	}
	paused, err := w.store.Paused(ctx, m)
	if err != nil {
		slog.Error("could not read whether the channel is paused", "message", m.ID, "error", err)
		return nil, "", &Result{Status: Queued, Reason: "the pause could not be read", RetryIn: databaseWait, Uncounted: true}
	}
	if paused {
		return nil, "", &Result{Status: Queued, Reason: "the channel is paused", Uncounted: true}
	}

	// As late as possible, because people can withdraw their consent at any time.
	recipient, err := w.store.Recipient(ctx, m.UserID)
	if err != nil {
		slog.Error("could not read consent", "message", m.ID, "error", err)
		return nil, "", &Result{Status: Queued, Reason: "consent could not be read", RetryIn: databaseWait, Uncounted: true}
	}
	provider, to, agreed := w.providers.SMS, recipient.Phone, recipient.SMSOptIn
	if m.Channel == Email {
		provider, to, agreed = w.providers.Email, recipient.Email, recipient.EmailOptIn
	}
	if !agreed {
		return nil, "", &Result{Status: Skipped, Reason: "consent was withdrawn"}
	}
	return provider, to, nil
}

// updateChannel tells all workers what the answer means for the whole channel.
func (w *Worker) updateChannel(ctx context.Context, m Message, answer Answer) {
	if answer.Kind == Unreachable {
		slog.Warn("channel stopped", "channel", m.Channel, "reason", answer.Reason, "next_try_in", probeEvery)
		logChange(m.Channel, w.store.StopChannel(ctx, m.Channel, probeEvery))
		return
	}
	// The pause comes before the restart, so that nothing is sent in between.
	if answer.Kind == TooMany {
		slog.Warn("channel paused", "channel", m.Channel, "reason", answer.Reason, "pause", answer.RetryAfter)
		logChange(m.Channel, w.store.PauseChannel(ctx, m.Channel, answer.RetryAfter))
	}
	if m.Probe {
		slog.Info("channel works again", "channel", m.Channel)
		logChange(m.Channel, w.store.RestartChannel(ctx, m.Channel))
	}
}

// logChange only logs a failure, because the next answer from the provider brings the
// same change again.
func logChange(channel Channel, err error) {
	if err != nil {
		slog.Error("could not change the channel", "channel", channel, "error", err)
	}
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
