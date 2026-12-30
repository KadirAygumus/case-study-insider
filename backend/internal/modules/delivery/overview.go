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

// ChannelProgress is how far one campaign is on one channel. Paused and Stopped are
// about the whole channel, because all campaigns share it.
type ChannelProgress struct {
	ChannelOverview
	// MayHaveArrived is how many failed or skipped messages had an attempt without a
	// clear answer, so the person may have received them.
	MayHaveArrived int
	Problems       []Problem
}

// Problem is a reason why messages failed or were skipped.
type Problem struct {
	Status   Status
	Reason   string
	Messages int
}

// OverviewStore reads the state of the queue. Both methods return every channel, also
// one without messages.
type OverviewStore interface {
	Overview(ctx context.Context) ([]ChannelOverview, error)
	// Progress only has the most common problems of each campaign.
	Progress(ctx context.Context, campaignID int64) ([]ChannelProgress, error)
}
