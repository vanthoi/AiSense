package engine

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/secret"
)

// leaks lists files under dir that contain the password.
func leaks(dir string) (out []string) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			b, _ := os.ReadFile(p)
			var c struct{ Files map[string][]byte } // an automatic copy
			json.Unmarshal(b, &c)
			for _, f := range c.Files {
				b = append(b, f...)
			}
			if strings.Contains(string(b), "PPPSECRET") {
				out = append(out, p)
			}
		}
		return nil
	})
	return
}

func TestPasswordIsEncryptedOnDisk(t *testing.T) {
	defer secret.Use(nil)
	e, r, p := start(t)
	do := func(f func() error) {
		t.Helper()
		if err := f(); err != nil {
			t.Fatal(err)
		}
	}
	edit := func(f func(*config.Config)) {
		t.Helper()
		s := e.Snapshot()
		c := s.Draft.Clone()
		f(c)
		do(func() error { return e.SetDraft(c, s.Rev) })
	}
	// An installation from before encryption: readable in several files.
	edit(func(c *config.Config) {
		w := c.Iface("wan")
		w.Mode, w.PPPoE = "pppoe", config.PPPoE{User: "u", Password: "PPPSECRET"}
	})
	do(e.Apply)
	do(e.Confirm)
	e.Backup()
	edit(func(c *config.Config) { c.Hostname = "other" })
	do(e.Apply)
	do(e.Confirm)
	if len(leaks(p.State)) < 4 { // config, draft, history, peer
		t.Fatalf("test setup: %q", leaks(p.State))
	}
	// The next start encrypts all of them without touching the connection.
	secret.Use(bytes.Repeat([]byte{1}, 32))
	r.calls = nil
	n, err := New(p, r.run, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	do(n.Start)
	if l := leaks(p.State); len(l) > 0 {
		t.Errorf("still readable: %q", l)
	}
	if strings.Contains(strings.Join(r.calls, "|"), "aisense-pppoe") {
		t.Errorf("PPPoE was restarted: %q", r.calls)
	}
	if n.Audit(); len(n.Snapshot().Audit.Incidents) > 0 {
		t.Error("own change reported as tampering")
	}
	e = n
	if c, err := e.Confirmed(); err != nil || c.Iface("wan").PPPoE.Password != "PPPSECRET" {
		t.Error("password lost", err)
	}
	do(func() error { return e.LoadHistory(e.Copies()[0].Name) })
	do(e.Apply)
	do(e.Confirm)
	if l := leaks(p.State); len(l) > 0 {
		t.Errorf("readable after a change: %q", l)
	}
	// The files moved to a machine with another key: runs, and says what to do.
	secret.Use(bytes.Repeat([]byte{2}, 32))
	if e, err = New(p, r.run, nil, nil); err != nil {
		t.Fatal(err)
	}
	if w := strings.Join(e.Snapshot().Warnings, "|"); !strings.Contains(w, "Enter it again") {
		t.Errorf("no warning: %s", w)
	}
	if _, err := e.Confirmed(); err == nil {
		t.Error("a backup without the password was made")
	}
	edit(func(c *config.Config) { c.Iface("wan").PPPoE.Password = "PPPSECRET" })
	do(e.Apply)
	do(e.Confirm)
	if _, err := e.Confirmed(); err != nil || len(leaks(p.State)) > 0 {
		t.Error("entering it again did not help", err)
	}
}
