package config

import (
	"fmt"
	"net"
	"strings"
)

// WakeHost is a machine that can be switched on over the network.
type WakeHost struct {
	Interface string `json:"interface"`
	MAC       string `json:"mac"`
	Name      string `json:"name,omitempty"`
}

func (c *Config) validateWake() error {
	for _, w := range c.Wake {
		i := c.Iface(w.Interface)
		if i == nil || i.Type == "wan" {
			return fmt.Errorf("Wake-on-LAN: %q is not a local interface", w.Interface)
		}
		if m, err := net.ParseMAC(w.MAC); err != nil || len(m) != 6 {
			return fmt.Errorf("Wake-on-LAN: %q is not a MAC address", w.MAC)
		}
		if len(w.Name) > 100 || strings.ContainsAny(w.Name, "\r\n") {
			return fmt.Errorf("Wake-on-LAN: the name of %s is too long", w.MAC)
		}
	}
	return nil
}
