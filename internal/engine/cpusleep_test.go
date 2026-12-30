package engine

import (
	"os"
	"path/filepath"
	"testing"

	"aisense/internal/config"
)

func TestCPUSleep(t *testing.T) {
	old := cpuDir
	cpuDir = t.TempDir()
	defer func() { cpuDir = old }()
	state := func(n, us string) string {
		d := filepath.Join(cpuDir, "cpu0", "cpuidle", n)
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, "latency"), []byte(us+"\n"), 0o644)
		os.WriteFile(filepath.Join(d, "disable"), []byte("0"), 0o644)
		return filepath.Join(d, "disable")
	}
	light, deep := state("state1", "2"), state("state2", "195")
	read := func(f string) string { b, _ := os.ReadFile(f); return string(b) }
	e := &Engine{}
	on, off := &config.Config{NoCPUSleep: true}, &config.Config{}
	e.cpuSleep(on, nil)
	if read(deep) != "1" || read(light) != "0" {
		t.Error("only the deep state is to be switched off", read(light), read(deep))
	}
	e.cpuSleep(off, on)
	if read(deep) != "0" {
		t.Error("switched off again, the state is not given back")
	}
}
