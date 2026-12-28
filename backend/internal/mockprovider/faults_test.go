package mockprovider

import (
	"testing"
	"time"
)

func TestRandomFollowsTheRates(t *testing.T) {
	const requests = 100_000
	rates := Rates{Error: 2, Drop: 1, Reject: 1, Slow: 5, RateLimit: 0.5}
	next := Random(rates)
	counts := map[Kind]int{}
	for range requests {
		fault := next()
		counts[fault.Kind]++
		switch fault.Kind {
		case Slow:
			if fault.Wait < time.Second || fault.Wait > 3*time.Second {
				t.Fatalf("slow answer takes %v, want 1 to 3 seconds", fault.Wait)
			}
		case RateLimit:
			if fault.Wait < time.Second || fault.Wait > 2*time.Second {
				t.Fatalf("429 asks for %v, want 1 to 2 seconds", fault.Wait)
			}
		}
	}

	for kind, percent := range map[Kind]float64{
		Error: 2, Drop: 1, Reject: 1, Slow: 5, RateLimit: 0.5, None: 90.5,
	} {
		// Far wider than chance allows with this many requests.
		got := float64(counts[kind]) / requests * 100
		if got < percent*0.7 || got > percent*1.3 {
			t.Errorf("%q happened in %.2f%% of the requests, want about %v%%", kind, got, percent)
		}
	}
}

func TestRandomCanBeTurnedOff(t *testing.T) {
	next := Random(Rates{})
	for range 10_000 {
		if fault := next(); fault != (Fault{}) {
			t.Fatalf("fault = %+v, want none", fault)
		}
	}
}
