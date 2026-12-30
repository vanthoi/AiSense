package engine

import (
	"os"
	"strconv"
	"strings"

	"aisense/internal/config"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

// Variables so that tests need not touch the running kernel.
var (
	conntrackMax  = "/proc/sys/net/netfilter/nf_conntrack_max"
	conntrackHash = "/sys/module/nf_conntrack/parameters/hashsize"
	memTotal      = sysinfo.MemTotal
)

// states sets how many connections can be open at once: the number asked for,
// or else one that suits the memory of this machine.
func (e *Engine) states(c *config.Config) {
	want := c.MaxStates
	if want == 0 {
		if want = sysinfo.AutoStates(memTotal()); want == 0 {
			return // memory unknown: leave what the system chose
		}
	}
	have, err := os.ReadFile(conntrackMax)
	if err != nil {
		trace.Warnf("the size of the connection table: %v", err)
		return
	}
	if now, _ := strconv.Atoi(strings.TrimSpace(string(have))); now == want {
		return
	}
	// As many buckets as entries keeps looking a connection up quick. A failure
	// here only costs speed.
	if err := os.WriteFile(conntrackHash, []byte(strconv.Itoa(want)), 0o644); err != nil {
		trace.Warnf("the size of the connection table: %v", err)
	}
	if err := os.WriteFile(conntrackMax, []byte(strconv.Itoa(want)), 0o644); err != nil {
		trace.Warnf("the size of the connection table: %v", err)
	}
}
