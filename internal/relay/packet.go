// Package relay passes DHCP and DHCPv6 requests of a LAN on to servers in
// other networks (RFC 1542, 3046, 8415). dnsmasq can relay too, but only from
// an address that never changes, and without saying which LAN a request is from.
package relay

import (
	"bytes"
	"encoding/binary"
	"net/netip"
	"slices"
)

var be = binary.BigEndian

const (
	optPad, optAgent, optEnd = 0, 82, 255
	bootpLen                 = 240 // up to and including the magic cookie
	maxHops                  = 16
	maxHops6                 = 8

	relayForw, relayRepl                       = 12, 13
	opt6RelayMsg, opt6Interface, opt6ClientMAC = 9, 18, 79
)

var cookie = []byte{0x63, 0x82, 0x53, 0x63}

// options4 splits the options of a DHCP packet into the relay's and the rest,
// which stays byte for byte as it was, without the end mark.
func options4(b []byte) (rest []byte, agent, ok bool) {
	for i := 0; i < len(b); {
		switch b[i] {
		case optPad:
			i++
			continue
		case optEnd:
			return rest, agent, true
		}
		if i+2 > len(b) || i+2+int(b[i+1]) > len(b) {
			return nil, false, false
		}
		n := i + 2 + int(b[i+1])
		if b[i] == optAgent {
			agent = true
		} else {
			rest = append(rest, b[i:n]...)
		}
		i = n
	}
	return rest, agent, true // no end mark; servers accept that too
}

func finish(head, options []byte) []byte {
	b := append(slices.Concat(head, options), optEnd)
	if n := 300 - len(b); n > 0 { // BOOTP's minimum, some clients insist on it
		b = append(b, make([]byte, n)...)
	}
	return b
}

func isBOOTP(b []byte, op byte) bool {
	return len(b) >= bootpLen && b[0] == op && b[2] <= 16 && bytes.Equal(b[236:240], cookie)
}

// request4 prepares a client's packet for the server; nil drops it. circuit is
// the name of the LAN's card and agent that of this firewall; "" leaves them out.
func request4(b []byte, own netip.Addr, circuit, agent string) []byte {
	if !isBOOTP(b, 1) || b[3] >= maxHops {
		return nil
	}
	b = bytes.Clone(b)
	b[3]++
	a := own.As4()
	if g := b[24:28]; bytes.Equal(g, a[:]) {
		return nil // ours already: a loop, or forged
	} else if !bytes.Equal(g, make([]byte, 4)) {
		return b // another relay has filled everything in
	}
	copy(b[24:28], a[:])
	if circuit == "" {
		return b
	}
	rest, _, ok := options4(b[bootpLen:])
	if !ok {
		return nil
	}
	circuit, agent = circuit[:min(len(circuit), 60)], agent[:min(len(agent), 60)]
	o := append([]byte{1, byte(len(circuit))}, circuit...)
	if agent != "" {
		o = append(append(o, 2, byte(len(agent))), agent...)
	}
	// A client that sends one itself must not be able to pose as another LAN.
	out := finish(b[:bootpLen], append(append(rest, optAgent, byte(len(o))), o...))
	if len(out) > 1472 { // would not fit into one packet
		return finish(b[:bootpLen], rest)
	}
	return out
}

// reply4 prepares a server's answer for the client; nil drops it.
func reply4(b []byte, own netip.Addr, strip bool) []byte {
	a := own.As4()
	if !isBOOTP(b, 2) || !bytes.Equal(b[24:28], a[:]) {
		return nil
	}
	if strip {
		if rest, agent, ok := options4(b[bootpLen:]); ok && agent {
			return finish(b[:bootpLen], rest)
		}
	}
	return b
}

func option6(b []byte, typ uint16, data []byte) []byte {
	b = be.AppendUint16(be.AppendUint16(b, typ), uint16(len(data)))
	return append(b, data...)
}

// request6 wraps a client's message for the server; nil drops it.
func request6(b []byte, own, peer netip.Addr, mac []byte, circuit string) []byte {
	if len(b) < 4 || len(b) > 1400 {
		return nil
	}
	hops := byte(0)
	switch b[0] {
	case 1, 3, 4, 5, 6, 8, 9, 11, 14: // what clients send
	case relayForw:
		if len(b) < 34 || b[1] >= maxHops6 {
			return nil
		}
		hops, mac = b[1]+1, nil
	default:
		return nil
	}
	l, p := own.As16(), peer.As16()
	out := slices.Concat([]byte{relayForw, hops}, l[:], p[:])
	if len(mac) == 6 { // RFC 6939, so that the server can know machines by their MAC
		out = option6(out, opt6ClientMAC, append([]byte{0, 1}, mac...))
	}
	if circuit != "" {
		out = option6(out, opt6Interface, []byte(circuit))
	}
	return option6(out, opt6RelayMsg, b)
}

// reply6 unwraps a server's answer; ok is false when it is not for us.
func reply6(b []byte, own netip.Addr) (msg []byte, peer netip.Addr, port int, ok bool) {
	if l := own.As16(); len(b) < 34 || b[0] != relayRepl || !bytes.Equal(b[2:18], l[:]) {
		return
	}
	peer, _ = netip.AddrFromSlice(b[18:34])
	for o := b[34:]; len(o) >= 4; {
		n := int(be.Uint16(o[2:]))
		if n > len(o)-4 {
			return
		}
		if be.Uint16(o) == opt6RelayMsg && n > 0 {
			msg = o[4 : 4+n]
		}
		o = o[4+n:]
	}
	port = 546
	if len(msg) > 0 && msg[0] == relayRepl {
		port = 547
	}
	return msg, peer, port, msg != nil && !peer.IsMulticast() && !peer.IsUnspecified()
}

// neighbour returns the MAC address in a neighbour message (struct ndmsg and
// attributes, in the machine's byte order) if it is about addr on that card.
func neighbour(b, addr []byte, index int) (mac []byte) {
	ne := binary.NativeEndian
	if len(b) < 12 || int(ne.Uint32(b[4:])) != index {
		return nil
	}
	found := false
	for b = b[12:]; len(b) >= 4; {
		n := int(ne.Uint16(b))
		if n < 4 || n > len(b) {
			return nil
		}
		switch v := b[4:n]; ne.Uint16(b[2:]) {
		case 1: // NDA_DST
			found = bytes.Equal(v, addr)
		case 2: // NDA_LLADDR
			mac = v
		}
		b = b[min((n+3)&^3, len(b)):]
	}
	if !found || len(mac) != 6 {
		return nil
	}
	return mac
}
