package config

import (
	"errors"
	"fmt"
	"time"
)

// Protect sets how AiSense reacts to attacks from the Internet. A zero value
// means the default, so a configuration from before it existed is protected.
type Protect struct {
	Disabled     bool `json:"disabled,omitempty"`
	ScanPorts    int  `json:"scan_ports,omitempty"`    // closed ports one address may try per minute
	BanMinutes   int  `json:"ban_minutes,omitempty"`   // how long an attacker stays blocked
	Logins       int  `json:"logins,omitempty"`        // SSH connections one address may open per minute
	AdminTries   int  `json:"admin_tries,omitempty"`   // wrong passwords, SSH and admin page together
	AdminMinutes int  `json:"admin_minutes,omitempty"` // how long a machine inside may then not sign in
	ConnRate     int  `json:"conn_rate,omitempty"`     // new connections per minute and address to forwarded ports
	ConnMax      int  `json:"conn_max,omitempty"`      // open connections per address to forwarded ports
	Flood        int  `json:"flood,omitempty"`         // new connections per second to forwarded ports, all together
	NoAlerts     bool `json:"no_alerts,omitempty"`
	NoEscalate   bool `json:"no_escalate,omitempty"` // an outside address that comes back is not blocked longer
	// How long an outside address is blocked the second, third, and every later
	// time it comes back; BanMinutes is the first.
	Ban2Minutes int      `json:"ban2_minutes,omitempty"`
	Ban3Minutes int      `json:"ban3_minutes,omitempty"`
	Ban4Minutes int      `json:"ban4_minutes,omitempty"`
	NoInside    bool     `json:"no_inside,omitempty"` // machines inside that probe the firewall are not shut out
	Trusted     []string `json:"trusted,omitempty"`   // never blocked or limited
}

// WithDefaults fills in what is not set.
func (p Protect) WithDefaults() Protect {
	for _, f := range []struct {
		v *int
		d int
	}{{&p.ScanPorts, 10}, {&p.BanMinutes, 60}, {&p.Logins, 6}, {&p.AdminTries, 5}, {&p.AdminMinutes, 15}, {&p.ConnRate, 300}, {&p.ConnMax, 200}, {&p.Flood, 300}, {&p.Ban2Minutes, 360}, {&p.Ban3Minutes, 1440}, {&p.Ban4Minutes, 10080}} {
		if *f.v == 0 {
			*f.v = f.d
		}
	}
	// A machine of your own is never shut out for long, whatever was saved.
	p.AdminMinutes = min(p.AdminMinutes, 60)
	p.BanMinutes = min(p.BanMinutes, 7*24*60) // nor anyone for more than a week
	return p
}

func (p Protect) BanTime() time.Duration {
	return time.Duration(p.WithDefaults().BanMinutes) * time.Minute
}

func (p Protect) validate() error {
	// WithDefaults cuts this one to a week; what was typed is what is checked.
	if p.BanMinutes > 10080 {
		return errors.New("blocking time in minutes: at most 10080, which is a week")
	}
	d := p.WithDefaults()
	for _, f := range []struct {
		name     string
		v, lo, h int
	}{{"ports tried", d.ScanPorts, 3, 1000}, {"blocking time in minutes", d.BanMinutes, 1, 10080}, {"blocking time in minutes", d.Ban2Minutes, 1, 10080}, {"blocking time in minutes", d.Ban3Minutes, 1, 10080}, {"blocking time in minutes", d.Ban4Minutes, 1, 10080},
		{"SSH connections", d.Logins, 2, 1000},
		{"wrong passwords", d.AdminTries, 3, 100}, {"blocking time in minutes", d.AdminMinutes, 1, 43200},
		{"new connections per minute", d.ConnRate, 10, 100000}, {"open connections", d.ConnMax, 5, 100000}, {"new connections per second", d.Flood, 10, 100000}} {
		if f.v < f.lo || f.v > f.h {
			return fmt.Errorf("attack protection: %s must be between %d and %d, not %d", f.name, f.lo, f.h, f.v)
		}
	}
	for _, t := range p.Trusted {
		if _, err := ParseAddress(t); err != nil {
			return err
		}
	}
	return nil
}
