package sysinfo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"aisense/internal/config"
)

func TestDetails(t *testing.T) {
	sys := t.TempDir()
	card := func(name, carrier string) {
		for f, s := range map[string]string{"carrier": carrier, "address": "00:0c:29:00:00:01", "speed": "-1", "duplex": "unknown", "carrier_changes": "2", "statistics/rx_packets": "7", "statistics/tx_errors": "3"} {
			p := filepath.Join(sys, name, f)
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte(s+"\n"), 0o600)
		}
	}
	card("wan0", "1")
	card("lan0", "0")
	card("mgmt0", "1")
	var a []addrJSON
	if err := json.Unmarshal([]byte(`[{"ifname":"wan0","mtu":1500,"addr_info":[]},{"ifname":"lan0","mtu":1500,"addr_info":[{"local":"192.168.1.1","prefixlen":24,"valid_life_time":4294967295}]},
		{"ifname":"mgmt0","mtu":1500,"addr_info":[{"local":"192.168.102.128","prefixlen":24,"dynamic":true,"valid_life_time":1365},{"local":"fe80::1","prefixlen":64,"valid_life_time":4294967295}]},
		{"ifname":"pppoe0","mtu":1492,"addr_info":[{"local":"10.99.0.10","address":"10.98.0.1","prefixlen":32,"valid_life_time":4294967295}]}]`), &a); err != nil {
		t.Fatal(err)
	}
	c := &config.Config{Interfaces: []config.Interface{{ID: "wan", Device: "wan0", Mode: "pppoe"}, {ID: "lan", Device: "lan0", Mode: "static"}, {ID: "mgmt", Device: "mgmt0", Mode: "dhcp"}, {ID: "opt1", Device: "opt1", Mode: "static"}}}
	now := time.Now()
	d := details(c, sys, a, []routeJSON{{Dev: "pppoe0"}}, map[string]time.Time{"wan": now})
	if w := d[0]; !w.Up || w.MTU != 1492 || w.Gateway != "10.98.0.1" || w.Addresses[0] != "10.99.0.10/32" || w.Since != now || w.Speed != 0 || w.Duplex != "" || w.In.Packets != 7 || w.Out.Errors != 3 {
		t.Errorf("wan %+v", w)
	}
	if l := d[1]; l.Up || l.Problem != "No cable" {
		t.Errorf("lan %+v", l)
	}
	if m := d[2]; !m.Up || m.Lease != 1365 || len(m.Addresses) != 2 {
		t.Errorf("mgmt %+v", m)
	}
	if o := d[3]; o.Up || o.Problem != "network card not found" {
		t.Errorf("opt1 %+v", o)
	}
	if d = details(c, sys, a[:3], nil, map[string]time.Time{"wan": now}); d[0].Up || d[0].Problem != "PPPoE is not connected" || !d[0].Since.IsZero() {
		t.Errorf("disconnected %+v", d[0])
	}
}

func TestEcho(t *testing.T) {
	m, sum := echo(0xfff1, 0xff02), uint32(0)
	for i := 0; i < len(m); i += 2 {
		sum += uint32(m[i])<<8 | uint32(m[i+1])
	}
	for sum > 0xffff {
		sum = sum>>16 + sum&0xffff
	}
	if sum != 0xffff {
		t.Errorf("checksum %x", sum)
	}
}
