package activity

import (
	"encoding/binary"
	"net/netip"
	"strings"

	"golang.org/x/sys/unix"
)

// A device that keeps its look-ups private still says the name of the site in
// the clear when it opens an HTTPS connection (the TLS server name). Only that
// first message is copied out of the kernel; nothing is decrypted. QUIC and
// hidden names (ECH) are not read.

// helloFilter lets through the first TLS message of a connection to port 443.
// A packet starts at its IP header.
var helloFilter = []unix.SockFilter{
	{Code: 0x30, K: 0},              // 0: the first byte
	{Code: 0x54, K: 0xf0},           // its version
	{Code: 0x15, K: 0x40, Jf: 6},    // IPv4?
	{Code: 0x30, K: 9},              // protocol
	{Code: 0x15, K: 6, Jf: 20},      // TCP
	{Code: 0x28, K: 6},              // fragment
	{Code: 0x45, K: 0x1fff, Jt: 18}, // not the first piece
	{Code: 0xb1, K: 0},              // length of the header
	{Code: 0x05, K: 4},              //
	{Code: 0x15, K: 0x60, Jf: 15},   // 9: IPv6?
	{Code: 0x30, K: 6},              // next header
	{Code: 0x15, K: 6, Jf: 13},      // TCP
	{Code: 0x01, K: 40},             // length of the header
	{Code: 0x48, K: 2},              // 13: destination port
	{Code: 0x15, K: 443, Jf: 10},    //
	{Code: 0x50, K: 12},             // length of the TCP header
	{Code: 0x54, K: 0xf0},           //
	{Code: 0x74, K: 2},              //
	{Code: 0x0c, K: 0},              // where its data starts
	{Code: 0x07, K: 0},              //
	{Code: 0x50, K: 0},              // a TLS handshake record
	{Code: 0x15, K: 0x16, Jf: 3},    //
	{Code: 0x50, K: 5},              // that says hello
	{Code: 0x15, K: 1, Jf: 1},       //
	{Code: 0x06, K: 0xffff},         // 24: take
	{Code: 0x06, K: 0},              // 25: drop
}

// hello gives who opens a connection to where, and by which name; ok is false
// for anything else. p starts at the IP header. A hello cut over two packets is
// read as far as it goes: the next connection usually tells.
func hello(p []byte) (client, server netip.Addr, name string, ok bool) {
	var head int
	switch {
	case len(p) >= 20 && p[0]>>4 == 4 && p[9] == 6:
		head = int(p[0]&0xf) * 4
		client, server = netip.AddrFrom4([4]byte(p[12:16])), netip.AddrFrom4([4]byte(p[16:20]))
	case len(p) >= 40 && p[0]>>4 == 6 && p[6] == 6:
		head = 40
		client, server = netip.AddrFrom16([16]byte(p[8:24])), netip.AddrFrom16([16]byte(p[24:40]))
	default:
		return
	}
	if head < 20 || len(p) < head+20 {
		return
	}
	data := head + int(p[head+12]>>4)*4
	if len(p) < data+43 || p[data] != 0x16 || p[data+5] != 1 {
		return
	}
	b := p[data+43:] // past record and hello headers, version and random
	skip := func(width int) bool {
		if len(b) < width {
			return false
		}
		n := 0
		for _, c := range b[:width] {
			n = n<<8 | int(c)
		}
		if len(b) < width+n {
			return false
		}
		b = b[width+n:]
		return true
	}
	// session, cipher suites, compression
	if !skip(1) || !skip(2) || !skip(1) || len(b) < 2 {
		return
	}
	for b = b[2:]; len(b) >= 4; {
		kind, n := binary.BigEndian.Uint16(b), int(binary.BigEndian.Uint16(b[2:]))
		if kind != 0 {
			if !skip2(&b, 4+n) {
				return
			}
			continue
		}
		e := b[4:]
		// list length, type 0 (a host name), name length
		if len(e) < 5 || e[2] != 0 {
			return
		}
		l := int(binary.BigEndian.Uint16(e[3:]))
		if l == 0 || l > 253 || len(e) < 5+l {
			return
		}
		for _, c := range e[5 : 5+l] {
			if !(c == '.' || c == '-' || c == '_' || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z') {
				return // nothing that could pass for text on a page
			}
		}
		return client, server, strings.ToLower(string(e[5 : 5+l])), true
	}
	return
}

func skip2(b *[]byte, n int) bool {
	if len(*b) < n {
		return false
	}
	*b = (*b)[n:]
	return true
}
