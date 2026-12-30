package config

import (
	"crypto/rand"
	"crypto/rsa"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

const edKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl"

func rsaKey(t *testing.T, bits int) string {
	t.Setenv("GODEBUG", "rsa1024min=0")
	k, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		t.Fatal(err)
	}
	p, err := ssh.NewPublicKey(&k.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return string(ssh.MarshalAuthorizedKey(p))
}

func TestParseSSHKey(t *testing.T) {
	for _, s := range []string{edKey, "  " + edKey + " me@laptop \n", edKey + ` command="x"`} {
		if k, err := ParseSSHKey(s); err != nil || k != edKey {
			t.Errorf("%q: %q %v", s, k, err)
		}
	}
	if _, err := ParseSSHKey(rsaKey(t, 2048)); err != nil {
		t.Error(err)
	}
	for s, want := range map[string]string{
		"":                                    "not an SSH public key",
		"hello":                               "not an SSH public key",
		`command="rm -rf /" ` + edKey:         "options",
		edKey + "\n" + edKey:                  "single line",
		"-----BEGIN OPENSSH PRIVATE KEY-----": "private key",
		rsaKey(t, 1024):                       "1024 bits",
	} {
		if _, err := ParseSSHKey(s); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, not %q", s, err, want)
		}
	}
}

func TestSSHConfig(t *testing.T) {
	base := Default([]Interface{{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"}, {ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	if base.SSH != nil || base.SSHPort() != 22 {
		t.Fatal("SSH is touched without being asked")
	}
	k := SSHKey{ID: "a", Name: "Laptop", Account: "ubuntu", Key: edKey + " x@y"}
	try := func(s SSH) error { c := base.Clone(); c.SSH = &s; return c.Validate() }
	if err := try(SSH{Enabled: true, Keys: []SSHKey{k}}); err != nil {
		t.Error(err)
	}
	with := func(f func(*SSHKey)) SSH { n := k; f(&n); return SSH{Enabled: true, Keys: []SSHKey{n}} }
	twice := k
	twice.ID = "b"
	for i, s := range []SSH{{Enabled: true, Port: base.Web.Port}, {Enabled: true, Port: 70000}, {Enabled: true, Port: 53}, {Keys: []SSHKey{k, twice}},
		with(func(k *SSHKey) { k.Account = "root" }), with(func(k *SSHKey) { k.Account = "../x" }), with(func(k *SSHKey) { k.Name = "a\nssh-rsa x" }), with(func(k *SSHKey) { k.Name = " " }), with(func(k *SSHKey) { k.Key = "x" })} {
		if try(s) == nil {
			t.Errorf("case %d accepted", i)
		}
	}
	c := base.Clone()
	if c.SSH = (&SSH{Enabled: false, Port: 2222}); c.SSHPort() != 0 {
		t.Error("off, but its port is open")
	}
	if c.SSH.Enabled = true; c.SSHPort() != 2222 {
		t.Error("other port")
	}
}
