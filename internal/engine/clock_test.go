package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestClock(t *testing.T) {
	d := t.TempDir()
	var ran []string
	e := &Engine{run: func(_ string, name string, args ...string) error {
		ran = append(ran, name+" "+strings.Join(args, " "))
		return nil
	}}
	e.paths.Chrony, e.paths.Localtime = d, filepath.Join(d, "localtime")
	os.Mkdir(filepath.Join(d, "conf.d"), 0o755)
	os.Mkdir(filepath.Join(d, "sources.d"), 0o755)
	theirs := filepath.Join(d, ubuntuSources)
	os.WriteFile(theirs, []byte("pool a\n"), 0o644)
	os.Symlink("/usr/share/zoneinfo/Etc/UTC", e.paths.Localtime)
	step := func(c *config.Config, want ...string) {
		t.Helper()
		ran = nil
		if err := e.clock(c, nil); err != nil {
			t.Fatal(err)
		}
		if strings.Join(ran, ";") != strings.Join(want, ";") {
			t.Errorf("ran %q, want %q", ran, want)
		}
	}
	c := config.Default(nil)
	step(c) // nothing asked for: nothing touched
	c.Time = config.Time{Zone: "Asia/Ho_Chi_Minh", Servers: []string{"vn.pool.ntp.org", "192.0.2.1"}}
	step(c, "timedatectl set-timezone Asia/Ho_Chi_Minh", "chronyc -u root reload sources")
	b, _ := os.ReadFile(filepath.Join(d, "sources.d", "aisense.sources"))
	if _, err := os.Stat(theirs); err == nil || !strings.Contains(string(b), "pool vn.pool.ntp.org iburst\nserver 192.0.2.1 iburst\n") {
		t.Error("servers:", string(b), err)
	}
	c.Time = config.Time{Serve: true}
	step(c, "systemctl restart chrony")
	if _, err := os.Stat(theirs); err != nil {
		t.Error("Ubuntu's servers are not back:", err)
	}
	got := parseSources("^,*,ntp.example,2,6,377,12,0.000012,0.000015,0.01\n^,?,dead.example,0,6,0,-,0,0,0\n")
	if len(got) != 2 || !got[0].Used || !got[0].Reached || got[1].Used || got[1].Reached {
		t.Error(got)
	}
}
