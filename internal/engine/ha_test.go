package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"aisense/internal/compile"
	"aisense/internal/config"
)

func TestMergeLeases(t *testing.T) {
	own := "100 aa 192.168.1.10 old *\n300 bb 192.168.1.11 mine *\nduid 00:01\n"
	peer := "200 cc 192.168.1.10 new *\n250 dd 192.168.1.11 theirs *\n400 ee 192.168.1.12 other 01:ee\nduid 99\nnonsense\n"
	want := "200 cc 192.168.1.10 new *\n300 bb 192.168.1.11 mine *\n400 ee 192.168.1.12 other 01:ee\nduid 00:01\n"
	if got := mergeLeases(own, peer); got != want {
		t.Errorf("got:\n%s", got)
	}
}

// Only the machine in charge dials in to the provider, and the other one starts
// to when it takes over.
func TestPPPoEFollows(t *testing.T) {
	old := HAStateFile
	defer func() { HAStateFile = old; compile.SetInCharge(false) }()
	d := t.TempDir()
	p := Paths{filepath.Join(d, "config.json"), d, filepath.Join(d, "dnsmasq"), filepath.Join(d, "netplan"), filepath.Join(d, "peer"), filepath.Join(d, "resolved.conf"), filepath.Join(d, "networkd"), filepath.Join(d, "wifi"), filepath.Join(d, "ssh"), "", "", "", "", "", "", ""}
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
		{ID: "opt1", Name: "SYNC", Device: "opt1", MAC: "00:0c:29:00:00:09", Type: "lan", Mode: "static", Address: "10.255.255.1/30"}})
	b, _ := json.Marshal(c)
	os.WriteFile(p.Config, b, 0o600)
	r := &rec{}
	e, err := New(p, r.run, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Start(); err != nil {
		t.Fatal(err)
	}
	HAStateFile = filepath.Join(t.TempDir(), "state")
	s := e.Snapshot()
	w := s.Draft.Iface("wan")
	w.Mode, w.PPPoE = "pppoe", config.PPPoE{User: "u@isp", Password: "secret"}
	s.Draft.HA = config.HA{Enabled: true, Role: "primary", Interface: "opt1", Peer: "10.255.255.2", Password: "a-long-password",
		Addresses: []config.SharedAddress{{Interface: "lan", Address: "192.168.1.254/24", Group: 2}}}
	if err := e.SetDraft(s.Draft, s.Rev); err != nil {
		t.Fatal(err)
	}
	if err := e.Apply(); err != nil {
		t.Fatal(err)
	}
	dials := func() bool { _, err := os.Stat(p.PPPoE); return err == nil }
	if dials() {
		t.Error("the machine standing by dials in")
	}
	e.changeOver(true)
	if !dials() || !slices.Contains(r.calls, "systemctl restart aisense-pppoe") {
		t.Errorf("not dialling after taking over: %v", r.calls)
	}
	r.calls = nil
	e.changeOver(false)
	if dials() || !slices.Contains(r.calls, "systemctl stop aisense-pppoe") {
		t.Errorf("still dialling after giving up: %v", r.calls)
	}
}
