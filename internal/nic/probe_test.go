package nic

import (
	"net"
	"net/netip"
	"testing"
)

func TestARP(t *testing.T) {
	own, _ := net.ParseMAC("02:00:00:00:00:01")
	ip := netip.MustParseAddr("192.168.5.1")
	ask := arpProbe(own, ip)
	if len(ask) != 28 || arpSender(ask, ip) != nil {
		t.Fatalf("a probe has 28 bytes and no sender address: %x", ask)
	}
	reply := append([]byte{0, 1, 8, 0, 6, 4, 0, 2, 2, 0, 0, 0, 0, 9, 192, 168, 5, 1}, make([]byte, 10)...)
	if m := arpSender(reply, ip); m.String() != "02:00:00:00:00:09" {
		t.Errorf("sender %v", m)
	}
	if arpSender(reply, netip.MustParseAddr("192.168.5.2")) != nil || arpSender(reply[:20], ip) != nil {
		t.Error("another address or a short message taken")
	}
}
