package engine

import (
	"aisense/internal/compile"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"aisense/internal/snapshot"
)

// What a power cut leaves behind: nothing, zeros, half a file, or no file.
var damages = map[string]func(path string, b []byte){
	"empty":   func(p string, b []byte) { os.WriteFile(p, nil, 0o600) },
	"zeros":   func(p string, b []byte) { os.WriteFile(p, make([]byte, len(b)), 0o600) },
	"half":    func(p string, b []byte) { os.WriteFile(p, b[:len(b)/2], 0o600) },
	"missing": func(p string, b []byte) { os.Remove(p) },
}

func TestDamagedConfigIsRestored(t *testing.T) {
	for name, damage := range damages {
		for _, newestDamaged := range []bool{false, true} {
			e, r, p := start(t)
			addRule(t, e)
			if e.Apply() != nil || e.Confirm() != nil {
				t.Fatal("setup")
			}
			e.Backup()
			good, _ := os.ReadFile(p.Config)
			damage(p.Config, good)
			if newestDamaged { // the copy written last was hit as well
				f := filepath.Join(p.history(), e.snaps.List()[0]+".json")
				b, _ := os.ReadFile(f)
				b[len(b)/2] ^= 1
				os.WriteFile(f, b, 0o600)
			}
			if err := Repair(p); err != nil {
				t.Fatal(name, err)
			}
			n, err := New(p, r.run, nil, nil)
			if err != nil {
				t.Fatalf("%s: AiSense does not start: %v", name, err)
			}
			if err := n.Start(); err != nil {
				t.Fatal(name, err)
			}
			now, _ := os.ReadFile(p.Config)
			if !newestDamaged && string(now) != string(good) {
				t.Errorf("%s: not the newest configuration", name)
			}
			if newestDamaged && strings.Contains(string(now), "new1") {
				t.Errorf("%s: a damaged copy was used", name)
			}
			if l := n.Snapshot().Audit.Incidents; len(l) != 1 || !l[0].Fixed || !strings.Contains(l[0].What, "automatic copy") {
				t.Errorf("%s: the admin is not told: %+v", name, l)
			}
			if err := Repair(p); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(p.repairs()); err == nil {
				t.Errorf("%s: a good file was repaired again", name)
			}
		}
	}
}

