package pppoe

import (
	"bytes"
	"crypto/md5"
	"crypto/rand"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"
)

type Config struct {
	Device   string   `json:"device"`
	Name     string   `json:"name"` // of the PPP device to create
	User     string   `json:"user"`
	Password string   `json:"password"`
	Service  string   `json:"service"`
	MTU      int      `json:"mtu"`
	DNS      []string `json:"dns"`
	Retry    int      `json:"retry,omitempty"` // seconds between attempts; 0 is 5
	IPv6     bool     `json:"ipv6,omitempty"`
	Memory   string   `json:"-"` // file that remembers the open session
	Reset    Reset    `json:"reset,omitzero"`
	Idle     int      `json:"idle,omitempty"`      // seconds without traffic before hanging up until there is some; 0 is never
	ForceMTU bool     `json:"force_mtu,omitempty"` // use MTU whatever the server says
	Metric   int      `json:"metric,omitempty"`    // of the default route, when there are several WANs
	forced   int
}

const (
	retry        = 3 * time.Second
	maxTries     = 10
	echoInterval = 10 * time.Second
	echoFailures = 3
	setupLimit   = 60 * time.Second
)

// negotiator runs option negotiation for LCP or IPCP.
type negotiator struct {
	name  string
	proto uint16
	send  func(control)

	ours  []opt                              // what we ask for
	check func([]opt) (nak, rej []opt)       // judges the peer's request
	nak   func(ours []opt, sugg []opt) []opt // applies the peer's suggestions
	id    byte
	tries int
	last  time.Time

	started, ackedByPeer, ackedPeer bool
}

func (n *negotiator) open() bool { return n.ackedByPeer && n.ackedPeer }

func (n *negotiator) request(now time.Time) {
	n.started, n.ackedByPeer, n.last = true, false, now
	n.id++
	n.tries++
	n.send(control{n.proto, confReq, n.id, buildOpts(n.ours)})
}

func (n *negotiator) tick(now time.Time) error {
	if !n.started || n.open() || now.Sub(n.last) < retry {
		return nil
	}
	if n.tries >= maxTries {
		return fmt.Errorf("%s: the server did not agree or did not answer", n.name)
	}
	if n.ackedByPeer { // our half is done; keep waiting for the peer's request
		n.last = now
		n.tries++
		return nil
	}
	n.request(now)
	return nil
}

func (n *negotiator) recv(c control, now time.Time) error {
	switch c.code {
	case confReq:
		os, err := parseOpts(c.data)
		if err != nil {
			return nil // drop it; the peer retransmits
		}
		nak, rej := n.check(os)
		n.ackedPeer = false
		switch {
		case len(rej) > 0:
			n.send(control{n.proto, confRej, c.id, buildOpts(rej)})
		case len(nak) > 0:
			n.send(control{n.proto, confNak, c.id, buildOpts(nak)})
		default:
			n.send(control{n.proto, confAck, c.id, c.data})
			n.ackedPeer = true
		}
	case confAck:
		if c.id == n.id && bytes.Equal(c.data, buildOpts(n.ours)) {
			n.ackedByPeer = true
		}
	case confNak, confRej:
		os, err := parseOpts(c.data)
		if err != nil || c.id != n.id || n.ackedByPeer {
			return nil
		}
		if n.tries >= maxTries {
			return fmt.Errorf("%s: could not agree on settings with the server", n.name)
		}
		if c.code == confNak {
			n.ours = n.nak(n.ours, os)
		} else {
			n.ours = slices.DeleteFunc(n.ours, func(o opt) bool {
				return slices.ContainsFunc(os, func(r opt) bool { return r.typ == o.typ })
			})
		}
		n.request(now)
	case termReq:
		n.send(control{n.proto, termAck, c.id, nil})
		return fmt.Errorf("the server hung up (%s)%s", n.name, reason(c.data))
	}
	return nil
}

// reason formats peer-supplied text for the log.
func reason(b []byte) string {
	s := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, strings.ToValidUTF8(string(b), ""))
	if s == "" {
		return ""
	}
	return ": " + s[:min(len(s), 200)]
}

// session is the protocol state after discovery. It has no I/O of its own, so
// tests can drive it directly.
type session struct {
	cfg  Config
	send func(control)
	up   func(local, remote netip.Addr) error
	net  func() error // creates the PPP device before IPCP starts

	lcp, ipcp *negotiator
	v6        *ipv6cp // nil without IPv6
	auth      uint16  // protocol the peer wants us to use, 0 for none
	magic     []byte
	peerMRU   int

	authed, online bool
	begun, authTry time.Time
	authID         byte
	local, remote  netip.Addr
	echoSent       time.Time
	echoLost       int
}

