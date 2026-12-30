package ups

import (
	"testing"
	"time"
)

func TestParseAndWhy(t *testing.T) {
	s := Parse("battery.charge: 37\nbattery.runtime: 900\ndevice.mfr: ACME\ndevice.model: X 650\nups.load: 21\nups.status: OB DISCHRG\n")
	if !s.OnBattery() || s.Charge != 37 || s.Runtime != 900 || s.Load != 21 || s.Model != "ACME X 650" {
		t.Fatalf("%+v", s)
	}
	for _, c := range []struct {
		status           string
		after            time.Duration
		percent, minutes int
		down             bool
	}{
		{"ups.status: OL\nbattery.charge: 5", time.Hour, 50, 1, false}, // on mains nothing counts
		{"ups.status: OL LB", time.Hour, 50, 1, false},
		{"ups.status: OB", time.Second, 0, 0, false},
		{"ups.status: OB LB", 0, 0, 0, true},
		{"ups.status: OB\nbattery.charge: 30", 0, 30, 0, true},
		{"ups.status: OB\nbattery.charge: 31", 0, 30, 0, false},
		{"ups.status: OB", 0, 30, 0, false}, // charge not reported
		{"ups.status: OB", 5 * time.Minute, 0, 5, true},
		{"ups.status: OL FSD", 0, 0, 0, true},
		{"", time.Hour, 50, 5, false},
	} {
		if got := Why(Parse(c.status), c.after, c.percent, c.minutes) != ""; got != c.down {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
