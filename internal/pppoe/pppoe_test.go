package pppoe

import (
	"bytes"
	"crypto/md5"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
)

// server is a minimal PPP peer for driving session.
type server struct {
	t        *testing.T
	auth     []byte // authentication option it asks for
	password string
	s        *session
	queue    [][]byte
	online   string
	naked    bool
}

func (v *server) reply(c control) { v.queue = append(v.queue, c.bytes()) }

func (v *server) handle(c control) {
	switch c.proto {
	case protoLCP:
		switch c.code {
		case confReq:
			v.reply(control{protoLCP, confAck, c.id, c.data})
			if !v.naked {
				v.reply(control{protoLCP, confReq, 1, buildOpts([]opt{{1, u16(1480)}, {3, v.auth}, {7, nil}, {5, []byte{1, 2, 3, 4}}})})
			}
		case confRej: // we must drop option 7 only
			if !bytes.Equal(c.data, []byte{7, 2}) {
				v.t.Errorf("rejected %x", c.data)
			}
			v.reply(control{protoLCP, confReq, 2, buildOpts([]opt{{1, u16(1480)}, {3, v.auth}, {5, []byte{1, 2, 3, 4}}})})
		case confNak:
			v.naked = true
			v.auth = c.data[2:c.data[1]]
			v.reply(control{protoLCP, confReq, 3, buildOpts([]opt{{1, u16(1480)}, {3, v.auth}})})
		case confAck:
			if be.Uint16(v.auth) == protoCHAP {
				v.reply(control{protoCHAP, 1, 9, append([]byte{4, 'a', 'b', 'c', 'd'}, "srv"...)})
			}
		}
	case protoPAP:
		code := byte(3)
		if string(c.data) == "\x04user"+string(rune(len(v.password)))+v.password {
			code = 2
		}
		v.reply(control{protoPAP, code, c.id, []byte{0}})
	case protoCHAP:
		h := md5.Sum([]byte("\x09" + v.password + "abcd"))
		code := byte(4)
		if bytes.Equal(c.data, slices.Concat([]byte{16}, h[:], []byte("user"))) {
			code = 3
		}
		v.reply(control{protoCHAP, code, c.id, nil})
	case protoIPCP:
		if c.code != confReq {
			return
		}
		want := []byte{10, 0, 0, 7}
		if bytes.Equal(c.data[2:], want) {
			v.reply(control{protoIPCP, confAck, c.id, c.data})
			v.reply(control{protoIPCP, confReq, 1, buildOpts([]opt{{3, []byte{10, 0, 0, 1}}})})
		} else {
			v.reply(control{protoIPCP, confNak, c.id, buildOpts([]opt{{3, want}})})
		}
	}
}

func dial(t *testing.T, auth []byte, serverPw, pw string) (*server, error) {
	v := &server{t: t, auth: auth, password: serverPw}
	v.s = newSession(Config{User: "user", Password: pw, MTU: 1492}, v.handle, func() error { return nil },
		func(l, r netip.Addr) error { v.online = l.String() + " " + r.String(); return nil })
	now := time.Unix(1000, 0)
	v.s.start(now)
	for len(v.queue) > 0 {
		b := v.queue[0]
		v.queue = v.queue[1:]
		if err := v.s.recv(b, now); err != nil {
			return v, err
		}
	}
	return v, nil
}

func TestConnect(t *testing.T) {
	for name, auth := range map[string][]byte{"pap": {0xc0, 0x23}, "chap-md5": {0xc2, 0x23, 5}, "mschapv2 asks for md5": {0xc2, 0x23, 0x81}} {
		t.Run(name, func(t *testing.T) {
			v, err := dial(t, auth, "pw", "pw")
			if err != nil || v.online != "10.0.0.7 10.0.0.1" || v.s.mtu() != 1480 {
				t.Fatalf("%v online=%q mtu=%d", err, v.online, v.s.mtu())
			}
			if _, err := dial(t, auth, "pw", "bad"); err == nil || !strings.Contains(err.Error(), "password") {
				t.Fatalf("wrong password: %v", err)
			}
		})
	}
}

func TestDeadPeerAndSilence(t *testing.T) {
	v, err := dial(t, []byte{0xc2, 0x23, 5}, "pw", "pw")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1000, 0)
	for i := 0; i < 10 && err == nil; i++ {
		now = now.Add(echoInterval)
		err = v.s.tick(now)
	}
	if err == nil {
		t.Error("dead peer not noticed")
	}
	s := newSession(Config{MTU: 1492}, func(control) {}, nil, nil)
	now = time.Unix(1000, 0)
	s.start(now)
	for i := 0; i < 100 && s.tick(now) == nil; i++ {
		now = now.Add(time.Second)
	}
	if now.Sub(time.Unix(1000, 0)) > setupLimit+2*time.Second {
		t.Error("a silent server is not given up on")
	}
}

