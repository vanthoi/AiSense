package compile

import (
	"fmt"
	"net/netip"
	"strings"
	"sync/atomic"

	"aisense/internal/config"
)

// inCharge says whether this machine of a pair holds the shared addresses. The
// engine sets it from what keepalived reports; until then it counts as standing
// by, so that two machines never both act.
var inCharge atomic.Bool

func SetInCharge(yes bool) { inCharge.Store(yes) }
func InCharge() bool       { return inCharge.Load() }

// yield says that this machine should leave the shared addresses to the other
// one: it is in maintenance, or the other has more of the Internet. It still
// takes over when the other is gone.
var yield atomic.Bool

func SetYield(yes bool) { yield.Store(yes) }
func Yielding() bool    { return yield.Load() }

// acting is c as far as this machine may act on it.
func acting(c *config.Config) *config.Config {
	if c.HA.Enabled && !inCharge.Load() {
		return c.Standby()
	}
	return c
}

// Acting is c as far as this machine of a pair may act on it now.
func Acting(c *config.Config) *config.Config { return acting(c) }

// HAState is the program keepalived runs when this machine changes over.
const HAState = "/usr/local/sbin/aisense ha-state"

// Keepalived returns the configuration of keepalived, or "" when HA is off.
func Keepalived(c *config.Config) string {
	if !c.HA.Enabled {
		return ""
	}
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	w("# Written by AiSense")
	w("global_defs {\n  script_user root\n  enable_script_security\n  vrrp_garp_master_refresh 60\n}")
	priority := 100
	if c.HA.Role == "primary" {
		priority = 200
	}
	if Yielding() {
		priority = 1
	}
	// One group: all addresses move together, or clients would send one way and
	// get the answer another.
	w("vrrp_sync_group aisense {\n  group {")
	for _, a := range c.HA.Addresses {
		w("    %s", a.Interface)
	}
	w("  }\n  notify_master \"%s master\"\n  notify_backup \"%s backup\"\n  notify_fault \"%s backup\"\n  notify_stop \"%s backup\"\n}", HAState, HAState, HAState, HAState)
	for _, a := range c.HA.Addresses {
		x := c.Iface(a.Interface)
		w("vrrp_instance %s {", a.Interface)
		w("  interface %s\n  state BACKUP\n  virtual_router_id %d\n  priority %d\n  advert_int 1", x.L3(), a.Group, priority)
		if !c.HA.Preempt {
			w("  nopreempt")
		} else {
			// Time to be given the open connections before taking them over.
			w("  preempt_delay 15")
		}
		w("  virtual_ipaddress {\n    %s dev %s\n  }\n}", a.Address, x.L3())
	}
	return b.String()
}

// Conntrackd returns the configuration of conntrackd, which copies the open
// connections to the other machine.
func Conntrackd(c *config.Config) string {
	if !c.HA.Enabled {
		return ""
	}
	link := c.Iface(c.HA.Interface)
	own, err := netip.ParsePrefix(link.Address)
	if err != nil {
		return ""
	}
	var ignore strings.Builder
	skip := func(a string) {
		if p, err := netip.ParsePrefix(a); err == nil && p.Addr().Is4() {
			fmt.Fprintf(&ignore, "      IPv4_address %s\n", p.Addr())
		}
	}
	// Connections of the firewalls themselves stay where they are.
	skip("127.0.0.1/8")
	for _, i := range c.Interfaces {
		skip(i.Address)
	}
	for _, a := range c.HA.Addresses {
		skip(a.Address)
	}
	fmt.Fprintf(&ignore, "      IPv4_address %s\n", c.HA.Peer)
	// The other one puts what it receives straight into its kernel, so nothing
	// has to be done when it takes over.
	return fmt.Sprintf(`# Written by AiSense
Sync {
  Mode FTFW {
    DisableExternalCache on
  }
  UDP {
    IPv4_address %s
    IPv4_Destination_Address %s
    Port %d
    Interface %s
    Checksum on
  }
}
General {
  HashSize 32768
  HashLimit 262144
  Syslog on
  LockFile /run/aisense-ha-sync.lock
  UNIX {
    Path /run/aisense-ha-sync.ctl
  }
  NetlinkBufferSize 2097152
  NetlinkBufferSizeMaxGrowth 8388608
  Filter From Userspace {
    Protocol Accept {
      TCP
      UDP
      SCTP
      DCCP
      ICMP
    }
    Address Ignore {
%s    }
  }
}
`, own.Addr(), c.HA.Peer, config.SyncPort, link.L3(), ignore.String())
}
