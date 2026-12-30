package config

import (
	"testing"
	"time"
)

func TestScheduleActive(t *testing.T) {
	at := func(day int, clock string) time.Time { // 2026-12-27 is a Sunday
		x, err := time.Parse("2006-01-02 15:04", "2026-12-27 "+clock)
		if err != nil {
			t.Fatal(err)
		}
		return x.AddDate(0, 0, day)
	}
	night := Schedule{Days: []int{1}, From: "22:00", To: "06:00"}
	for _, c := range []struct {
		t  time.Time
		on bool
	}{{at(1, "21:59"), false}, {at(1, "22:00"), true}, {at(2, "05:59"), true}, {at(2, "06:00"), false}, {at(2, "23:00"), false}, {at(1, "05:00"), false}} {
		if night.Active(c.t) != c.on {
			t.Error(c.t, c.on)
		}
	}
	day := Schedule{Days: []int{0}, From: "08:00", To: "17:00"}
	if !day.Active(at(0, "12:00")) || day.Active(at(1, "12:00")) || day.Active(at(0, "17:00")) {
		t.Error("day window")
	}
}
