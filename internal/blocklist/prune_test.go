package blocklist

import (
	"os"
	"path/filepath"
	"testing"

	"aisense/internal/config"
)

func TestPrune(t *testing.T) {
	s := New(t.TempDir())
	for _, f := range []string{"kept.json", "kept.list", "gone.json", "gone.list", "other.txt"} {
		if err := os.WriteFile(filepath.Join(s.Dir, f), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s.Prune([]config.BlockList{{ID: "kept"}})
	for f, want := range map[string]bool{"kept.json": true, "kept.list": true, "gone.json": false, "gone.list": false, "other.txt": true} {
		if _, err := os.Stat(filepath.Join(s.Dir, f)); (err == nil) != want {
			t.Errorf("%s: there %v, want %v", f, err == nil, want)
		}
	}
}
