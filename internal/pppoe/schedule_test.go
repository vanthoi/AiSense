package pppoe

import (
	"testing"
	"time"
)

func TestReset(t *testing.T) {
	now := time.Date(2026, 12, 26, 16, 30, 0, 0, time.UTC) // a Saturday
	for _, x := range []struct {
		r    Reset
		want string
	}{
		{Reset{"daily", "04:00", 0}, "2026-12-27 04:00"},
		{Reset{"daily", "16:31", 0}, "2026-12-26 16:31"},
		{Reset{"daily", "16:30", 0}, "2026-12-27 16:30"},
		{Reset{"weekly", "04:00", 6}, "2027-01-02 04:00"},
		{Reset{"weekly", "23:00", 0}, "2026-12-27 23:00"},
		{Reset{"monthly", "04:00", 28}, "2026-12-28 04:00"},
		{Reset{"monthly", "04:00", 1}, "2027-01-01 04:00"},
	} {
		if g := x.r.Next(now).Format("2006-01-02 15:04"); g != x.want {
			t.Errorf("%+v: %s, want %s", x.r, g, x.want)
		}
	}
	if !(Reset{}).Next(now).IsZero() {
		t.Error("off means never")
	}
}

func TestForcedMTU(t *testing.T) {
	s := newSession(Config{MTU: 1492, forced: 1500}, func(control) {}, nil, nil)
	if s.mtu() != 1500 {
		t.Errorf("MTU %d", s.mtu())
	}
}
