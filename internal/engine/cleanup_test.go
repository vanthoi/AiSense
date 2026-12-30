package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTidy(t *testing.T) {
	was := diskFull
	defer func() { diskFull = was }()
	used := 50
	diskFull = func(string) int { return used }
	ran := 0
	var aged []string
	d := t.TempDir()
	e := &Engine{paths: Paths{Journald: filepath.Join(d, "conf"), State: d}, run: func(_, name string, args ...string) error {
		if args[len(args)-2] == "/var" && args[len(args)-4] == ageScript {
			aged = append(aged, args[len(args)-1])
			return nil
		}
		ran++
		used = 60
		return nil
	}}
	if e.Tidy(0); ran != 0 {
		t.Fatal("cleaned a disk with room")
	}
	if e.Tidy(0); len(aged) != 1 || aged[0] != "30" {
		t.Fatal("old logs, once a day:", aged)
	}
	e.aged = time.Now().Add(-25 * time.Hour)
	if e.Tidy(7); len(aged) != 2 || aged[1] != "7" {
		t.Fatal("the next day, with the days of the settings:", aged)
	}
	used = 95
	if e.Tidy(0); ran != 1 || len(e.audit.Incidents) != 1 || !e.audit.Incidents[0].Fixed {
		t.Fatal(ran, e.audit.Incidents)
	}
	used = 95
	if e.Tidy(0); ran != 1 {
		t.Fatal("cleaned again at once")
	}
	e.tidied = time.Now().Add(-2 * time.Hour)
	e.run = func(string, string, ...string) error { return nil } // nothing helps
	if e.Tidy(0); e.audit.Incidents[0].Fixed {
		t.Error("still full must say so", e.audit.Incidents[0])
	}
}

// The script itself, on a made-up /var: what is old goes, what is in use stays.
func TestTidyScript(t *testing.T) {
	d := t.TempDir()
	bin := filepath.Join(d, "bin")
	os.Mkdir(bin, 0o755)
	for _, n := range []string{"apt-get", "journalctl"} {
		os.WriteFile(filepath.Join(bin, n), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	}
	keep := []string{"log/syslog", "log/apt/history.log", "log/journal/id/system@1.journal.gz", "lib/aisense/previous/files.tar.gz"}
	gone := []string{"log/syslog.1", "log/syslog.2.gz", "log/apt/history.log.old", "log/suricata/eve.json.1", "crash/a b.crash"}
	for _, f := range append(append([]string{}, keep...), gone...) {
		p := filepath.Join(d, "var", f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	c := exec.Command("/bin/sh", "-c", tidyScript, "tidy", filepath.Join(d, "var"))
	c.Env = []string{"PATH=" + bin + ":" + os.Getenv("PATH")}
	if out, err := c.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "" {
		t.Fatal(err, string(out))
	}
	for _, f := range keep {
		if _, err := os.Stat(filepath.Join(d, "var", f)); err != nil {
			t.Error("removed:", f)
		}
	}
	for _, f := range gone {
		if _, err := os.Stat(filepath.Join(d, "var", f)); err == nil {
			t.Error("kept:", f)
		}
	}
}

func TestAgeScript(t *testing.T) {
	d := t.TempDir()
	old, fresh := filepath.Join(d, "log", "syslog.2.gz"), filepath.Join(d, "log", "syslog.1")
	cur := filepath.Join(d, "log", "syslog")
	os.MkdirAll(filepath.Join(d, "log"), 0o755)
	for _, p := range []string{old, fresh, cur} {
		os.WriteFile(p, []byte("x"), 0o644)
	}
	long := time.Now().Add(-40 * 24 * time.Hour)
	os.Chtimes(old, long, long)
	os.Chtimes(cur, long, long)
	if out, err := exec.Command("/bin/sh", "-c", ageScript, "age", d, "30").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	for p, kept := range map[string]bool{old: false, fresh: true, cur: true} {
		if _, err := os.Stat(p); (err == nil) != kept {
			t.Error(p, "kept:", err == nil)
		}
	}
}
