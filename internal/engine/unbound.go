package engine

import (
	"os/exec"
	"path/filepath"

	"aisense/internal/compile"
	"aisense/internal/config"
)

// haveUnbound is replaced by tests.
var haveUnbound = func() bool { _, err := exec.LookPath("unbound"); return err == nil }

func (e *Engine) UnboundConfPath() string {
	return filepath.Join(filepath.Dir(e.paths.Config), "unbound.conf")
}

// recursion starts or stops the resolver.
func (e *Engine) recursion(c *config.Config, boot bool) {
	e.daemon("aisense-unbound", e.UnboundConfPath(), compile.Unbound(c), boot)
}

// resolving is c as dnsmasq can carry it out now. A backup restored on a new
// machine may ask for unbound before it is installed; without this nothing
// would resolve, not even to install it.
func resolving(c *config.Config) *config.Config {
	if !c.DNS.Recursive || haveUnbound() {
		return c
	}
	d := c.Clone()
	d.DNS.Recursive = false
	return d
}
