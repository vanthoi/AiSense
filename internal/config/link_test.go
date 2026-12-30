package config

import "testing"

func TestLinkSettings(t *testing.T) {
	base := Interface{MAC: "00:0c:29:00:00:01", Mode: "dhcp", Type: "wan"}
	try := func(ok bool, f func(*Interface)) {
		t.Helper()
		n := base
		f(&n)
		if err := n.validateLink(); (err == nil) != ok {
			t.Errorf("%+v: %v", n, err)
		}
	}
	for mac, ok := range map[string]bool{"": true, "A4:12:42:00:00:09": true, "02:00:00:00:00:01": true, "01:00:5e:00:00:01": false,
		"ff:ff:ff:ff:ff:ff": false, "00:00:00:00:00:00": false, "a4-12-42-00-00-09": false, "a4:12": false, "x\n": false} {
		try(ok, func(n *Interface) { n.CloneMAC = mac })
	}
	try(false, func(n *Interface) { n.CloneMAC, n.Mode = "a4:12:42:00:00:09", "external" })
	for mss, ok := range map[int]bool{0: true, 536: true, 1460: true, 535: false, 1461: false, -1: false} {
		try(ok, func(n *Interface) { n.MSS = mss })
	}
	try(false, func(n *Interface) { n.MSS, n.Mode = 1453, "pppoe" })
	try(true, func(n *Interface) { n.MSS, n.Mode = 1400, "pppoe" })
}
