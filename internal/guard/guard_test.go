package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"aisense/internal/config"
	"aisense/internal/engine"
)

func TestAlarms(t *testing.T) {
	d := t.TempDir()
	c := config.Default([]config.Interface{{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	b, _ := json.Marshal(c)
	p := engine.Paths{Config: filepath.Join(d, "c.json"), State: d, Dnsmasq: filepath.Join(d, "d"), Netplan: filepath.Join(d, "n"), PPPoE: filepath.Join(d, "p")}
	os.WriteFile(p.Config, b, 0o600)
	e, err := engine.New(p, func(string, string, ...string) error { return nil }, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	count, open := map[string]uint64{"g_c_blocked": 5000, "g_c_flood": 900}, 100.0
	m := New(e)
	m.Counters = func() (map[string]uint64, error) {
		n := map[string]uint64{}
		for k, v := range count {
			n[k] = v
		}
		return n, nil
	}
	m.Connections = func() float64 { return open }
	now := time.Now().Add(-20 * time.Minute)
	run := func(minutes int, perStep uint64) {
		for range minutes * 6 {
			count["g_c_blocked"] += perStep
			now = now.Add(step)
			m.Check(now)
		}
	}
	m.Check(now) // what was counted before the start is not news
	run(10, 3)
	if v := m.View(); len(v.Alarms) != 0 || v.State != "calm" || v.Hour["g_c_blocked"] != 180 {
		t.Fatalf("quiet network: %+v", v)
	}
	count["g_c_scan"], count["g_c_banned"] = 1, 40
	run(1, 3)
	if v := m.View(); v.State != "probed" || len(v.Alarms) != 0 {
		t.Errorf("a scan is no reason for an alarm: %+v", v)
	}
	run(2, 1000)
	open = 9000
	run(2, 1000)
	count["g_c_flood"] = 60 // the rules were loaded again: counted from zero
	run(1, 3)
	v := m.View()
	if len(v.Alarms) != 3 || v.State != "attack" {
		t.Errorf("want blocked packets, connections and flood, each once: %+v", v.Alarms)
	}
	if n := len(e.Snapshot().Audit.Incidents); n != 3 {
		t.Errorf("%d events on the overview", n)
	}
	run(4, 3)
	if len(m.minutes) > 60 || len(m.View().Alarms) != 3 {
		t.Error("repeated too soon")
	}
	// Counted between the last look and a change of the rules.
	scans := m.View().Hour["g_c_scan"]
	count["g_c_scan"] += 5
	m.BeforeLoad()
	count = map[string]uint64{"g_c_scan": 7}
	m.Check(now.Add(step))
	if n := m.View().Hour["g_c_scan"]; n != scans+12 {
		t.Errorf("%d scans, want %d", n, scans+12)
	}
}
