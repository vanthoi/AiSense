package engine

import (
	"os"
	"path/filepath"
	"testing"

	"aisense/internal/config"
)

func TestStates(t *testing.T) {
	d := t.TempDir()
	old, oldHash := conntrackMax, conntrackHash
	defer func() { conntrackMax, conntrackHash = old, oldHash }()
	conntrackMax, conntrackHash = filepath.Join(d, "max"), filepath.Join(d, "hash")
	os.WriteFile(conntrackMax, []byte("262144\n"), 0o644)
	oldMem := memTotal
	defer func() { memTotal = oldMem }()
	memTotal = func() uint64 { return 8 << 30 }
	e := &Engine{paths: Paths{State: d}}
	read := func() string { b, _ := os.ReadFile(conntrackMax); return string(b) }
	e.states(&config.Config{})
	if read() != "1000000" {
		t.Error("8 GB:", read())
	}
	e.states(&config.Config{MaxStates: 2000000})
	e.states(&config.Config{MaxStates: 500000})
	if read() != "500000" {
		t.Error(read())
	}
	e.states(&config.Config{})
	if read() != "1000000" {
		t.Error("not back:", read())
	}
}
