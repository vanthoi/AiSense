package compile

import (
	"net/netip"
	"strings"
	"testing"

	"aisense/internal/config"
)

// A plugin's tunnel goes as far as its settings say, and can never stand for a
// network card.
func TestOverlay(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	rules := func(o ...Overlay) string {
		s, err := Nftables(c, nil, o...)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	plain := rules()
	all := rules(Overlay{Device: "tailscale0", Admin: true, LAN: true, Internet: true})
	for _, want := range []string{`iifname "tailscale0" tcp dport`, `iifname "tailscale0" oifname { "lan0" } counter accept`, `iifname "tailscale0" oifname { "wan0" } counter accept`} {
		if !strings.Contains(all, want) {
			t.Error("missing", want)
		}
	}
	if none := rules(Overlay{Device: "tailscale0"}); strings.Contains(none, `"tailscale0" tcp`) || strings.Contains(none, `"tailscale0" oifname`) {
		t.Error("let through without being asked")
	}
	if s := rules(Overlay{Device: "tailscale0", LAN: true, Cards: []string{"lan9"}}); strings.Contains(s, `"tailscale0" oifname`) {
		t.Error("a card that is not shared was opened")
	}
	for _, name := range []string{"wan0", "lan0", "lo", "eth0", "tailscale0\" accept"} {
		if rules(Overlay{Device: name, Admin: true, LAN: true, Internet: true}) != plain {
			t.Error(name, "was opened")
		}
	}
}

func TestRoutingIsLetIn(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	rules := func(o Overlay) string {
		s, err := Nftables(c, nil, o)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	// Cards switched on but none named: the lan* cards, never the WAN.
	s := rules(Overlay{OSPF: []string{}, BGP: []netip.Addr{netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("2001:db8::1")}})
	for _, want := range []string{`iifname { "lan0" } meta l4proto 89 counter accept`, `ip saddr 192.0.2.1 tcp dport 179`, `ip6 saddr 2001:db8::1 tcp dport 179`} {
		if !strings.Contains(s, want) {
			t.Error("missing", want)
		}
	}
	// A card that is not of the configuration cannot be named into the rules.
	if s := rules(Overlay{OSPF: []string{`x" accept; "`}}); strings.Contains(s, "l4proto 89") || strings.Contains(s, `x"`) {
		t.Error("an unknown card reached the rules")
	}
	if s := rules(Overlay{}); strings.Contains(s, "l4proto 89") || strings.Contains(s, "dport 179") {
		t.Error("let through without being asked")
	}
}
