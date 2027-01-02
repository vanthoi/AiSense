package config

import (
	"fmt"
	"regexp"
	"strings"
)

// Advanced are settings most networks never need to change.
type Advanced struct {
	// Optimization is how long idle connections are kept: "" is normal, or
	// high-latency, aggressive (little memory) or conservative (keeps longer).
	Optimization string `json:"optimization,omitempty"`
	TCPIdle      int    `json:"tcp_idle,omitempty"` // seconds; 0 is what Optimization says
	UDPFirst     int    `json:"udp_first,omitempty"`
	UDPIdle      int    `json:"udp_idle,omitempty"`
	ICMPIdle     int    `json:"icmp_idle,omitempty"`
	// SameInterface lets traffic that comes and goes by the same interface pass
	// unfiltered, for networks behind another router with a way back past us.
	SameInterface bool     `json:"same_interface,omitempty"`
	TFTP          []string `json:"tftp,omitempty"` // interfaces whose machines may use a TFTP server outside
	// ClearDF does nothing: the kernel ignores writes to the fragment bits. Kept
	// so that settings saved with it still load.
	ClearDF      bool `json:"clear_df,omitempty"`
	RandomID     bool `json:"random_id,omitempty"`
	AliasMinutes int  `json:"alias_minutes,omitempty"` // between two looks at the names in aliases
}

// AliasEvery is how often, in minutes, names in aliases are looked up.
func (a Advanced) AliasEvery() int {
	if a.AliasMinutes == 0 {
		return 5
	}
	return a.AliasMinutes
}

// Timeouts are the seconds an idle connection is remembered, under the names
// the kernel gives them.
func (a Advanced) Timeouts() map[string]int {
	m := map[string]int{"tcp_timeout_established": 432000, "tcp_timeout_syn_sent": 120, "tcp_timeout_fin_wait": 120,
		"tcp_timeout_time_wait": 120, "udp_timeout": 30, "udp_timeout_stream": 120, "icmp_timeout": 30}
	change := map[string]map[string]int{
		"high-latency": {"tcp_timeout_syn_sent": 300, "tcp_timeout_fin_wait": 240, "udp_timeout": 60, "udp_timeout_stream": 240, "icmp_timeout": 60},
		"aggressive": {"tcp_timeout_established": 3600, "tcp_timeout_syn_sent": 30, "tcp_timeout_fin_wait": 30, "tcp_timeout_time_wait": 30,
			"udp_timeout": 20, "udp_timeout_stream": 60, "icmp_timeout": 10},
		"conservative": {"udp_timeout": 120, "udp_timeout_stream": 300, "icmp_timeout": 60},
	}[a.Optimization]
	for k, v := range change {
		m[k] = v
	}
	for k, v := range map[string]int{"tcp_timeout_established": a.TCPIdle, "udp_timeout": a.UDPFirst, "udp_timeout_stream": a.UDPIdle, "icmp_timeout": a.ICMPIdle} {
		if v != 0 {
			m[k] = v
		}
	}
	return m
}

func (c *Config) validateAdvanced() error {
	a := c.Advanced
	switch a.Optimization {
	case "", "high-latency", "aggressive", "conservative":
	default:
		return fmt.Errorf("unknown optimization mode %q", a.Optimization)
	}
	for _, x := range []struct {
		what        string
		v, from, to int
	}{{"the TCP timeout", a.TCPIdle, 60, 604800}, {"the first UDP timeout", a.UDPFirst, 5, 3600}, {"the UDP timeout", a.UDPIdle, 5, 3600},
		{"the ICMP timeout", a.ICMPIdle, 1, 600}, {"the alias interval", a.AliasMinutes, 1, 1440}} {
		if x.v != 0 && (x.v < x.from || x.v > x.to) {
			return fmt.Errorf("%s must be between %d and %d", x.what, x.from, x.to)
		}
	}
	for _, id := range a.TFTP {
		if i := c.Iface(id); i == nil || i.Type == "wan" {
			return fmt.Errorf("TFTP proxy: %q is not a LAN interface", id)
		}
	}
	return nil
}

var reLookName = regexp.MustCompile(`^([a-zA-Z0-9_]([a-zA-Z0-9_\-]{0,61}[a-zA-Z0-9_])?\.)+[a-zA-Z][a-zA-Z0-9\-]{0,61}[a-zA-Z0-9]$`)

// IsHostName tells whether an alias value is a name to look up, such as
// example.com. A mistyped address is not one: a name ends in letters.
func IsHostName(v string) bool {
	return len(v) <= 253 && reLookName.MatchString(strings.TrimSuffix(v, "."))
}
