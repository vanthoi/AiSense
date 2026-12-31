package pppoe

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRevision fails after any change to what the PPPoE services are made of.
func TestRevision(t *testing.T) {
	files := []string{"../../cmd/aisense/pppoe.go"}
	for _, dir := range []string{".", "../authsrv", "../snapshot", "../trace"} {
		l, err := filepath.Glob(dir + "/*.go")
		if err != nil || len(l) == 0 {
			t.Fatal(dir, err)
		}
		files = append(files, l...)
	}
	h := sha256.New()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || filepath.Base(f) == "revision.go" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(h, "%s %d\n", f, len(b))
		h.Write(b)
	}
	if got := fmt.Sprintf("%x", h.Sum(nil))[:12]; got != Revision {
		t.Fatalf("the PPPoE code changed: set Revision in revision.go to %q", got)
	}
}
