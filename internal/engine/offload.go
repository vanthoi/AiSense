package engine

import (
	"aisense/internal/config"
	"aisense/internal/trace"
)

// offload turns the work of the network cards off as set. What is no longer
// set is turned on again, except LRO, which cards have off by default.
func (e *Engine) offload(c, prev *config.Config) {
	var was config.Offload
	if prev != nil {
		was = prev.Offload
	}
	now := c.Offload
	var args [][]string
	set := func(off, before bool, features ...string) {
		for _, f := range features {
			switch {
			case off:
				args = append(args, []string{f, "off"})
			case before && f != "lro":
				args = append(args, []string{f, "on"})
			}
		}
	}
	set(now.Checksum, was.Checksum, "rx", "tx")
	set(now.TSO, was.TSO, "tso", "gso")
	set(now.LRO, was.LRO, "lro")
	done := map[string]bool{}
	for _, i := range c.Interfaces {
		if len(args) == 0 || i.Device == "" || done[i.Device] {
			continue
		}
		done[i.Device] = true
		for _, a := range args { // one by one: a card refuses what it lacks
			if err := e.run("", "ethtool", "-K", i.Device, a[0], a[1]); err != nil {
				trace.Warnf("%s of %s cannot be turned %s: %v", a[0], i.Device, a[1], err)
			}
		}
	}
}
