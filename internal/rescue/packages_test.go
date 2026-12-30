package rescue

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPackages(t *testing.T) {
	now := map[string]string{"nftables": "1", "libnft": "1"}
	broken := map[string]bool{"2": true}
	online := true
	cand := "1"
	var ran, notes []string
	p := &Packages{Dir: t.TempDir(), Installed: func([]string) map[string]string {
		return map[string]string{"nftables": now["nftables"], "libnft": now["libnft"]}
	},
		Candidate: func(string) string { return cand }, Note: func(w, d string, err error) { notes = append(notes, w) }}
	p.Groups = []group{{"nftables", []string{"nftables", "libnft"}, func() error {
		if broken[now["libnft"]] {
			return errors.New("symbol lookup error")
		}
		return nil
	}, nil}}
	p.Run = func(_ time.Duration, _, _ string, args ...string) error {
		s := strings.Join(args, " ")
		ran = append(ran, s)
		switch {
		case strings.Contains(s, " download "):
			if !online {
				return errors.New("offline")
			}
			dir := args[slices.IndexFunc(args, func(s string) bool { return strings.HasPrefix(s, "--working-directory=") })][20:]
			for _, a := range args {
				if k, v, ok := strings.Cut(a, "="); ok && now[k] == v {
					os.WriteFile(filepath.Join(dir, k+"_"+v+"_amd64.deb"), nil, 0o644)
				}
			}
		case strings.Contains(s, "--only-upgrade"):
			now["libnft"] = cand
		case strings.Contains(s, " --install "):
			for k := range now {
				if i := strings.Index(s, "/"+k+"_"); i >= 0 {
					now[k] = s[i+len(k)+2 : i+len(k)+3]
				}
			}
		}
		return nil
	}
	has := func(s string) bool {
		return slices.ContainsFunc(ran, func(x string) bool { return strings.Contains(x, s) })
	}
	p.Check()
	if len(p.files(p.Groups[0])) != 2 || len(notes) != 0 {
		t.Fatal(ran, notes)
	}
	ran = nil
	if p.Check(); len(ran) != 0 {
		t.Error("nothing changed:", ran)
	}
	// An update breaks one of them, and there is no Internet.
	now["libnft"], cand, online = "2", "2", false
	p.Check()
	if now["libnft"] != "1" || !has("apt-mark hold libnft") || has("hold libnft nftables") || len(notes) != 1 {
		t.Errorf("%v %q %q", now, ran, notes)
	}
	if w := p.Warnings(); len(w) != 1 || !strings.Contains(w[0], "libnft 2 does not work with AiSense, so libnft 1 stays") {
		t.Error(w)
	}
	// Remembered after a restart; not released while only the broken version is offered.
	p2 := &Packages{Dir: p.Dir, Groups: p.Groups, Run: p.Run, Note: p.Note, Installed: p.Installed, Candidate: p.Candidate}
	ran = nil
	if p2.Check(); len(ran) != 0 || p2.state.Held["libnft"] != "2" {
		t.Error(ran, p2.state)
	}
	cand = "3"
	if len(p2.Warnings()) != 1 {
		t.Error("the pause is not shown after a restart")
	}
	if p2.Check(); len(p2.Warnings()) != 0 || !has("apt-mark unhold libnft") || len(p2.state.Held) != 0 {
		t.Error(ran, p2.state)
	}
	// The fixed version arrives; offline its files cannot be kept, so the old ones stay.
	now["libnft"] = "3"
	p2.Check()
	if len(p2.files(p2.Groups[0])) != 2 || p2.state.Good["libnft"] != "1" {
		t.Error(p2.state)
	}
	online = true
	if p2.Check(); p2.state.Good["libnft"] != "3" {
		t.Error(p2.state)
	}
	// Paused again; then AiSense is updated, first without and then with the cure.
	hold := func() {
		now["libnft"], cand = "2", "2"
		p2.Check()
		if now["libnft"] != "3" || p2.state.Held["libnft"] != "2" {
			t.Fatal(now, p2.state)
		}
	}
	p2.Version = "0.1"
	hold()
	ran = nil
	if p2.Check(); len(ran) != 0 {
		t.Error("tried again without a reason:", ran)
	}
	p2.Version = "0.2"
	if p2.Check(); !has("--only-upgrade install libnft") || now["libnft"] != "3" || p2.state.Held["libnft"] != "2" || p2.state.By != "0.2" {
		t.Error(ran, now, p2.state)
	}
	p2.Version, broken["2"] = "0.3", false
	if p2.Check(); now["libnft"] != "2" || len(p2.state.Held) != 0 || len(p2.Warnings()) != 0 || p2.state.Good["libnft"] != "2" {
		t.Error(now, p2.state, p2.Warnings())
	}
	broken["2"] = true
	// Broken without anything to go back to: said once.
	p3 := &Packages{Dir: t.TempDir(), Groups: p.Groups, Run: p.Run, Note: p.Note, Installed: p.Installed, Candidate: p.Candidate}
	notes = nil
	now["libnft"] = "2"
	p3.Check()
	p3.Check()
	if len(notes) != 1 || !strings.Contains(notes[0], "no earlier version") {
		t.Error(notes)
	}
}

func TestClosed(t *testing.T) {
	Root = t.TempDir()
	defer func() { Root = "/" }()
	for _, f := range forwarding() {
		os.MkdirAll(filepath.Dir(f), 0o755)
		os.WriteFile(f, []byte("1"), 0o644)
	}
	if err := Close(); err != nil || !Closed() {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(forwarding()[0]); string(b) != "0" {
		t.Errorf("%s", b)
	}
	if err := Open(); err != nil || Closed() {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(forwarding()[1]); string(b) != "1" {
		t.Errorf("%s", b)
	}
}
