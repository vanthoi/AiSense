package engine

import (
	"testing"
	"time"

	"aisense/internal/config"
)

func TestSchedulesTurnStricter(t *testing.T) {
	clock := time.Date(2026, 12, 27, 21, 0, 0, 0, time.UTC) // Sunday
	e := &Engine{Now: func() time.Time { return clock }}
	c := config.Default([]config.Interface{{ID: "lan", Name: "LAN", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.Schedules = []config.Schedule{{ID: "s", Name: "night", Days: []int{0}, From: "22:00", To: "23:00"}}
	c.Rules = []config.Rule{{ID: "b", Enabled: true, Interface: "lan", Action: "block", Src: "192.168.1.9", Schedule: "s"},
		{ID: "p", Enabled: true, Interface: "lan", Action: "pass", Src: "lan:net", Schedule: "s"}}
	if got := e.schedules(c); len(got) != 0 {
		t.Error("nothing changes on the first look", got)
	}
	if at := c.At(clock); at.Rules[0].Enabled || !c.Rules[0].Enabled {
		t.Error("outside its time a rule is off, in a copy")
	}
	clock = clock.Add(90 * time.Minute)
	if got := e.schedules(c); len(got) != 1 || got[0].ID != "b" || sources(c, got[0])[0].String() != "192.168.1.9/32" {
		t.Error("the block began", got)
	}
	clock = clock.Add(time.Hour)
	if got := e.schedules(c); len(got) != 1 || got[0].ID != "p" || sources(c, got[0])[0].String() != "192.168.1.0/24" {
		t.Error("the pass ended", got)
	}
}
