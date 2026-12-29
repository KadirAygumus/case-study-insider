package delivery

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestFrozenDatabaseDoesNotBlockTheWorker(t *testing.T) {
	calls := map[string]func(context.Context, Store) error{
		"Claim":          func(ctx context.Context, s Store) error { _, err := s.Claim(ctx, ClaimRequest{}); return err },
		"Finish":         func(ctx context.Context, s Store) error { return s.Finish(ctx, Message{}, Result{}) },
		"Recipient":      func(ctx context.Context, s Store) error { _, err := s.Recipient(ctx, 1); return err },
		"Paused":         func(ctx context.Context, s Store) error { _, err := s.Paused(ctx, Message{}); return err },
		"PauseChannel":   func(ctx context.Context, s Store) error { return s.PauseChannel(ctx, SMS, time.Second) },
		"StopChannel":    func(ctx context.Context, s Store) error { return s.StopChannel(ctx, SMS, time.Second) },
		"RestartChannel": func(ctx context.Context, s Store) error { return s.RestartChannel(ctx, SMS) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				// Far longer than the worker may wait, so that the test still ends.
				ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
				defer cancel()
				began := time.Now()
				err := call(ctx, NewWorker(frozenStore{}, Providers{}, speeds).store)
				if took := time.Since(began); took != databaseTimeout || !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("returned %v after %v, want a timeout after %v", err, took, databaseTimeout)
				}
			})
		})
	}
}

// frozenStore accepts every call and never answers.
type frozenStore struct{}

func frozen(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (frozenStore) Claim(ctx context.Context, _ ClaimRequest) ([]Message, error) {
	return nil, frozen(ctx)
}
func (frozenStore) Finish(ctx context.Context, _ Message, _ Result) error { return frozen(ctx) }
func (frozenStore) Recipient(ctx context.Context, _ int64) (Recipient, error) {
	return Recipient{}, frozen(ctx)
}
func (frozenStore) Paused(ctx context.Context, _ Message) (bool, error) { return false, frozen(ctx) }
func (frozenStore) PauseChannel(ctx context.Context, _ Channel, _ time.Duration) error {
	return frozen(ctx)
}
func (frozenStore) StopChannel(ctx context.Context, _ Channel, _ time.Duration) error {
	return frozen(ctx)
}
func (frozenStore) RestartChannel(ctx context.Context, _ Channel) error { return frozen(ctx) }