func u16(v int) []byte { return be.AppendUint16(nil, uint16(v)) }

func newSession(cfg Config, send func(control), net func() error, up func(l, r netip.Addr) error) *session {
	s := &session{cfg: cfg, send: send, net: net, up: up, magic: make([]byte, 4), peerMRU: 1492,
		local: netip.IPv4Unspecified()}
	rand.Read(s.magic)
	s.lcp = &negotiator{name: "LCP", proto: protoLCP, send: send,
		ours: []opt{{1, u16(cfg.MTU)}, {5, s.magic}}, check: s.checkLCP, nak: s.nakLCP}
	s.ipcp = &negotiator{name: "IPCP", proto: protoIPCP, send: send,
		ours: []opt{{3, s.local.AsSlice()}}, check: s.checkIPCP, nak: s.nakIPCP}
	return s
}

func (s *session) start(now time.Time) {
	s.begun = now
	s.lcp.request(now)
}

func (s *session) checkLCP(os []opt) (nak, rej []opt) {
	auth, mru := uint16(0), 1500
	for _, o := range os {
		switch {
		case o.typ == 1 && len(o.data) == 2: // MRU
			mru = int(be.Uint16(o.data))
		case o.typ == 3 && len(o.data) >= 2: // authentication
			p := be.Uint16(o.data)
			if p == protoPAP || (p == protoCHAP && len(o.data) == 3 && o.data[2] == 5) {
				auth = p
			} else { // e.g. MS-CHAPv2 or EAP: ask for CHAP with MD5 instead
				nak = append(nak, opt{3, []byte{protoCHAP >> 8, protoCHAP & 0xff, 5}})
			}
		case o.typ == 5 && len(o.data) == 4: // magic number
			if bytes.Equal(o.data, s.magic) { // our own packet came back: a loop
				nak = append(nak, opt{5, []byte{s.magic[0] ^ 0xff, s.magic[1], s.magic[2], s.magic[3]}})
			}
		default:
			rej = append(rej, o)
		}
	}
	if len(nak)+len(rej) == 0 {
		s.auth, s.peerMRU = auth, mru
	}
	return
}

func (s *session) nakLCP(ours, sugg []opt) []opt {
	for _, o := range sugg {
		if o.typ == 1 && len(o.data) == 2 {
			if m := int(be.Uint16(o.data)); m >= 576 && m < s.cfg.MTU {
				s.cfg.MTU = m
				for i := range ours {
					if ours[i].typ == 1 {
						ours[i].data = u16(m)
					}
				}
			}
		}
		if o.typ == 5 {
			rand.Read(s.magic) // shared with ours
		}
	}
	return ours
}

func (s *session) checkIPCP(os []opt) (nak, rej []opt) {
	for _, o := range os {
		if o.typ == 3 && len(o.data) == 4 {
			s.remote, _ = netip.AddrFromSlice(o.data)
		} else {
			rej = append(rej, o)
		}
	}
	return
}

func (s *session) nakIPCP(ours, sugg []opt) []opt {
	for _, o := range sugg {
		if a, ok := netip.AddrFromSlice(o.data); o.typ == 3 && ok && a.Is4() {
			s.local = a
			return []opt{{3, o.data}}
		}
	}
	return ours
}

// recv handles one PPP frame. An error ends the connection.
func (s *session) recv(b []byte, now time.Time) error {
	if len(b) < 2 {
		return nil
	}
	proto := be.Uint16(b)
	switch {
	case proto == protoLCP, proto == protoPAP, proto == protoCHAP, proto == protoIPCP, proto == protoIPv6CP && s.v6 != nil && !s.v6.off:
	default:
		// Tell the peer we do not do this (compression, or IPv6 when it is off).
		if s.lcp.open() && proto >= 0x8000 {
			s.lcp.id++
			s.send(control{protoLCP, protoRej, s.lcp.id, b[:min(len(b), 1400)]})
		}
		return nil
	}
	c, err := parseControl(b)
	if err != nil {
		return nil
	}
	switch proto {
	case protoLCP:
		err = s.recvLCP(c, now)
	case protoPAP:
		err = s.recvPAP(c)
	case protoCHAP:
		err = s.recvCHAP(c)
	case protoIPCP:
		if !s.authed {
			return nil // too early; the peer retransmits
		}
		if s.online && c.code == confReq {
			return errors.New("the server restarted IP negotiation")
		}
		err = s.ipcp.recv(c, now)
	case protoIPv6CP:
		if !s.online {
			return nil // too early; the peer retransmits
		}
		if err := s.v6.recv(c, now); err != nil {
			s.v6.stop(err.Error())
		}
	}
	if err != nil {
		return err
	}
	return s.advance(now)
}

