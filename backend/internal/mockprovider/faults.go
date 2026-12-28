package mockprovider

import (
	"math/rand/v2"
	"time"
)

// Fault is something that goes wrong with one request.
type Fault struct {
	Kind Kind
	// Wait is how long a slow answer takes, or what a 429 asks for.
	Wait time.Duration
}

type Kind string

const (
	None      Kind = ""
	Error     Kind = "error"      // a temporary error, nothing is sent
	Drop      Kind = "drop"       // sent, but the connection drops before the answer
	Reject    Kind = "reject"     // the address is invalid, so trying again is pointless
	Slow      Kind = "slow"       // sent, but the answer takes a while
	RateLimit Kind = "rate_limit" // a 429, although the limit isn't reached
)

// Rates is how often each fault happens, in percent of the requests.
type Rates struct {
	Error     float64
	Drop      float64
	Reject    float64
	Slow      float64
	RateLimit float64
}

// Random picks a fault for each request.
func Random(r Rates) func() Fault {
	return func() Fault {
		roll := rand.Float64() * 100
		for _, f := range []struct {
			kind    Kind
			percent float64
		}{
			{Error, r.Error}, {Drop, r.Drop}, {Reject, r.Reject}, {Slow, r.Slow}, {RateLimit, r.RateLimit},
		} {
			if roll >= f.percent {
				roll -= f.percent
				continue
			}
			switch f.kind {
			case Slow:
				return Fault{Kind: Slow, Wait: between(time.Second, 3*time.Second)}
			case RateLimit:
				return Fault{Kind: RateLimit, Wait: between(time.Second, 2*time.Second)}
			default:
				return Fault{Kind: f.kind}
			}
		}
		return Fault{}
	}
}

func between(low, high time.Duration) time.Duration {
	return low + rand.N(high-low)
}
