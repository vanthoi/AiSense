package web

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLogSize(t *testing.T) {
	d := t.TempDir()
	os.Mkdir(filepath.Join(d, "journal"), 0o755)
	os.WriteFile(filepath.Join(d, "journal", "system.journal"), make([]byte, 1<<20), 0o644)
	os.WriteFile(filepath.Join(d, "syslog"), make([]byte, 64<<10), 0o644)
	all, rest := diskUse(d, ""), diskUse(d, filepath.Join(d, "journal"))
	if all < 1<<20+64<<10 || rest < 64<<10 || rest >= 1<<20 {
		t.Error(all, rest)
	}
	if diskUse(filepath.Join(d, "nothing"), "") != 0 {
		t.Error("a missing folder has a size")
	}
	if journalLimit(18<<30) != 18<<30/10 || journalLimit(1<<40) != 4<<30 {
		t.Error("limit")
	}
}
