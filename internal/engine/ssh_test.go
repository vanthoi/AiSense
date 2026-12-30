package engine

import (
	"os"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/sshd"
)

func TestSSH(t *testing.T) {
	e, r, p := start(t)
	keys := 0
	e.SSHD = func() sshd.State { return sshd.State{Accounts: []sshd.Account{{Name: "ubuntu", Keys: keys}}} }
	conf := func() string { b, _ := os.ReadFile(p.sshConf()); return string(b) }
	called := func(s string) bool {
		r.Lock()
		defer r.Unlock()
		for _, c := range r.calls {
			if strings.Contains(c, s) {
				return true
			}
		}
		return false
	}
	set := func(s *config.SSH) error {
		c := e.Snapshot().Draft.Clone()
		c.SSH = s
		if err := e.SetDraft(c, e.Snapshot().Rev); err != nil {
			return err
		}
		r.Lock()
		r.calls = nil
		r.Unlock()
		if err := e.Apply(); err != nil {
			return err
		}
		return e.Confirm()
	}
	if conf() != "" || called("ssh") {
		t.Fatal("SSH was touched without being asked", r.calls)
	}
	key := config.SSHKey{ID: "a", Name: "Laptop", Account: "ubuntu", Key: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"}
	if err := set(&config.SSH{Enabled: true}); err == nil || !strings.Contains(err.Error(), "nobody could sign in") || conf() != "" {
		t.Fatal(err, conf())
	}
	if err := set(&config.SSH{Enabled: true, Port: 2222, Keys: []config.SSHKey{key}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p.sshKeys() + "/ubuntu")
	if !strings.Contains(conf(), "Port 2222\n") || !strings.Contains(conf(), "PasswordAuthentication no\n") || string(b) != key.Key+" Laptop\n" || !called("reset-failed") || !r.has("tcp dport { 2222, 8443 }") || r.has("dport 22 ") {
		t.Error(conf(), string(b), r.calls)
	}
	// A server that refuses the settings keeps the ones it had.
	was := conf()
	r.fail = "systemd-run --quiet --wait --collect --pipe --expand-environment=no /bin/sh -c " + sshTest[:20]
	if err := set(&config.SSH{Enabled: true, Port: 2223, Password: true}); err == nil || conf() != was {
		t.Error(err, conf())
	}
	if err := set(&config.SSH{Port: 2222}); err != nil || !called("disable -q --now ssh.socket") || r.has("2222") || !r.has("tcp dport { 8443 }") {
		t.Error(err, r.calls)
	}
	if err := set(nil); err != nil || conf() != "" || !called("enable -q ") || !r.has("tcp dport { 22, 8443 }") {
		t.Error(err, r.calls)
	}
	if _, err := os.Stat(p.sshKeys()); err == nil {
		t.Error("keys were left behind")
	}
}
