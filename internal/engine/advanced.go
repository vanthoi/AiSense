package engine

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"aisense/internal/config"
	"aisense/internal/trace"
)

var conntrackDir = "/proc/sys/net/netfilter" // a variable for the tests

// advanced puts into effect what of the advanced settings is not in the rules:
// how long idle connections are remembered, and the module the TFTP proxy needs.
func (e *Engine) advanced(c *config.Config) {
	// The kernel loads the helper that reads TFTP by itself, but not the part
	// that carries it through the NAT. This service may not load modules.
	if len(c.Advanced.TFTP) > 0 {
		if err := e.run("", "systemd-run", "--quiet", "--wait", "--collect", "modprobe", "nf_nat_tftp"); err != nil {
			trace.Errorf("TFTP proxy: %v", err)
		}
	}
	for name, want := range c.Advanced.Timeouts() {
		path := filepath.Join(conntrackDir, "nf_conntrack_"+name)
		have, err := os.ReadFile(path)
		if err != nil || strings.TrimSpace(string(have)) == strconv.Itoa(want) {
			continue
		}
		if err := os.WriteFile(path, []byte(strconv.Itoa(want)), 0o644); err != nil {
			trace.Warnf("the connection timeout %s: %v", name, err)
		}
	}
}
