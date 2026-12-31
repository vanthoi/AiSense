package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestAdminOnly(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	rules := func() string {
		rs, err := Nftables(c, nil)
		if err != nil {
			t.Fatal(err)
		}
		return rs
	}
	if strings.Contains(rules(), "admin only") {
		t.Fatal("an empty list must change nothing")
	}
	c.Web.Allow = []string{"192.168.1.10", "192.168.5.0/24"}
	rs := rules()
	in := rs[strings.Index(rs, "chain input {"):]
	drop, open := strings.Index(in, `ip saddr != { 192.168.1.10, 192.168.5.0/24 } tcp dport { 22, 8443 } counter drop comment "admin only"`), strings.Index(in, "ct state established,related accept")
	if drop < 0 || drop > open || !strings.Contains(in, `meta nfproto ipv6 tcp dport { 22, 8443 } counter drop comment "admin only"`) {
		t.Errorf("missing, or after what lets in:\n%s", in[:900])
	}
}
