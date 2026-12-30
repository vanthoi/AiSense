package pppoe

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"
)

// authWanted asks for a way to sign in, as it stands in LCP.
func authWanted(method string) opt {
	switch method {
	case MSCHAP:
		return opt{3, []byte{protoCHAP >> 8, protoCHAP & 0xff, 0x81}}
	case CHAP:
		return opt{3, []byte{protoCHAP >> 8, protoCHAP & 0xff, 5}}
	}
	return opt{3, []byte{protoPAP >> 8, protoPAP & 0xff}}
}

func methodOf(o []byte) string {
	switch {
	case len(o) == 2 && be.Uint16(o) == protoPAP:
		return PAP
	case len(o) == 3 && be.Uint16(o) == protoCHAP && o[2] == 5:
		return CHAP
	case len(o) == 3 && be.Uint16(o) == protoCHAP && o[2] == 0x81:
		return MSCHAP
	}
	return ""
}

// serverSession is one client after discovery. Like session it has no I/O of its
// own.
type serverSession struct {
	methods []string // allowed, the preferred first
	local   netip.Addr
	client  netip.Addr
	dns     []netip.Addr
	name    string // of this server, in the challenge
	mtuMax  int

	send  func(control)
	check func(Attempt) Verdict // may take a moment
	net   func() error          // creates the PPP device before IPCP starts
	up    func() error

	lcp, ipcp      *negotiator
	method         string
	magic          []byte
	peerMRU, tries int
	challenge      []byte
	authID         byte
	asked          time.Time
	user           string
	authed, online bool
	begun          time.Time
	echoSent       time.Time
	echoLost       int
}

func newServerSession(s serverSession) *serverSession {
	v := &s
	v.magic, v.peerMRU, v.method = make([]byte, 4), 1492, v.methods[0]
	rand.Read(v.magic)
	v.lcp = &negotiator{name: "LCP", proto: protoLCP, send: v.send,
		ours: []opt{{1, u16(v.mtuMax)}, authWanted(v.method), {5, v.magic}}, check: v.checkLCP, nak: v.nakLCP}
	v.ipcp = &negotiator{name: "IPCP", proto: protoIPCP, send: v.send,
		ours: []opt{{3, v.local.AsSlice()}}, check: v.checkIPCP, nak: func(ours, _ []opt) []opt { return ours }}
	return v
}

func (s *serverSession) start(now time.Time) {
	s.begun = now
	s.lcp.request(now)
}

func (s *serverSession) checkLCP(os []opt) (nak, rej []opt) {
	mru := 1500
	for _, o := range os {
		switch {
		case o.typ == 1 && len(o.data) == 2:
			mru = int(be.Uint16(o.data))
		case o.typ == 5 && len(o.data) == 4:
		default: // the client may not ask us to sign in, nor to compress
			rej = append(rej, o)
		}
	}
	if len(rej) == 0 {
		s.peerMRU = mru
	}
	return
}

// nakLCP takes up what the client would rather do, among what is allowed.
func (s *serverSession) nakLCP(ours, sugg []opt) []opt {
	for _, o := range sugg {
		if o.typ != 3 {
			continue
		}
		if m := methodOf(o.data); slices.Contains(s.methods, m) {
			s.method = m
		} else { // it named something we do not do: offer the next of ours
			i := slices.Index(s.methods, s.method)
			s.method = s.methods[(i+1)%len(s.methods)]
		}
		for i := range ours {
			if ours[i].typ == 3 {
				ours[i] = authWanted(s.method)
			}
		}
	}
	return ours
}

func (s *serverSession) checkIPCP(os []opt) (nak, rej []opt) {
	for _, o := range os {
		var want netip.Addr
		switch {
		case o.typ == 3 && len(o.data) == 4:
			want = s.client
		case o.typ == 129 && len(o.data) == 4 && len(s.dns) > 0: // primary DNS
			want = s.dns[0]
		case o.typ == 131 && len(o.data) == 4 && len(s.dns) > 1:
			want = s.dns[1]
		default:
			rej = append(rej, o)
			continue
		}
		if got, _ := netip.AddrFromSlice(o.data); got != want {
			nak = append(nak, opt{o.typ, want.AsSlice()})
		}
	}
	return
}

