package users

import (
	"path/filepath"
	"testing"

	"aisense/internal/secret"
)

// The password kept for PPPoE is sealed on disk, readable in a backup, and
// sealed again under the key of the machine that restores it.
func TestPPPoEPasswordThroughABackup(t *testing.T) {
	key := func(b byte) []byte { k := make([]byte, 32); k[0] = b; return k }
	defer secret.Use(nil)
	open := func() *Store {
		s, err := Open(filepath.Join(t.TempDir(), "users.json"), func() string { return "admin" })
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	secret.Use(key(1))
	old := open()
	if err := old.Add(User{Name: "ann", Enabled: true, Access: []string{PPPoE, Portal}, PPPoEIP: "10.64.0.9"}, "ann-secret-pass"); err != nil {
		t.Fatal(err)
	}
	if u, _ := old.Get("ann"); !secret.Sealed(u.PPPoEPass) {
		t.Fatal("not sealed:", u.PPPoEPass)
	}
	// Changing something else keeps it.
	if err := old.Update(User{Name: "ann", Enabled: true, Access: []string{PPPoE, Portal}}, ""); err != nil {
		t.Fatal(err)
	}
	saved, err := old.Export()
	if err != nil || len(saved) != 1 || saved[0].PPPoEPass != "ann-secret-pass" {
		t.Fatal(saved, err)
	}

	secret.Use(key(2)) // another machine
	new := open()
	if _, err := new.Restore(saved); err != nil {
		t.Fatal(err)
	}
	u, _ := new.Get("ann")
	if got, err := secret.Open(PPPoEPurpose, u.PPPoEPass); err != nil || got != "ann-secret-pass" || !secret.Sealed(u.PPPoEPass) {
		t.Error("after restoring:", got, err)
	}
	if !new.Check("ann", "ann-secret-pass", Portal) {
		t.Error("the captive portal no longer knows the password")
	}
	// Taking the right away forgets the password kept for it.
	if err := new.Update(User{Name: "ann", Enabled: true, Access: []string{Portal}}, ""); err != nil {
		t.Fatal(err)
	}
	if u, _ := new.Get("ann"); u.PPPoEPass != "" {
		t.Error("kept:", u.PPPoEPass)
	}
}
