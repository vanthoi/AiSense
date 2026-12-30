package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestCappedRule(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:11:22:33:44:55", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:11:22:33:44:66", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.PortForwards = []config.PortForward{{ID: "abcd1234", Enabled: true, Interface: "wan", Proto: "tcp", Src: "any", Port: "8080", Target: "192.168.1.9",
		Limits: config.Limits{MaxConn: 50, PerSource: 5, PerMinute: 20}}}
	s, err := Nftables(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`ct state new ct count over 50 counter drop`, `add @c_abcd1234_4 { ip saddr ct count over 5 } counter drop`,
		`add @n_abcd1234_4 { ip saddr limit rate over 20/minute burst 20 packets } counter drop`, "set c_abcd1234_4 {"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q", want)
		}
	}
	if a, b := strings.Index(s, "ct count over 50"), strings.Index(s, "ip daddr 192.168.1.9 tcp dport 8080 accept"); a < 0 || b < a {
		t.Errorf("the limit must stand before the accept: %d %d", a, b)
	}
}