func TestOtherFilesAreProtected(t *testing.T) {
	e, _, p := start(t)
	users := filepath.Join(filepath.Dir(p.Config), "users.json")
	os.WriteFile(users, []byte(`[{"name":"hoa"}]`), 0o600)
	e.Backup()
	n := len(e.Copies())
	if c := e.Copies()[0]; strings.Join(c.Changes, ",") != "Users" || !c.Current {
		t.Errorf("%+v", c)
	}
	e.Backup()
	if len(e.Copies()) != n {
		t.Error("a copy was made although nothing changed")
	}
	os.WriteFile(users, []byte(`[{"na`), 0o600)
	e.Backup()
	if len(e.Copies()) != n {
		t.Error("a damaged file was copied")
	}
	if err := Repair(p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(users); string(b) != `[{"name":"hoa"}]` {
		t.Errorf("users not restored: %s", b)
	}
	if b, _ := os.ReadFile(users + ".damaged"); string(b) != `[{"na` {
		t.Error("the damaged file was not kept")
	}
	os.WriteFile(filepath.Join(p.State, "plugins.json"), []byte("{}"), 0o600)
	if ok, _ := e.Backup(); ok {
		t.Error("plugins are not part of the automatic copies")
	}
	// Damaged with no copy: moved away, so that AiSense starts.
	plugins := filepath.Join(p.State, "plugins.json")
	os.WriteFile(plugins, []byte{0, 0}, 0o600)
	Repair(p)
	if _, err := os.Stat(plugins); err == nil {
		t.Error("an unusable optional file is still in the way")
	}
	// Damage while running is repaired from memory.
	e.kernel, e.loaded = &fakeKernel{}, "x"
	os.WriteFile(p.Config, nil, 0o600)
	e.Audit()
	if b, _ := os.ReadFile(p.Config); checkConfig(b) != nil {
		t.Error("the configuration was not rewritten")
	}
}

func TestBootNeverStartsOpen(t *testing.T) {
	_, r, p := start(t)
	good, _ := os.ReadFile(p.Ruleset())
	for name, damage := range damages {
		damage(p.Ruleset(), good)
		if err := Boot(p, r.run); err != nil {
			t.Fatal(name, err)
		}
		if b, _ := os.ReadFile(p.Ruleset()); string(b) != string(good) {
			t.Errorf("%s: rule file not restored", name)
		}
	}
	// The file looks right but does not load: use a copy.
	r.loaded, r.fail = "", "nft -f /"
	if err := Boot(p, r.run); err != nil || r.loaded != string(good) {
		t.Errorf("copy not used: %v", err)
	}
	// Nothing left at all.
	os.Remove(p.Ruleset())
	os.RemoveAll(p.history())
	r.loaded, r.fail = "", "nft -f /"
	if err := Boot(p, r.run); err != nil || !strings.Contains(r.loaded, "policy drop") || !strings.Contains(r.loaded, "8443") {
		t.Errorf("no lockdown: %v %s", err, r.loaded)
	}
}

func TestClockGoesBack(t *testing.T) {
	d := t.TempDir()
	f := filepath.Join(d, "a")
	s := &snapshot.Store{Dir: filepath.Join(d, "copies"), Keep: 50, Files: []snapshot.File{{Name: "a", Path: f, Mode: 0o600, Check: func([]byte) error { return nil }}}}
	os.MkdirAll(s.Dir, 0o700)
	os.WriteFile(filepath.Join(s.Dir, "20991231-235959.000.json"), []byte(`{"format":1}`), 0o600)
	for i := range 60 {
		os.WriteFile(f, []byte{byte(i)}, 0o600)
		if ok, err := s.Take(); !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
	l := s.List()
	if c, err := s.Get(l[0]); len(l) != 50 || err != nil || c["a"][0] != 59 {
		t.Errorf("%d copies, newest %v %v", len(l), c, err)
	}
}

type fakeKernel struct{ bans []Ban }

func (*fakeKernel) Table() (string, error)    { return "", nil }
func (*fakeKernel) Tables() ([]string, error) { return nil, nil }
func (k *fakeKernel) Bans() ([]Ban, error)    { return slices.Clone(k.bans), nil }

func TestBackupInterval(t *testing.T) {
	e, _, _ := start(t)
	change := func(name string) {
		t.Helper()
		s := e.Snapshot()
		c := s.Draft.Clone()
		c.Hostname = name
		if err := errors.Join(e.SetDraft(c, s.Rev), e.Apply(), e.Confirm()); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"a", "b", "c"} {
		change(n)
		e.BackupIfDue()
	}
	if n := len(e.Copies()); n != 1 {
		t.Fatalf("%d copies before the interval passed", n)
	}
	late := func() { e.checked = e.checked.Add(-31 * time.Minute); e.BackupIfDue() }
	late()
	late() // nothing changed since
	if c := e.Copies(); len(c) != 2 || !c[0].Current {
		t.Fatalf("three changes should make one copy: %+v", c)
	}
	s := e.Snapshot()
	c := s.Draft.Clone()
	c.AutoBackup.Disabled = true
	if err := errors.Join(e.SetDraft(c, s.Rev), e.Apply(), e.Confirm()); err != nil {
		t.Fatal(err)
	}
	if late(); len(e.Copies()) != 2 || !e.NextBackup().IsZero() {
		t.Error("turned off, but a copy was made")
	}
	if ok, err := e.Backup(); !ok || err != nil {
		t.Error("backing up by hand must still work", err)
	}
	c = c.Clone()
	if c.AutoBackup.Minutes = 1; c.Validate() == nil {
		t.Error("1 minute accepted")
	}
}

func TestDetectorNeverShortensABlock(t *testing.T) {
	e, _, _ := start(t)
	week := time.Now().Add(7 * 24 * time.Hour)
	k := &fakeKernel{[]Ban{{IP: "203.0.113.9", Set: compile.BanHand, Until: week}, {IP: "2001:db8:1:2::", Net: true, Set: compile.BanScan, Until: week}}}
	e.kernel = k
	var ran []string
	e.run = func(input, name string, args ...string) error {
		ran = append(ran, input+strings.Join(args, " "))
		return nil
	}
	added := func(ip string) bool {
		t.Helper()
		ran = nil
		if err := e.BlockOutside(ip, time.Hour); err != nil {
			t.Fatal(ip, err)
		}
		return strings.Contains(strings.Join(ran, "\n"), compile.BanFound)
	}
	for _, ip := range []string{"203.0.113.9", "2001:db8:1:2::77"} {
		if added(ip) || len(ran) != 0 {
			t.Error(ip, "was blocked for longer already, but was touched", ran)
		}
	}
	if !added("203.0.113.10") {
		t.Error("an address not blocked yet must be")
	}
	k.bans[0].Until = time.Now().Add(time.Minute)
	if !added("203.0.113.9") {
		t.Error("a block about to end must be made longer")
	}
}
