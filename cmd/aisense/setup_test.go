package main

import (
	"net/netip"
	"strings"
	"testing"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/nic"
)

func cards() []nic.Card {
	return []nic.Card{
		{Name: "ens33", MAC: "00:0c:29:00:00:01", Addr: netip.MustParsePrefix("192.168.102.128/24"), Dynamic: true, Gateway: netip.MustParseAddr("192.168.102.2")},
		{Name: "ens37", MAC: "00:0c:29:00:00:02"},
		{Name: "ens38", MAC: "00:0c:29:00:00:03"},
	}
}

func TestBuild(t *testing.T) {
	c, err := build(cards(), roles{0, 1, -1}, "", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	w, l := c.Iface("wan"), c.Iface("lan")
	if w.Mode != "dhcp" || w.MAC != "00:0c:29:00:00:01" || l.Device != "lan0" || l.Address != "192.168.1.1/24" || !l.DHCP.Enabled || len(c.Interfaces) != 2 {
		t.Fatalf("only WAN and LAN are set up: %+v", c.Interfaces)
	}
	// Running setup again swaps cards but keeps everything else, also a port
	// that was added on the pages.
	c.Admin.PasswordHash = "h"
	c.Interfaces = append(c.Interfaces, config.Interface{ID: "opt1", Name: "OPT1", Device: "opt1", MAC: "00:0c:29:00:00:03", Type: "lan", Mode: "static", Address: "192.168.50.1/24"})
	c.Rules = append(c.Rules, config.Rule{ID: "keep", Enabled: true, Interface: "lan", Action: "block", Proto: "any", Src: "any", Dst: "9.9.9.9"})
	n, err := build(cards(), roles{0, 1, -1}, "", true, c)
	if err != nil {
		t.Fatal(err)
	}
	if o := n.Iface("opt1"); o == nil || o.Address != "192.168.50.1/24" || len(n.Rules) != 2 || n.Admin.PasswordHash != "h" {
		t.Fatalf("%+v", n)
	}
	if n, err = build(cards(), roles{0, 2, -1}, "", true, c); err != nil || n.Iface("lan").MAC != "00:0c:29:00:00:03" || n.Iface("opt1") != nil {
		t.Fatal("LAN takes the card of OPT1:", err, n)
	}
	if _, err := build(cards(), roles{0, 1, -1}, "192.168.102.1/24", true, nil); err == nil {
		t.Error("LAN overlapping WAN accepted")
	}
}

func TestStaticWANIsKept(t *testing.T) {
	cs := cards()
	cs[0].Dynamic = false
	c, err := build(cs, roles{0, 1, -1}, "", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if w := c.Iface("wan"); w.Mode != "static" || w.Gateway != "192.168.102.2" {
		t.Fatalf("%+v", w)
	}
}

func TestDHCPRange(t *testing.T) {
	for in, want := range map[string]string{"192.168.1.1/24": "192.168.1.100-192.168.1.200", "192.168.1.150/24": "192.168.1.2-192.168.1.127",
		"10.0.0.1/29": "10.0.0.4-10.0.0.6", "10.0.0.6/29": "10.0.0.2-10.0.0.3", "10.0.0.1/8": "10.0.0.100-10.0.0.200"} {
		d := dhcpRange(netip.MustParsePrefix(in))
		if got := d.Start + "-" + d.End; got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

// Seen on a VMware guest: both cards got DHCP leases and equal default routes.
func TestTwoDefaultRoutes(t *testing.T) {
	cs := []nic.Card{
		{Name: "ens33", MAC: "00:0c:29:00:00:01", Addr: netip.MustParsePrefix("192.168.102.128/24"), Dynamic: true, Gateway: netip.MustParseAddr("192.168.102.2"), Metric: 100, SSH: true},
		{Name: "ens34", MAC: "00:0c:29:00:00:02", Addr: netip.MustParsePrefix("172.19.124.96/20"), Dynamic: true, Gateway: netip.MustParseAddr("172.19.112.1"), Metric: 100},
	}
	wan, lan, _ := nic.Auto(cs)
	if wan != 1 || lan != 0 {
		t.Fatalf("wan=%d lan=%d: the SSH card should stay on LAN", wan, lan)
	}
	c, err := build(cs, roles{wan, lan, -1}, "", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if l := c.Iface("lan"); l.Address != "192.168.102.128/24" || l.DHCP.Enabled {
		t.Fatalf("%+v", l)
	}
	cs[0].Metric = 50
	if wan, _, _ = nic.Auto(cs); wan != 0 {
		t.Error("lowest metric should win")
	}
}

// Third card added so that SSH stays up whatever happens to WAN and LAN.
func TestManagementCard(t *testing.T) {
	cs := []nic.Card{
		{Name: "ens33", MAC: "00:0c:29:00:00:01", Addr: netip.MustParsePrefix("172.19.124.96/20"), Dynamic: true, Gateway: netip.MustParseAddr("172.19.112.1"), Metric: 100},
		{Name: "ens34", MAC: "00:0c:29:00:00:02", Addr: netip.MustParsePrefix("192.168.102.128/24"), Dynamic: true, Gateway: netip.MustParseAddr("192.168.102.2"), Metric: 100, SSH: true},
		{Name: "ens35", MAC: "00:0c:29:00:00:03"},
	}
	r, err := choose(cs, true, true, "", "", "")
	if err != nil || r != (roles{0, 2, 1}) {
		t.Fatalf("%+v %v", r, err)
	}
	c, err := build(cs, r, "", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if m := c.Iface("mgmt"); m == nil || m.Device != "mgmt0" || m.Mode != "dhcp" || !c.Iface("lan").DHCP.Enabled {
		t.Fatalf("%+v", c.Interfaces)
	}
	rs, err := compile.Nftables(c, nil)
	if err != nil || !strings.Contains(rs, `iifname "mgmt0" tcp dport { 22, 8443 } counter accept`) || !strings.Contains(rs, `iifname "mgmt0" udp sport 67 udp dport 68 accept`) {
		t.Error("management card is not reachable", err)
	}
	if !strings.Contains(compile.Netplan(c), "use-routes: false") {
		t.Error("management card may take the default route")
	}
	// The only card with a default route has to stay WAN, SSH or not.
	cs[0].Gateway = netip.Addr{}
	if r, _ := choose(cs, true, true, "", "", ""); r.wan != 1 || r.mgmt != -1 {
		t.Errorf("%+v", r)
	}
	if _, err := build(cs, roles{0, 2, 1}, "192.168.102.5/24", true, nil); err == nil {
		t.Error("LAN overlapping the management network accepted")
	}
}

// Removed with its settings kept and installed again: VLANs and further
// interfaces stay, as long as their cards are here.
func TestSettingsKeptAsTheyWere(t *testing.T) {
	c, err := build(cards(), roles{0, 1, -1}, "", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !allPresent(c, cards()) || rolesOf(c, cards()) != (roles{0, 1, -1}) {
		t.Fatal("the cards of the settings were not found", rolesOf(c, cards()))
	}
	c.Interfaces = append(c.Interfaces, config.Interface{ID: "opt1", Port: "v1"})
	if !allPresent(c, cards()) {
		t.Error("an interface on a VLAN has no card of its own")
	}
	if allPresent(c, cards()[:1]) {
		t.Error("a missing card was not noticed")
	}
}