func TestDiscoveryRoundTrip(t *testing.T) {
	src, dst := []byte{2, 0, 0, 0, 0, 1}, []byte{2, 0, 0, 0, 0, 2}
	b := buildDiscovery(dst, src, pado, 7, []tag{{tagAC, []byte("ac")}, {tagCookie, []byte{1, 2}}})
	d, err := parseDiscovery(append(b, make([]byte, 20)...)) // Ethernet padding
	if v, _ := d.get(tagCookie); err != nil || d.sid != 7 || !bytes.Equal(v, []byte{1, 2}) || len(d.tags) != 2 {
		t.Fatalf("%+v %v", d, err)
	}
}

// Everything here comes from the network, so no input may crash the client.
func FuzzPackets(f *testing.F) {
	f.Add([]byte{0xc0, 0x21, 1, 1, 0, 8, 1, 4, 5, 0xd4})
	f.Add([]byte{0xc2, 0x23, 1, 1, 0, 9, 4, 1, 2, 3, 4})
	f.Add([]byte{0x80, 0x57, 1, 1, 0, 4})
	f.Fuzz(func(t *testing.T, b []byte) {
		parseDiscovery(b)
		for _, stage := range []int{0, 1, 2} {
			s := newSession(Config{User: "u", Password: "p", MTU: 1492}, func(control) {}, func() error { return nil }, func(l, r netip.Addr) error { return nil })
			s.start(time.Unix(1, 0))
			if stage > 0 {
				s.lcp.ackedByPeer, s.lcp.ackedPeer, s.auth = true, true, protoCHAP
			}
			s.authed = stage > 1
			s.recv(b, time.Unix(1, 0))
		}
	})
}

func TestIPv6(t *testing.T) {
	id := interfaceID([]byte{2, 0, 0, 0, 0, 1})
	peer := []byte{0, 0, 0, 0, 0, 0, 0, 9}
	run := func(answer func(v *server, c control)) (*server, string) {
		got := ""
		v := &server{t: t, auth: []byte{0xc0, 0x23}, password: "pw"}
		send := func(c control) {
			if c.proto == protoIPv6CP {
				answer(v, c)
			} else {
				v.handle(c)
			}
		}
		v.s = newSession(Config{User: "user", Password: "pw", MTU: 1492, IPv6: true}, send, func() error { return nil }, func(l, r netip.Addr) error { v.online = l.String(); return nil })
		v.s.v6 = newIPv6CP(Config{}, id, send, func(l netip.Addr) error { got += l.String(); return nil })
		now := time.Unix(1000, 0)
		v.s.start(now)
		for i := 0; i < 60; i++ {
			for len(v.queue) > 0 {
				b := v.queue[0]
				v.queue = v.queue[1:]
				if err := v.s.recv(b, now); err != nil {
					t.Fatal(err)
				}
			}
			now = now.Add(time.Second)
			v.s.echoSent = now // the fake server does not answer echoes
			if err := v.s.tick(now); err != nil {
				t.Fatal(err)
			}
		}
		if v.online == "" {
			t.Error("IPv4 did not come up")
		}
		return v, got
	}
	if _, got := run(func(v *server, c control) {
		if c.code == confReq {
			v.reply(control{protoIPv6CP, confAck, c.id, c.data})
			v.reply(control{protoIPv6CP, confReq, 1, buildOpts([]opt{{1, peer}})})
		}
	}); got != "fe80::ff:fe00:1" {
		t.Errorf("got %q", got)
	}
	// The provider wants us to use another identifier.
	if _, got := run(func(v *server, c control) {
		if c.code == confReq && bytes.Equal(c.data[2:], id) {
			v.reply(control{protoIPv6CP, confNak, c.id, buildOpts([]opt{{1, []byte{0, 0, 0, 0, 0, 0, 0, 7}}})})
		} else if c.code == confReq {
			v.reply(control{protoIPv6CP, confAck, c.id, c.data})
			v.reply(control{protoIPv6CP, confReq, 1, buildOpts([]opt{{1, peer}})})
		}
	}); got != "fe80::7" {
		t.Errorf("got %q", got)
	}
	// Refusal, silence and hanging up leave IPv4 alone.
	for name, f := range map[string]func(v *server, c control){
		"refused": func(v *server, c control) { v.reply(control{protoLCP, protoRej, 1, []byte{0x80, 0x57, 1}}) },
		"silent":  func(*server, control) {},
		"closed":  func(v *server, c control) { v.reply(control{protoIPv6CP, termReq, 1, nil}) },
	} {
		if v, got := run(f); got != "" || !v.s.v6.off {
			t.Errorf("%s: %q off=%v", name, got, v.s.v6.off)
		}
	}
}
