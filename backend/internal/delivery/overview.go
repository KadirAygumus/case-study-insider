package delivery

import "context"

// Statuses has every status, in the order in which a message goes through them.
var Statuses = []Status{Queued, Sending, Sent, Failed, Skipped}

// ChannelOverview is the state of one channel, over all campaigns and workers.
type ChannelOverview struct {
	Channel Channel
	// Messages has no entry for a status without messages.
	Messages map[Status]int
	Paused   bool // after a 429
	Stopped  bool // because the provider can't be reached
}

// OverviewStore is what the metrics need from the database.
type OverviewStore interface {
	// Overview returns every channel, also one without messages.
	Overview(ctx context.Context) ([]ChannelOverview, error)
}
