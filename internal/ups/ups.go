// Package ups reads a battery backup through NUT and says when the machine
// must shut down.
package ups

import (
	"context"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Status is what the UPS reports.
type Status struct {
	Flags   []string `json:"flags"`   // of ups.status: OL, OB, LB, ...
	Charge  int      `json:"charge"`  // percent, -1 unknown
	Runtime int      `json:"runtime"` // seconds left, -1 unknown
	Load    int      `json:"load"`    // percent, -1 unknown
	Model   string   `json:"model"`
}

func (s Status) OnBattery() bool { return slices.Contains(s.Flags, "OB") }

// Parse reads the output of upsc.
func Parse(text string) Status {
	s := Status{Flags: []string{}, Charge: -1, Runtime: -1, Load: -1}
	num := func(v string) int {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 {
			return -1
		}
		return int(f)
	}
	var maker, model string
	for _, l := range strings.Split(text, "\n") {
		k, v, _ := strings.Cut(l, ": ")
		v = strings.TrimSpace(v)
		switch k {
		case "ups.status":
			s.Flags = strings.Fields(v)
		case "battery.charge":
			s.Charge = num(v)
		case "battery.runtime":
			s.Runtime = num(v)
		case "ups.load":
			s.Load = num(v)
		case "device.mfr", "ups.mfr":
			maker = v
		case "device.model", "ups.model":
			model = v
		}
	}
	s.Model = strings.TrimSpace(maker + " " + model)
	return s
}

// Read asks the NUT server for the UPS "name@host". An error means nothing is
// known, which is never a reason to shut down.
var Read = func(ctx context.Context, target string) (Status, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "upsc", target).Output()
	if err != nil {
		return Status{}, err
	}
	return Parse(string(out)), nil
}

// Why says why the machine must shut down now, "" if it need not. The percent
// and the time on battery count only when they are not 0.
func Why(s Status, onBattery time.Duration, percent, minutes int) string {
	if slices.Contains(s.Flags, "FSD") {
		return "the UPS server ordered it"
	}
	if !s.OnBattery() {
		return ""
	}
	switch {
	case slices.Contains(s.Flags, "LB"):
		return "the battery is low"
	case percent > 0 && s.Charge >= 0 && s.Charge <= percent:
		return "the battery is down to " + strconv.Itoa(s.Charge) + " percent"
	case minutes > 0 && onBattery >= time.Duration(minutes)*time.Minute:
		return "on battery for " + strconv.Itoa(minutes) + " minutes"
	}
	return ""
}
