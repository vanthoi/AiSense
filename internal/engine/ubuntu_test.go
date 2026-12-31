package engine

import (
	"os"
	"path/filepath"
	"testing"

	"aisense/internal/config"
)

func TestUbuntuAuto(t *testing.T) {
	path := filepath.Join(t.TempDir(), "52aisense-unattended")
	e := &Engine{paths: Paths{AptAuto: path}}
	e.ubuntuAuto(&config.Config{})
	if _, err := os.Stat(path); err == nil {
		t.Fatal("written although not asked for")
	}
	e.ubuntuAuto(&config.Config{UbuntuAll: true})
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o644 { // apt is run by other users too
		t.Fatalf("mode %v", st.Mode().Perm())
	}
	e.ubuntuAuto(&config.Config{})
	if _, err := os.Stat(path); err == nil {
		t.Fatal("not removed")
	}
}
