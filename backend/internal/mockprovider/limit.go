package mockprovider

import (
	"sync"
	"time"
)

// perSecond is how many requests each channel accepts in any second.
const perSecond = 100

// limiter counts in memory, so only one copy of the provider can run.
type limiter struct {
	mu       sync.Mutex
	accepted map[string][]time.Time // per channel, oldest first
}

func newLimiter() *limiter {
	return &limiter{accepted: map[string][]time.Time{}}
}

// take returns 0 if the request fits in the limit, and otherwise how long to wait.
func (l *limiter) take(channel string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	recent := l.accepted[channel]
	for len(recent) > 0 && now.Sub(recent[0]) >= time.Second {
		recent = recent[1:]
	}
	if len(recent) >= perSecond {
		l.accepted[channel] = recent
		return time.Second - now.Sub(recent[0])
	}
	l.accepted[channel] = append(recent, now)
	return 0
}
