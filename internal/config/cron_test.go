package config

import (
	"testing"
	"time"
)

func TestCronTimes(t *testing.T) {
	at := func(s string) time.Time { x, _ := time.Parse("2006-01-02 15:04", s); return x }
	for _, c := range []struct {
		when, at string
		want     bool
	}{
		{"* * * * *", "2026-12-26 10:11", true},
		{"*/15 * * * *", "2026-12-26 10:30", true},
		{"*/15 * * * *", "2026-12-26 10:31", false},
		{"5 3 * * *", "2026-12-26 03:05", true},
		{"0 8-17/3 * * 1-5", "2026-12-28 14:00", true},  // Monday
		{"0 8-17/3 * * 1-5", "2026-12-26 14:00", false}, // Saturday
		{"0 0 * * 7", "2026-12-27 00:00", true},         // Sunday as 7
		{"0 0 1 * 6", "2026-12-26 00:00", true},         // day or weekday
		{"@monthly", "2027-01-01 00:00", true},
	} {
		x, err := ParseTimes(c.when)
		if err != nil || x.Match(at(c.at)) != c.want {
			t.Error(c.when, c.at, err)
		}
	}
	for _, bad := range []string{"", "* * * *", "60 * * * *", "* * 0 * *", "1-0 * * * *", "*/0 * * * *", "a * * * *"} {
		if _, err := ParseTimes(bad); err == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestEqualEmptyLists(t *testing.T) {
	a, b := &Config{}, &Config{}
	a.Notify.Email.To = []string{}
	a.UPnP.Rules = []string{}
	a.IGMP.Downstream = []string{}
	if !a.Equal(b) || !b.Equal(a) {
		t.Error("an empty list is no change")
	}
}
