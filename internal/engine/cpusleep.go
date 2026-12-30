package engine

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"aisense/internal/config"
	"aisense/internal/trace"
)

var cpuDir = "/sys/devices/system/cpu"

// cpuSleep keeps the processor out of its deep sleep states when asked to, and
// lets it have them again when that is switched off. A state that takes longer
// than 10 microseconds to wake from is a deep one.
func (e *Engine) cpuSleep(c, prev *config.Config) {
	off := "1"
	if !c.NoCPUSleep {
		if prev == nil || !prev.NoCPUSleep {
			return // the system's own choice is left alone
		}
		off = "0"
	}
	states, _ := filepath.Glob(filepath.Join(cpuDir, "cpu[0-9]*", "cpuidle", "state[0-9]*"))
	for _, s := range states {
		b, _ := os.ReadFile(filepath.Join(s, "latency"))
		if us, err := strconv.Atoi(strings.TrimSpace(string(b))); err != nil || us <= 10 {
			continue
		}
		if err := os.WriteFile(filepath.Join(s, "disable"), []byte(off), 0o644); err != nil {
			trace.Errorf("processor sleep: %v", err)
			return
		}
	}
}
