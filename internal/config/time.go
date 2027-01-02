package config

import (
	"errors"
	"fmt"
	"regexp"
)

// Time is the clock of the firewall and the time service for the LANs.
type Time struct {
	Zone    string   `json:"zone,omitempty"`    // as "Asia/Ho_Chi_Minh"; "" leaves it as it is
	Servers []string `json:"servers,omitempty"` // to ask; none: those of Ubuntu
	Serve   bool     `json:"serve,omitempty"`   // answer NTP from the LANs, and say so by DHCP
	// Redirect answers NTP from the LANs also when it was sent elsewhere.
	Redirect bool `json:"redirect,omitempty"`
}

var reZone = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_+-]*(/[A-Za-z0-9_+-]+){0,2}$`)

func (t Time) validate() error {
	if t.Zone != "" && (len(t.Zone) > 64 || !reZone.MatchString(t.Zone)) {
		return fmt.Errorf("invalid time zone %q", t.Zone)
	}
	if t.Redirect && !t.Serve {
		return errors.New("turn on the time server for the LAN to have every machine use it")
	}
	if len(t.Servers) > 10 {
		return errors.New("there can be at most 10 time servers")
	}
	for _, s := range t.Servers {
		if !isAddr(s) && !reCertName.MatchString(s) {
			return fmt.Errorf("time server %q is neither a name nor an IP address", s)
		}
	}
	return nil
}
