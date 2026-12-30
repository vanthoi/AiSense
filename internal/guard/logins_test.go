package guard

import (
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
	"aisense/internal/engine"
)

func TestPasswordGuessing(t *testing.T) {
	d := t.TempDir()
	c := config.Default([]config.Interface{{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.Protect.Trusted = []string{"192.168.1.9"}
	b, _ := json.Marshal(c)
	p := engine.Paths{Config: filepath.Join(d, "c.json"), State: d, Dnsmasq: filepath.Join(d, "d"), Netplan: filepath.Join(d, "n"), PPPoE: filepath.Join(d, "p")}
	os.WriteFile(p.Config, b, 0o600)
	var bans []string
	e, err := engine.New(p, func(in, _ string, _ ...string) error {
		if strings.HasPrefix(in, "add element") {
			bans = append(bans, strings.TrimSpace(in))
		}
		return nil
	}, func(string) []netip.Prefix { return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	l, now := &Logins{Eng: e}, time.Now()
	ssh := func(n int, line string) {
		for range n {
			l.line(line, now)
		}
	}
	const from50 = "Failed password for root from 192.168.1.50 port 4242 ssh2"
	ssh(4, from50)
	ssh(1, "Accepted password for ubuntu from 192.168.1.50 port 4242 ssh2")
	ssh(4, from50)
	ssh(9, "Accepted publickey for ubuntu from 192.168.1.50 port 1 ssh2: ED25519 SHA256:x")
	ssh(9, "Connection closed by authenticating user ubuntu 192.168.1.50 port 1 [preauth]")
	if len(bans) != 0 {
		t.Fatalf("blocked too early: %q", bans)
	}
	l.Fail("::ffff:192.168.1.50", "admin page", now) // the fifth, on the other door
	if len(bans) != 1 || !strings.Contains(bans[0], "g_ban_admin { 192.168.1.50 timeout 90") {
		t.Fatalf("%q", bans)
	}
	ssh(5, from50)
	if len(bans) != 2 || !strings.Contains(bans[1], "timeout 180") {
		t.Errorf("the second time costs twice as much: %q", bans)
	}
	// A user name made up to get someone else blocked.
	ssh(5, "Failed password for invalid user x from 192.168.1.77 port 1 ssh2 from 8.8.4.4 port 99 ssh2")
	if len(bans) != 3 || !strings.Contains(bans[2], "g_ban_login { 8.8.4.4 ") {
		t.Errorf("%q", bans)
	}
	ssh(9, "Failed password for root from 192.168.1.9 port 1 ssh2")
	ssh(9, "Failed password for root from 127.0.0.1 port 1 ssh2")
	if len(bans) != 3 {
		t.Errorf("trusted and own addresses are never blocked: %q", bans)
	}
	if n := len(e.Snapshot().Audit.Incidents); n != 2 {
		t.Errorf("%d notes for the admin, want one per block inside", n)
	}
}
