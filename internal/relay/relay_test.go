package relay

import (
	"bytes"
	"net/netip"
	"testing"

	"aisense/internal/config"
)

func discover(options ...byte) []byte {
	b := make([]byte, bootpLen)
	b[0], b[1], b[2] = 1, 1, 6
	copy(b[236:], cookie)
	return append(append(b, 53, 1, 1), append(options, 255)...)
}

var own = netip.MustParseAddr("192.168.7.1")

func TestIPv4(t *testing.T) {
	b := request4(discover(), own, "", "")
	if !bytes.Equal(b[24:28], []byte{192, 168, 7, 1}) || b[3] != 1 || bytes.Contains(b, []byte{82}) {
		t.Fatalf("% x", b)
	}
	// Forged agent information is replaced by ours.
	b = request4(discover(82, 4, 1, 2, 'x', 'x'), own, "lan0", "fw")
	if !bytes.Contains(b, []byte("\x35\x01\x01\x52\x0a\x01\x04lan0\x02\x02fw\xff")) || bytes.Contains(b, []byte("xx")) {
		t.Fatalf("% x", b[bootpLen:])
	}
	// A server echoes it; the client must not see it.
	b[0] = 2
	if r := reply4(b, own, true); r == nil || !bytes.HasPrefix(r[bootpLen:], []byte{53, 1, 1, 255}) {
		t.Fatalf("% x", r)
	}
	if reply4(b, netip.MustParseAddr("192.168.8.1"), true) != nil {
		t.Error("an answer for another relay is passed on")
	}
	// Behind another relay nothing but the hop count changes; loops end.
	b = discover()
	b[27] = 9
	if r := request4(b, own, "lan0", "fw"); r[27] != 9 || r[3] != 1 || len(r) != len(b) {
		t.Errorf("% x", r)
	}
	copy(b[24:], []byte{192, 168, 7, 1})
	if request4(b, own, "", "") != nil {
		t.Error("loop")
	}
	b = discover()
	b[3] = 16
	if request4(b, own, "", "") != nil || request4(b[:100], own, "", "") != nil || request4(discover(12, 200), own, "a", "") != nil {
		t.Error("bad packet passed on")
	}
}

func TestIPv6(t *testing.T) {
	own, peer := netip.MustParseAddr("2001:db8::1"), netip.MustParseAddr("fe80::5")
	msg := []byte{1, 7, 8, 9, 0, 8, 0, 2, 0, 0}
	b := request6(msg, own, peer, []byte{2, 0, 0, 0, 0, 5}, "lan0")
	if !bytes.Contains(b, []byte("\x00\x12\x00\x04lan0")) || !bytes.Contains(b, []byte{0, 79, 0, 8, 0, 1, 2, 0, 0, 0, 0, 5}) {
		t.Fatalf("% x", b)
	}
	b[0] = relayRepl
	m, p, port, ok := reply6(b, own)
	if !ok || p != peer || port != 546 || !bytes.Equal(m, msg) {
		t.Fatalf("% x %v %d %v", m, p, port, ok)
	}
	b[0] = relayForw
	c := request6(b, own, peer, nil, "")
	if c[1] != 1 {
		t.Error("hop count")
	}
	c[0], c[38] = relayRepl, relayRepl
	if _, _, port, ok = reply6(c, own); !ok || port != 547 {
		t.Error("nested relay", port, ok)
	}
	b[1] = maxHops6
	for _, x := range [][]byte{b, {7, 0, 0, 0}, {13, 0, 0, 0}, {1}} {
		if request6(x, own, peer, nil, "") != nil {
			t.Errorf("passed on: % x", x)
		}
	}
}

func TestWanted(t *testing.T) {
	c := &config.Config{Hostname: "fw", Relay: config.Relay{Enabled: true, Interfaces: []string{"lan"}, Servers: []string{"10.0.0.5"}},
		Relay6:     config.Relay{Enabled: true, Interfaces: []string{"lan"}, Servers: []string{"2001:db8:9::5"}, AgentID: true},
		Interfaces: []config.Interface{{ID: "lan", Name: "LAN", Device: "lan0", Address: "192.168.7.1/24", IPv6: config.IPv6{Mode: "track"}}}}
	addrs := []netip.Addr{own, netip.MustParseAddr("fe80::1")}
	get := func() map[string]link { return wanted(c, func(string) (int, []netip.Addr) { return 3, addrs }) }
	if m := get(); len(m) != 1 || m["DHCP relaylan"].own != own || m["DHCP relaylan"].circuit != "" {
		t.Errorf("without a prefix: %+v", m)
	}
	addrs = append(addrs, netip.MustParseAddr("2001:db8:1::1"))
	if l := get()["DHCPv6 relaylan"]; l.own != addrs[2] || l.circuit != "lan0" || l.agent != "fw" {
		t.Errorf("%+v", l)
	}
	c.Interfaces[0].Disabled = true
	if len(get()) != 0 {
		t.Error("runs on a LAN that is off")
	}
}

// Packets come from the network, so none may crash the relay.
func FuzzPackets(f *testing.F) {
	f.Add(discover(82, 1, 0))
	f.Add(request6([]byte{1, 2, 3, 4}, netip.MustParseAddr("::1"), netip.MustParseAddr("::2"), nil, "a"))
	f.Fuzz(func(t *testing.T, b []byte) {
		six := netip.MustParseAddr("2001:db8::1")
		request4(b, own, "lan0", "fw")
		reply4(b, own, true)
		request6(b, six, six, nil, "lan0")
		reply6(b, six)
		neighbour(b, make([]byte, 16), 1)
	})
}
