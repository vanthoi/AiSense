package dnslog

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// What is in memory is saved, survives the loss of memory, and does not pile up.
func TestSaveRestore(t *testing.T) {
	dir := t.TempDir()
	k := &Keeper{filepath.Join(dir, "live"), filepath.Join(dir, "saved")}
	os.MkdirAll(k.Live, 0o755)
	old := time.Now().Add(-time.Hour)
	for name, body := range map[string]string{"system.journal": "new lines", "system@a.journal": "old lines"} {
		os.WriteFile(filepath.Join(k.Live, name), []byte(body), 0o640)
	}
	os.Chtimes(filepath.Join(k.Live, "system@a.journal"), old, old)
	for round := range 3 {
		if err := k.Save(); err != nil {
			t.Fatal(err)
		}
		os.RemoveAll(k.Live) // the machine starts again
		if err := k.Save(); err != nil || len(files(filepath.Join(k.Saved, "*"))) != 2+round {
			t.Fatal("an empty memory replaced the copy, or it was lost", err, files(filepath.Join(k.Saved, "*")))
		}
		if err := k.Restore(); err != nil {
			t.Fatal(err)
		}
		if err := k.Restore(); err != nil { // and AiSense alone starts again
			t.Fatal(err)
		}
		got := files(filepath.Join(k.Live, "*.journal"))
		if len(got) != 2+round {
			t.Fatal(got)
		}
		if b, _ := os.ReadFile(got[len(got)-1].path); string(b) != "old lines" {
			t.Fatalf("%q", b)
		}
		os.WriteFile(filepath.Join(k.Live, "system.journal"), []byte("new lines"), 0o640)
	}
}

// No more than the cap goes to disk, the newest first.
func TestCap(t *testing.T) {
	dir := t.TempDir()
	k := &Keeper{filepath.Join(dir, "live"), filepath.Join(dir, "saved")}
	os.MkdirAll(k.Live, 0o755)
	for i, name := range []string{"a.journal", "b.journal", "c.journal"} {
		p := filepath.Join(k.Live, name)
		os.WriteFile(p, make([]byte, 20<<20), 0o640)
		at := time.Now().Add(time.Duration(i-5) * time.Hour)
		os.Chtimes(p, at, at)
	}
	if err := k.Save(); err != nil {
		t.Fatal(err)
	}
	if got := files(filepath.Join(k.Saved, "*")); len(got) != 1 {
		t.Fatal(got)
	}
}
