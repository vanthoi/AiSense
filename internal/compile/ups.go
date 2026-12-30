package compile

import (
	"fmt"

	"aisense/internal/config"
)

// UPSName is what AiSense calls a UPS on USB.
const UPSName = "aisense"

// UPSConf is the ups.conf of NUT for a UPS on USB, "" otherwise: a UPS of
// another server needs only to be asked.
func UPSConf(c *config.Config) string {
	u := c.UPS
	if !u.Enabled || u.Source != "usb" {
		return ""
	}
	return fmt.Sprintf("# Written by AiSense.\n[%s]\n\tdriver = %s\n\tport = auto\n", UPSName, u.Driver)
}

// UPSTarget is what upsc is asked for, "" when the UPS is off.
func UPSTarget(c *config.Config) string {
	switch u := c.UPS; {
	case !u.Enabled:
		return ""
	case u.Source == "network":
		return u.Name + "@" + u.Server
	}
	return UPSName + "@127.0.0.1"
}