func (s *serverSession) recv(b []byte, now time.Time) error {
	if len(b) < 2 {
		return nil
	}
	proto := be.Uint16(b)
	if proto != protoLCP && proto != protoPAP && proto != protoCHAP && proto != protoIPCP {
		if s.lcp.open() && proto >= 0x8000 { // IPv6 and compression are not offered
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
		switch c.code {
		case confReq:
			if s.authed {
				return errors.New("the client started over")
			}
			err = s.lcp.recv(c, now)
		case echoReq:
			if s.lcp.open() && len(c.data) >= 4 {
				s.send(control{protoLCP, echoRep, c.id, slices.Concat(s.magic, c.data[4:])})
			}
		case echoRep:
			s.echoLost = 0
		case termReq:
			s.send(control{protoLCP, termAck, c.id, nil})
			return errors.New("the client hung up")
		case protoRej:
		default:
			err = s.lcp.recv(c, now)
		}
	case protoPAP:
		err = s.recvPAP(c)
	case protoCHAP:
		err = s.recvCHAP(c)
	case protoIPCP:
		if !s.authed {
			return nil
		}
		err = s.ipcp.recv(c, now)
	}
	if err != nil {
		return err
	}
	return s.advance(now)
}

// sane bounds what a stranger on the wire can hand to the check.
func sane(name string) bool {
	return name != "" && len(name) <= 128 && !strings.ContainsFunc(name, func(r rune) bool { return r < ' ' || r == 0x7f })
}

func (s *serverSession) recvPAP(c control) error {
	if s.method != PAP || !s.lcp.open() || c.code != 1 || s.authed {
		return nil
	}
	d := c.data
	if len(d) < 2 || int(d[0])+2 > len(d) {
		return nil
	}
	user, rest := string(d[1:1+d[0]]), d[1+d[0]:]
	if int(rest[0])+1 > len(rest) || !sane(user) {
		return nil
	}
	v := s.check(Attempt{User: user, Method: PAP, Password: string(rest[1 : 1+rest[0]])})
	if !v.OK {
		s.send(control{protoPAP, 3, c.id, []byte{0}})
		return refused(user, v)
	}
	s.send(control{protoPAP, 2, c.id, []byte{0}})
	s.user, s.authed = user, true
	return nil
}

func refused(user string, v Verdict) error {
	if v.Why != "" {
		return fmt.Errorf("%s was not let in: %s", user, v.Why)
	}
	return fmt.Errorf("wrong user name or password of %s", user)
}

func (s *serverSession) ask(now time.Time) {
	s.asked = now
	s.tries++
	s.send(control{protoCHAP, 1, s.authID, slices.Concat([]byte{byte(len(s.challenge))}, s.challenge, []byte(s.name))})
}

func (s *serverSession) recvCHAP(c control) error {
	if s.method == PAP || !s.lcp.open() || c.code != 2 || c.id != s.authID || s.challenge == nil {
		return nil
	}
	if s.authed { // a repeat, because the answer got lost
		return nil
	}
	d := c.data
	if len(d) < 1 || int(d[0])+1 > len(d) {
		return nil
	}
	value, user := d[1:1+d[0]], string(d[1+d[0]:])
	if !sane(user) {
		return nil
	}
	a := Attempt{User: user, Method: s.method, ID: c.id, Challenge: s.challenge, Response: value}
	if s.method == MSCHAP {
		if len(value) != 49 {
			return nil
		}
		a.Peer, a.Response = value[:16], value[24:48]
	}
	v := s.check(a)
	if !v.OK {
		m := "Authentication failed"
		if s.method == MSCHAP {
			m = "E=691 R=0 V=3"
		}
		s.send(control{protoCHAP, 4, c.id, []byte(m)})
		return refused(user, v)
	}
	m := "Welcome"
	if s.method == MSCHAP {
		m = v.Proof + " M=Welcome"
	}
	s.send(control{protoCHAP, 3, c.id, []byte(m)})
	s.user, s.authed = user, true
	return nil
}

func (s *serverSession) advance(now time.Time) error {
	if !s.lcp.open() {
		return nil
	}
	if !s.authed {
		if s.method != PAP && s.challenge == nil {
			s.challenge = make([]byte, 16)
			rand.Read(s.challenge)
			s.authID++
			s.ask(now)
		}
		return nil
	}
	if !s.ipcp.started {
		if err := s.net(); err != nil {
			return err
		}
		s.ipcp.request(now)
	}
	if s.ipcp.open() && !s.online {
		s.online, s.echoSent = true, now
		return s.up()
	}
	return nil
}

func (s *serverSession) mtu() int { return min(s.mtuMax, s.peerMRU) }

func (s *serverSession) tick(now time.Time) error {
	if err := errors.Join(s.lcp.tick(now), s.ipcp.tick(now)); err != nil {
		return errors.New("the client did not agree or did not answer")
	}
	if !s.online {
		if now.Sub(s.begun) > setupLimit {
			return errors.New("setting up the connection took too long")
		}
		if !s.authed && s.challenge != nil && now.Sub(s.asked) >= retry {
			s.ask(now)
		}
		return s.advance(now)
	}
	if now.Sub(s.echoSent) >= echoInterval {
		if s.echoLost >= echoFailures {
			return errors.New("the client is gone")
		}
		s.echoSent = now
		s.echoLost++
		s.lcp.id++
		s.send(control{protoLCP, echoReq, s.lcp.id, slices.Clone(s.magic)})
	}
	return nil
}
