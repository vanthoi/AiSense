package web

import (
	"testing"
	"time"
)

func TestGivingWay(t *testing.T) {
	var g givingWay
	at := time.Unix(1000, 0)
	see := func(after time.Duration, live, all, theirs int, want bool) {
		t.Helper()
		at = at.Add(after)
		var peer *PeerState
		if theirs >= 0 {
			peer = &PeerState{WANs: theirs}
		}
		if got := g.see(at, live, all, peer); got != want {
			t.Errorf("at %d with %d of %d, other %d: got %v", at.Unix(), live, all, theirs, got)
		}
	}
	see(0, 1, 1, 1, false)
	see(3*time.Second, 0, 1, 1, false) // just unplugged
	see(3*time.Second, 1, 1, 1, false) // and back: nothing happens
	see(3*time.Second, 0, 1, 1, false)
	see(loseAfter, 0, 1, 1, true)
	see(3*time.Second, 0, 1, -1, true) // the other stops answering
	see(3*time.Second, 1, 1, 1, true)  // back, but only just
	see(returnAfter, 1, 1, 1, false)
	see(time.Minute, 0, 1, 0, false) // both have nothing: stay
	see(time.Minute, 0, 1, -1, false)
}
