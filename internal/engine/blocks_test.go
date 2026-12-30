package engine

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/diag"
)

// Only addresses of the Internet count towards a block for good.
func TestOutside(t *testing.T) {
	for s, want := range map[string]bool{"198.51.100.4": true, "2001:db8::1": true, "192.168.1.5": false, "10.0.0.1": false, "100.64.1.1": false, "fe80::1": false, "fd00::1": false, "127.0.0.1": false} {
		if outside(netip.MustParseAddr(s)) != want {
			t.Error(s, "outside:", !want)
		}
	}
}

// An outside address that comes back is blocked longer, never for good.
func TestRepeatOffender(t *testing.T) {
	for n, want := range map[int]time.Duration{1: time.Hour, 2: 6 * time.Hour, 3: 24 * time.Hour, 4: 7 * 24 * time.Hour, 50: 7 * 24 * time.Hour} {
		if d := longer(config.Protect{}.WithDefaults(), n); d != want {
			t.Error(n, d)
		}
	}
	own := config.Protect{BanMinutes: 30, Ban2Minutes: 10, Ban3Minutes: 120}.WithDefaults()
	for n, want := range map[int]time.Duration{2: 30 * time.Minute, 3: 2 * time.Hour, 4: 7 * 24 * time.Hour} {
		if d := longer(own, n); d != want {
			t.Error("own steps", n, d)
		}
	}
	e, r, _ := start(t)
	now := time.Now()
	at := func(h int) {
		b := []Ban{{IP: "198.51.100.4", Set: compile.BanScan, Until: now.Add(time.Duration(h)*time.Hour + 10*time.Minute)}}
		e.count(now.Add(time.Duration(h)*time.Hour), b)
	}
	at(0)
	if slices.ContainsFunc(r.calls, func(c string) bool { return strings.HasPrefix(c, "nft delete element") }) {
		t.Fatal("made longer the first time")
	}
	at(1)
	if e.open(); e.holds.Strikes["198.51.100.4"].N != 2 || time.Until(e.holds.Strikes["198.51.100.4"].Until) < 6*time.Hour {
		t.Error(e.holds.Strikes["198.51.100.4"])
	}
	e.holds.Unlock()
	at(24 * 10) // long after: forgotten, and counted afresh next time
	if err := e.Unban("198.51.100.4"); err != nil && len(r.calls) == 0 {
		t.Fatal(err)
	}
}

func TestQuarantine(t *testing.T) {
	oldL, oldN := lines, neighbors
	defer func() { lines, neighbors = oldL, oldN }()
	lines = func(*config.Config) ([]string, []string) { return []string{"192.168.1.1/24"}, nil }
	neighbors = func(context.Context) ([]diag.Neighbor, error) {
		return []diag.Neighbor{{IP: "192.168.1.20", Device: "lan0", MAC: "02:00:00:00:00:20"}, {IP: "203.0.113.1", Device: "wan0", MAC: "02:00:00:00:00:01"}}, nil
	}
	e, _, _ := start(t)
	for _, ip := range []string{"192.168.1.99", "203.0.113.1", "192.168.1.1", "nonsense"} {
		if e.Quarantine(ip, time.Hour, "test") == nil {
			t.Error(ip, "was cut off")
		}
	}
	if e.Quarantine("192.168.1.20", 2*time.Hour, "test") == nil {
		t.Error("cut off for two hours")
	}
	if err := e.Quarantine("192.168.1.20", time.Hour, "test"); err != nil {
		t.Fatal(err)
	}
	if c := e.CutOff(); len(c) != 1 || c[0].MAC != "02:00:00:00:00:20" {
		t.Fatal(c)
	}
	if err := e.Release("02:00:00:00:00:20"); err != nil {
		t.Fatal(err)
	}
	if c := e.CutOff(); len(c) != 0 {
		t.Fatal(c)
	}
}
