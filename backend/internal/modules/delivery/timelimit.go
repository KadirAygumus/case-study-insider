package delivery

import (
	"context"
	"time"
)

// limitedStore gives every call a time limit, so that a database that hangs can't
// stop the worker forever.
type limitedStore struct {
	store Store
}

func (s limitedStore) Claim(ctx context.Context, r ClaimRequest) ([]Message, error) {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return s.store.Claim(ctx, r)
}

func (s limitedStore) Finish(ctx context.Context, m Message, r Result) error {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return s.store.Finish(ctx, m, r)
}

func (s limitedStore) Recipient(ctx context.Context, userID int64) (Recipient, error) {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return s.store.Recipient(ctx, userID)
}

func (s limitedStore) Paused(ctx context.Context, m Message) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return s.store.Paused(ctx, m)
}

func (s limitedStore) PauseChannel(ctx context.Context, channel Channel, d time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return s.store.PauseChannel(ctx, channel, d)
}

func (s limitedStore) StopChannel(ctx context.Context, channel Channel, probeIn time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return s.store.StopChannel(ctx, channel, probeIn)
}

func (s limitedStore) RestartChannel(ctx context.Context, channel Channel) error {
	ctx, cancel := context.WithTimeout(ctx, databaseTimeout)
	defer cancel()
	return s.store.RestartChannel(ctx, channel)
}
