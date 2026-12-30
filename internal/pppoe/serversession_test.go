package pppoe

import (
	"encoding/hex"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// The examples of RFC 1320 and RFC 2759 section 9.2.
func TestMSCHAPExamples(t *testing.T) {
	if got := hex.EncodeToString(md4([]byte("abc"))); got != "a448017aaf21d8525fc10ae87aa6729d" {
		t.Error("md4", got)
	}
	if got := hex.EncodeToString(md4([]byte(strings.Repeat("1234567890", 8)))); got != "e33b4ddc9c38f2199c3e7b164fcc0536" {
		t.Error("md4 long", got)
	}
	ours, _ := hex.DecodeString("5B5D7C7D7B3F2F3E3C2C602132262628")
	peer, _ := hex.DecodeString("21402324255E262A28295F2B3A337C7E")
	response := ntResponse(ours, peer, "User", "clientPass")
	if got := strings.ToUpper(hex.EncodeToString(response)); got != "82309ECD8D708B5EA08FAA3981CD83544233114A3D85D6DF" {
		t.Error("response", got)
	}
	if got := msSuccess(ours, peer, response, "User", "clientPass"); got != "S=407A5589115FD0D6209F510FE9C04566932CDA56" {
		t.Error("proof", got)
	}
}

// The server against AiSense's own client.
func talk(t *testing.T, methods []string, password, typed string) (*session, *serverSession, error) {
	var toClient, toServer [][]byte
	now := time.Unix(1000, 0)
	var seen Attempt
	server := newServerSession(serverSession{methods: methods, local: netip.MustParseAddr("10.20.0.1"), client: netip.MustParseAddr("10.20.0.2"),
		dns: []netip.Addr{netip.MustParseAddr("10.20.0.1")}, name: "aisense", mtuMax: 1492,
		send: func(c control) { toClient = append(toClient, c.bytes()) },
		check: func(a Attempt) Verdict {
			seen = a
			if a.Method == PAP {
				return Verdict{OK: a.User == "ann" && a.Password == password}
			}
			return Verdict{OK: a.User == "ann" && Verify(a, password).OK}
		},
		net: func() error { return nil }, up: func() error { return nil }})
	client := newSession(Config{User: "ann", Password: typed, MTU: 1492}, func(c control) { toServer = append(toServer, c.bytes()) },
		func() error { return nil }, func(netip.Addr, netip.Addr) error { return nil })
	client.start(now)
	server.start(now)
	for range 200 {
		for len(toServer) > 0 {
			b := toServer[0]
			toServer = toServer[1:]
			if err := server.recv(b, now); err != nil {
				return client, server, err
			}
		}
		for len(toClient) > 0 {
			b := toClient[0]
			toClient = toClient[1:]
			if err := client.recv(b, now); err != nil {
				return client, server, err
			}
		}
		if client.online && server.online {
			if seen.Method != server.method {
				t.Error("checked as", seen.Method)
			}
			return client, server, nil
		}
		now = now.Add(time.Second)
		if err := server.tick(now); err != nil {
			return client, server, err
		}
		client.tick(now)
	}
	t.Fatal("no connection", server.method, server.lcp.open(), server.authed)
	return nil, nil, nil
}

func TestServerWithOurClient(t *testing.T) {
	for _, c := range []struct {
		methods []string
		used    string
	}{
		{[]string{PAP}, PAP},
		{[]string{CHAP}, CHAP},
		{[]string{MSCHAP, CHAP, PAP}, CHAP}, // the client asks for CHAP instead of MS-CHAPv2
		{[]string{MSCHAP, PAP}, PAP},
	} {
		client, server, err := talk(t, c.methods, "secret-one", "secret-one")
		if err != nil {
			t.Fatal(c.methods, err)
		}
		if server.method != c.used || server.user != "ann" || client.local.String() != "10.20.0.2" || client.remote.String() != "10.20.0.1" {
			t.Error(c.methods, server.method, server.user, client.local, client.remote)
		}
	}
	for _, m := range []string{PAP, CHAP} {
		if client, _, err := talk(t, []string{m}, "secret-one", "wrong"); err == nil || client.authed {
			t.Error(m, "a wrong password got in")
		}
	}
}
