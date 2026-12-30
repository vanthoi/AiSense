package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecordKeepsOneOldFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log", "logins.log")
	long := strings.Repeat("x", recordMost)
	for _, l := range []string{"first", long, "after"} {
		if err := appendSynced(path, l); err != nil {
			t.Fatal(err)
		}
	}
	now, _ := os.ReadFile(path)
	old, _ := os.ReadFile(path + ".1")
	if string(now) != "after\n" || !strings.HasPrefix(string(old), "first\n") {
		t.Error(len(now), len(old))
	}
}

func TestOwnCheck(t *testing.T) {
	for line, own := range map[string]bool{
		"2026-12-30T18:00:00+00:00 fw sshd-session[9]: Connection closed by 127.0.0.1 port 5 [preauth]":          true,
		"2026-12-30T18:00:00+00:00 fw sshd-session[9]: Connection closed by ::1 port 5 [preauth]":                true,
		"2026-12-30T18:00:00+00:00 fw sshd-session[9]: Connection closed by 192.168.1.9 port 5 [preauth]":        false,
		"2026-12-30T18:00:00+00:00 fw sshd-session[9]: Accepted publickey for u from 127.0.0.1 port 5 ssh2":      false,
		"2026-12-30T18:00:00+00:00 fw sshd-session[9]: Connection closed by 127.0.0.1 port 5 [preauth] and more": false,
	} {
		if ownCheck.MatchString(line) != own {
			t.Error(line)
		}
	}
}
