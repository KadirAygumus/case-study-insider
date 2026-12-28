package mockprovider

import (
	"testing"
	"testing/synctest"
	"time"
)

// Time stands still in a synctest bubble, except while sleeping.
func TestLimitAppliesToAnySecond(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLimiter()
		takeMany := func(n int) {
			t.Helper()
			for i := range n {
				if wait := l.take("sms"); wait != 0 {
					t.Fatalf("request %d has to wait %v", i+1, wait)
				}
			}
		}

		takeMany(60)
		time.Sleep(600 * time.Millisecond)
		takeMany(40)
		if wait := l.take("sms"); wait != 400*time.Millisecond {
			t.Errorf("request 101 waits %v, want 400ms", wait)
		}
		if wait := l.take("email"); wait != 0 {
			t.Errorf("email waits %v, but only SMS is at its limit", wait)
		}

		time.Sleep(400 * time.Millisecond)
		// The first 60 are a second old, but the other 40 still count. The refused
		// request doesn't.
		takeMany(60)
		if wait := l.take("sms"); wait != 600*time.Millisecond {
			t.Errorf("the next request waits %v, want 600ms", wait)
		}
	})
}
