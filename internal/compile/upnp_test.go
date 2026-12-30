package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestUPnP(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	rs, err := Nftables(c, nil)
	if err != nil || !strings.Contains(rs, "delete table "+UPnPTable) || strings.Contains(rs, "upnp\"") || UPnPConf(c) != "" {
		t.Fatal("off", err, rs)
	}
	c.UPnP = config.UPnP{PCP: true, Interfaces: []string{"lan"}, Rules: []string{"allow 1024-65535  192.168.1.0/24 1024-65535"}, DefaultDeny: true}
	rs, err = Nftables(c, nil)
	if err != nil || strings.Contains(rs, "delete table "+UPnPTable) || !strings.Contains(rs, `ct status dnat counter accept comment "upnp"`) || !strings.Contains(rs, "udp dport 5351") || strings.Contains(rs, "udp dport 1900") {
		t.Fatal("on", err, rs)
	}
	conf := UPnPConf(c)
	for _, want := range []string{"ext_ifname=wan0\n", "listening_ip=lan0\n", "enable_upnp=no\n", "secure_mode=yes\n", "allow 1024-65535 192.168.1.0/24 1024-65535\ndeny 0-65535"} {
		if !strings.Contains(conf, want) {
			t.Error(want, conf)
		}
	}
	for _, bad := range []config.UPnP{{IGD: true}, {IGD: true, Interfaces: []string{"wan"}}, {IGD: true, Interfaces: []string{"lan"}, Rules: []string{"allow 1-2 x 1-2"}}} {
		c.UPnP = bad
		if c.Validate() == nil {
			t.Error("accepted", bad)
		}
	}
}
