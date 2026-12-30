package deps

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A program that is run but not listed would only fail on a user's machine.
func TestEveryCommandIsListed(t *testing.T) {
	re := regexp.MustCompile(`(?:exec\.Command\(|exec\.CommandContext\(ctx, |command\(|e\.run\([^,]*, )"([a-z-]+)"`)
	found := 0
	for _, dir := range []string{"../../internal", "../../cmd"} {
		filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			b, _ := os.ReadFile(p)
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				found++
				if m[1] != "stty" && !slices.ContainsFunc(append(optional, needs...), func(n need) bool { return n.what == m[1] }) {
					t.Errorf("%s runs %q, which is not in needs", p, m[1])
				}
			}
			return nil
		})
	}
	if found < 10 {
		t.Fatalf("only %d calls found; the pattern no longer matches", found)
	}
}

func TestOutdated(t *testing.T) {
	v := map[string]string{"nftables": "1.0.9-1build1", "dnsmasq": "2.92-1ubuntu0.5", "systemd": "259.5-0ubuntu3", "netplan.io": "1.10-1", "iproute2": ""}
	got := outdated(func(p string) string { return v[p] })
	if len(got) != 1 || got[0].Package != "nftables" || !strings.Contains(got[0].What, "1.1.6 or newer, not 1.0.9") {
		t.Errorf("%v", got)
	}
	if present("hi 1.0-1", nil) != "1.0-1" || present("ii 1.0-1", nil) != "1.0-1" || present("rc 1.0-1", nil) != "" {
		t.Error("state of a package")
	}
	for p := range minimum {
		if !slices.Contains(Packages(), p) {
			t.Errorf("%s is not a package AiSense needs", p)
		}
	}
}
