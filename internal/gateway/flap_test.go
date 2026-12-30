package gateway

import (
	"testing"
	"time"
)

func TestUnstable(t *testing.T) {
	m := &Monitor{}
	now := time.Now()
	for _, ago := range []time.Duration{20 * time.Minute, 5 * time.Minute, 5*time.Minute - time.Second, time.Minute} {
		m.failed("WAN", now.Add(-ago))
	}
	if got := m.Unstable(); len(got) != 0 {
		t.Error("two failures lately are no flapping:", got)
	}
	m.failed("WAN", now)
	if got := m.Unstable(); len(got) != 1 || got[0] != "WAN" {
		t.Error(got)
	}
}
