package pppoe

import (
	"bytes"
	"crypto/rand"
	"net"
	"net/netip"
	"time"
)

// IPv6CP (RFC 5072) only agrees on the link-local addresses of both ends.
// Everything else, the prefix for the LANs included, then comes through the
// connection by DHCPv6 and router advertisements, which systemd-networkd does.
//
// Nothing that goes wrong here may end the connection: IPv4 has to go on.
const protoIPv6CP = 0x8057

type ipv6cp struct {
	cfg Config
	*negotiator
	id    []byte // ours, the last half of the link-local address
	up    func(local netip.Addr) error
	off   bool
	ready bool
}

// interfaceID makes the usual identifier from the card's MAC address, so that
// the address on WAN stays the same after connecting again.
func interfaceID(mac net.HardwareAddr) []byte {
	if len(mac) != 6 {
		b := make([]byte, 8)
		rand.Read(b)
		return b
	}
	return []byte{mac[0] ^ 2, mac[1], mac[2], 0xff, 0xfe, mac[3], mac[4], mac[5]}
}

func newIPv6CP(cfg Config, id []byte, send func(control), up func(netip.Addr) error) *ipv6cp {
	v := &ipv6cp{cfg: cfg, id: id, up: up}
	v.negotiator = &negotiator{name: "IPv6CP", proto: protoIPv6CP, send: send, ours: []opt{{1, id}}, check: v.checkID, nak: v.nakID}
	return v
}

func (v *ipv6cp) checkID(os []opt) (nak, rej []opt) {
	for _, o := range os {
		switch {
		case o.typ != 1 || len(o.data) != 8:
			rej = append(rej, o)
		case bytes.Equal(o.data, make([]byte, 8)) || bytes.Equal(o.data, v.id):
			other := bytes.Clone(v.id)
			other[7] ^= 1
			nak = append(nak, opt{1, other})
		}
	}
	return
}

func (v *ipv6cp) nakID(ours, sugg []opt) []opt {
	for _, o := range sugg {
		if o.typ == 1 && len(o.data) == 8 && !bytes.Equal(o.data, make([]byte, 8)) {
			v.id = o.data
			return []opt{{1, o.data}}
		}
	}
	return ours
}

func (v *ipv6cp) stop(why string) {
	if !v.off {
		v.off = true
		v.cfg.logf("PPPoE: no IPv6 on this connection: %s. IPv4 is not affected.", why)
	}
}

func (v *ipv6cp) advance(now time.Time) {
	if v.off {
		return
	}
	if !v.started {
		v.request(now)
	}
	if v.open() && !v.ready {
		v.ready = true
		a := [16]byte{0xfe, 0x80}
		copy(a[8:], v.id)
		if err := v.up(netip.AddrFrom16(a)); err != nil {
			v.stop(err.Error())
		}
	}
}
