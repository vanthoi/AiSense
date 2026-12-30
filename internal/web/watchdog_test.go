package web

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/engine"
)

func TestWatchdog(t *testing.T) {
	d := t.TempDir()
	c := config.Default([]config.Interface{{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	b, _ := json.Marshal(c)
	p := engine.Paths{Config: filepath.Join(d, "c.json"), State: d, Dnsmasq: filepath.Join(d, "d"), Netplan: filepath.Join(d, "n"), PPPoE: filepath.Join(d, "p")}
	os.WriteFile(p.Config, b, 0o600)
	e, err := engine.New(p, func(string, string, ...string) error { return nil }, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	state := map[string]string{"dnsmasq.service": "failed", "systemd-networkd.service": "active", "aisense-pppoe.service": "inactive", "aisense.service": "inactive"}
	var calls []string
	var fail error
	w := &Watchdog{Eng: e, State: func(u string) string { return state[u] }, Run: func(_, name string, a ...string) error {
		calls = append(calls, strings.Join(a, " "))
		return fail
	}}
	w.Check()
	if !slices.Equal(calls, []string{"reset-failed dnsmasq.service", "start dnsmasq.service"}) {
		t.Errorf("only the used, stopped service is started: %q", calls)
	}
	w.Check() // crashes again at once
	if l := e.Snapshot().Audit.Incidents; len(calls) != 4 || len(l) != 1 || !l[0].Fixed {
		t.Errorf("%q %+v", calls, l)
	}
	w.told, fail = nil, errors.New("boom")
	w.Check()
	if l := e.Snapshot().Audit.Incidents; len(l) != 2 || l[0].Fixed {
		t.Errorf("a failed start must stay visible: %+v", l)
	}
	calls, state["dnsmasq.service"] = nil, "activating"
	if w.Check(); len(calls) != 0 {
		t.Error("a starting service was disturbed")
	}
}

func TestWatchdogSSH(t *testing.T) {
	d := t.TempDir()
	c := config.Default([]config.Interface{{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	for _, x := range []struct {
		name            string
		ssh             *config.SSH
		active, answers bool
		want            string // part of the script that is run
	}{
		{"left to Ubuntu", nil, true, false, ""},
		{"off and stopped", &config.SSH{}, false, false, ""},
		{"off but running", &config.SSH{}, true, true, "disable -q --now"},
		{"on and answering", &config.SSH{Enabled: true, Password: true}, true, true, ""},
		{"on but hung", &config.SSH{Enabled: true, Password: true}, true, false, "systemctl start"},
	} {
		c.SSH = x.ssh
		b, _ := json.Marshal(c)
		p := engine.Paths{Config: filepath.Join(d, "c.json"), State: t.TempDir(), SSH: d}
		os.WriteFile(p.Config, b, 0o600)
		script := ""
		e, err := engine.New(p, func(_, name string, a ...string) error {
			if name == "systemd-run" {
				script = strings.Join(a, " ")
			} else if !x.active {
				return errors.New("inactive")
			}
			return nil
		}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		e.Answers = func(int) bool { return x.answers }
		(&Watchdog{Eng: e}).checkSSH()
		if (x.want == "") != (script == "") || !strings.Contains(script, x.want) {
			t.Errorf("%s: %q", x.name, script)
		}
		if n := len(e.Snapshot().Audit.Incidents); (n == 1) != (x.want != "") {
			t.Errorf("%s: %d incidents", x.name, n)
		}
	}
}

// A server that answered is not greeted again at the next look: each greeting
// is written to disk.
func TestSSHGreetedSeldom(t *testing.T) {
	d := t.TempDir()
	c := config.Default([]config.Interface{{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.SSH = &config.SSH{Enabled: true, Password: true}
	b, _ := json.Marshal(c)
	p := engine.Paths{Config: filepath.Join(d, "c.json"), State: t.TempDir(), SSH: d}
	os.WriteFile(p.Config, b, 0o600)
	up := true
	e, err := engine.New(p, func(_, name string, a ...string) error {
		if !up {
			return errors.New("inactive")
		}
		return nil
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	e.Answers = func(int) bool { n++; return up }
	e.SSHWrong()
	e.SSHWrong()
	if n != 1 {
		t.Fatal("greeted", n)
	}
	// One that is gone is noticed at once.
	up = false
	if e.SSHWrong() != "silent" || n != 2 {
		t.Fatal("not noticed", n)
	}
}
