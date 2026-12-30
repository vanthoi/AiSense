package sshd

import (
	"testing"

	"golang.org/x/crypto/ssh"

	"aisense/internal/config"
)

func TestState(t *testing.T) {
	s := State{Accounts: accounts("root:x:0:0:root:/root:/bin/bash\nsshd:x:105:1:::/usr/sbin/nologin\nubuntu:x:1000:1000:Ubuntu:/home/ubuntu:/bin/bash\naisense-web:x:1002:1::/x:/usr/sbin/nologin\nhoa:x:1001:1001::/home/hoa:/bin/sh\nnobody:x:65534:65534:nobody:/nonexistent:/bin/sh\n")}
	if len(s.Accounts) != 2 || s.Accounts[1].Home != "/home/hoa" {
		t.Fatal(s.Accounts)
	}
	_, public, err := NewKey("x")
	if err != nil {
		t.Fatal(err)
	}
	k := "key 1 " + public
	// A comment that is not a key does not count; one with options is shown.
	s.parse("port 2222\nport 22\npasswordauthentication yes\nrunning\nkey 0 rubbish\n" + k + " laptop\n" + k + "\nkey 1 command=\"/bin/sh\" " + public + " hidden\n")
	if s.Port != 2222 || !s.Password || !s.Running || s.Accounts[0].Keys != 0 || len(s.Accounts[1].Found) != 2 || s.Accounts[1].Found[0].Name != "laptop" || s.Accounts[1].Found[0].Key != public || !s.Accounts[1].Found[1].Options {
		t.Error(s)
	}
	s.Accounts[1].Keys = 0
	if s.Usable(nil, false) != 0 || s.Usable([]string{"gone"}, false) != 0 || s.Usable([]string{"ubuntu"}, false) != 1 {
		t.Error("usable keys")
	}
	s.Accounts[1].Keys = 2
	if s.Usable(nil, false) != 2 || s.Usable(nil, true) != 0 {
		t.Error("keys outside the list still counted")
	}
}

func TestNewKey(t *testing.T) {
	private, public, err := NewKey("Laptop")
	if err != nil {
		t.Fatal(err)
	}
	k, err := ssh.ParsePrivateKey([]byte(private))
	if err != nil {
		t.Fatal(err)
	}
	p, err := config.ParseSSHKey(public)
	if err != nil || p+"\n" != string(ssh.MarshalAuthorizedKey(k.PublicKey())) {
		t.Error("the halves do not match", err)
	}
}