func (s *session) recvLCP(c control, now time.Time) error {
	switch c.code {
	case confReq:
		if s.authed {
			return errors.New("the server restarted link negotiation")
		}
	case echoReq:
		if s.lcp.open() && len(c.data) >= 4 {
			s.send(control{protoLCP, echoRep, c.id, slices.Concat(s.magic, c.data[4:])})
		}
		return nil
	case echoRep:
		s.echoLost = 0
		return nil
	case protoRej:
		if len(c.data) >= 2 && be.Uint16(c.data) == protoIPCP {
			return errors.New("the server does not support IPv4")
		}
		if len(c.data) >= 2 && be.Uint16(c.data) == protoIPv6CP && s.v6 != nil {
			s.v6.stop("the provider does not support it")
		}
		return nil
	}
	return s.lcp.recv(c, now)
}

func (s *session) recvPAP(c control) error {
	if s.auth != protoPAP || !s.lcp.open() || c.id != s.authID {
		return nil
	}
	switch c.code {
	case 2:
		s.authed = true
	case 3:
		return fmt.Errorf("wrong PPPoE user name or password (PAP). If they are right, the provider may still hold an earlier connection, which can take a few minutes to clear")
	}
	return nil
}

func (s *session) recvCHAP(c control) error {
	if s.auth != protoCHAP || !s.lcp.open() {
		return nil
	}
	switch c.code {
	case 1: // challenge; may come again at any time during the session
		if len(c.data) < 1 || int(c.data[0]) > len(c.data)-1 || c.data[0] == 0 {
			return nil
		}
		h := md5.Sum(slices.Concat([]byte{c.id}, []byte(s.cfg.Password), c.data[1:1+c.data[0]]))
		s.authID = c.id
		s.send(control{protoCHAP, 2, c.id, slices.Concat([]byte{16}, h[:], []byte(s.cfg.User))})
	case 3:
		if c.id == s.authID {
			s.authed = true
		}
	case 4:
		return fmt.Errorf("wrong PPPoE user name or password (CHAP)%s. If they are right, the provider may still hold an earlier connection, which can take a few minutes to clear", reason(c.data))
	}
	return nil
}

// advance moves to the next phase once the current one is complete.
func (s *session) advance(now time.Time) error {
	if !s.lcp.open() {
		return nil
	}
	if s.auth == 0 {
		s.authed = true
	}
	if !s.authed {
		if s.auth == protoPAP && now.Sub(s.authTry) >= retry {
			s.authTry = now
			s.authID++
			u, p := []byte(s.cfg.User), []byte(s.cfg.Password)
			s.send(control{protoPAP, 1, s.authID, slices.Concat([]byte{byte(len(u))}, u, []byte{byte(len(p))}, p)})
		}
		return nil
	}
	if !s.ipcp.started {
		if err := s.net(); err != nil {
			return err
		}
		s.cfg.detail("PPPoE: signed in, asking for an address")
		s.ipcp.request(now)
	}
	if s.ipcp.open() && !s.online {
		if !s.local.IsValid() || s.local.IsUnspecified() {
			return errors.New("the server did not assign an IP address")
		}
		s.online, s.echoSent = true, now
		if err := s.up(s.local, s.remote); err != nil {
			return err
		}
	}
	if s.online && s.v6 != nil {
		s.v6.advance(now)
	}
	return nil
}

func (s *session) tick(now time.Time) error {
	if err := errors.Join(s.lcp.tick(now), s.ipcp.tick(now)); err != nil {
		return err
	}
	if !s.online {
		if now.Sub(s.begun) > setupLimit {
			return errors.New("setting up the connection took too long")
		}
		return s.advance(now)
	}
	if s.v6 != nil && !s.v6.off {
		if err := s.v6.tick(now); err != nil {
			s.v6.stop("the provider does not answer")
		}
	}
	if now.Sub(s.echoSent) >= echoInterval {
		if s.echoLost >= echoFailures {
			return errors.New("lost contact with the PPPoE server")
		}
		s.echoSent = now
		s.echoLost++
		s.lcp.id++
		s.send(control{protoLCP, echoReq, s.lcp.id, slices.Clone(s.magic)})
	}
	return nil
}

func (s *session) mtu() int {
	if s.cfg.forced > 0 {
		return s.cfg.forced
	}
	return min(s.cfg.MTU, s.peerMRU)
}
