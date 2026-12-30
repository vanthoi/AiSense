package web

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
)

func TestParseLeases(t *testing.T) {
	l := parseLeases("TCP:5000:192.168.1.50:80:0:a game: online\nbad\nUDP:6000:192.168.1.51:6000:1800000000:x\n")
	if len(l) != 2 || l[0] != (portMapping{"TCP", "5000", "192.168.1.50", "80", 0, "a game: online"}) || l[1].Until != 1800000000 {
		t.Error(l)
	}
}

func TestLackingServices(t *testing.T) {
	old := lookProgram
	defer func() { lookProgram = old }()
	lookProgram = func(string) (string, error) { return "", errors.New("not here") }
	c := &config.Config{}
	if l := lacking(c); len(l) != 0 {
		t.Error("nothing is switched on:", l)
	}
	c.IPsec.Tunnels = []config.IPsecTunnel{{Disabled: true}}
	c.HA.Enabled = true
	if l := lacking(c); !slices.Equal(l, []string{"ha"}) {
		t.Error(l)
	}
	c.IPsec.Tunnels = append(c.IPsec.Tunnels, config.IPsecTunnel{})
	if l := lacking(c); !slices.Equal(l, []string{"ipsec", "ha"}) || serviceNames(l) != "IPsec, keepalived" || !strings.Contains(aptNames(l), "strongswan-swanctl") {
		t.Error(l, aptNames(l))
	}
	lookProgram = func(p string) (string, error) { return "/usr/sbin/" + p, nil }
	if l := lacking(c); len(l) != 0 {
		t.Error("all installed:", l)
	}
}

// Only the secondary of a pair installs without being asked, one run at a time.
func TestSecondaryInstalls(t *testing.T) {
	oldL, oldI := lookProgram, installPackages
	defer func() { lookProgram, installPackages = oldL, oldI }()
	lookProgram = func(string) (string, error) { return "", errors.New("not here") }
	asked := make(chan []string, 4)
	installPackages = func(_ *http.Request, p ...string) error { asked <- p; return errors.New("no Internet") }
	s, r := &Server{}, httptest.NewRequest("GET", "/api/ha/challenge", nil)
	c := &config.Config{}
	c.HA.Enabled, c.HA.Role = true, "primary"
	s.installFollowed(r, c)
	c.HA.Role = "secondary"
	s.installFollowed(r, c)
	if p := <-asked; !slices.Equal(p, optional["ha"].Pkgs) {
		t.Error("installed:", p)
	}
	for i := 0; ; i++ {
		s.pair.mu.Lock()
		done := !s.pair.installing
		s.pair.mu.Unlock()
		if done {
			break
		}
		if i > 500 {
			t.Fatal("the run does not end")
		}
		time.Sleep(time.Millisecond)
	}
	s.installFollowed(r, c) // too soon after a failure
	if len(asked) != 0 || s.pair.installing {
		t.Error("tried again at once, or the primary installed")
	}
}
