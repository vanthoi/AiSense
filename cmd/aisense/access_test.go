package main

import (
	"net/netip"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/nic"
)

func TestWaysIn(t *testing.T) {
	c := &config.Config{Interfaces: []config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.7.1/24", DHCP: config.DHCP{Enabled: true}},
	}}
	c.Web.Port = 8443
	cards := []nic.Card{{Name: "ens33", MAC: "02:00:00:00:00:01", Addr: netip.MustParsePrefix("10.0.0.5/24"), SSH: true}, {Name: "ens34", MAC: "02:00:00:00:00:02"}}
	if l := ways(c, cards); len(l) != 1 || l[0].card != "ens34" || l[0].addr.String() != "192.168.7.1" || l[0].changes {
		t.Fatalf("WAN closed: only the LAN: %+v", l)
	}
	c.Web.WANAdmin = true
	l := ways(c, cards)
	if len(l) != 2 || l[1].addr.String() != "10.0.0.5" || !l[1].changes || !l[1].ssh {
		t.Fatalf("%+v", l)
	}
	if s := issue(c); !strings.Contains(s, `https://\4{lan0}:8443`) || !strings.Contains(s, `\4{wan0}`) {
		t.Error(s)
	}
}
