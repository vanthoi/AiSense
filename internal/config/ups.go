package config

import (
	"errors"
	"regexp"
	"slices"
)

// UPS watches a battery backup with NUT and shuts the machine down before the
// battery is empty.
type UPS struct {
	Enabled bool   `json:"enabled,omitempty"`
	Source  string `json:"source,omitempty"` // usb | network
	Driver  string `json:"driver,omitempty"` // for usb
	Server  string `json:"server,omitempty"` // for network: host or host:port of the NUT server
	Name    string `json:"name,omitempty"`   // for network: what the server calls the UPS
	// Shut down when the battery is at this many percent, or after this many
	// minutes on battery; 0 leaves it to the UPS's own "battery low" signal,
	// which always counts.
	Percent int `json:"percent,omitempty"`
	Minutes int `json:"minutes,omitempty"`
}

// UPSDrivers are the drivers that can be chosen for a UPS on USB.
var UPSDrivers = []string{"usbhid-ups", "blazer_usb", "nutdrv_qx", "bcmxcp_usb", "tripplite_usb", "richcomm_usb", "riello_usb"}

var (
	reUPSServer = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9.\-]{0,200}|\[[0-9a-fA-F:]{2,45}\])(:[0-9]{1,5})?$`)
	reUPSName   = regexp.MustCompile(`^[a-zA-Z0-9_\-]{1,40}$`)
)

func (c *Config) validateUPS() error {
	u := c.UPS
	if !u.Enabled {
		return nil
	}
	switch u.Source {
	case "usb":
		if !slices.Contains(UPSDrivers, u.Driver) {
			return errors.New("UPS: choose the driver")
		}
	case "network":
		if !reUPSServer.MatchString(u.Server) || !reUPSName.MatchString(u.Name) {
			return errors.New("UPS: enter the address of the NUT server and the name of the UPS on it")
		}
	default:
		return errors.New("UPS: choose how the UPS is connected")
	}
	if u.Percent < 0 || u.Percent > 90 || u.Minutes < 0 || u.Minutes > 600 {
		return errors.New("UPS: the battery level is 0 to 90 percent, the time on battery 0 to 600 minutes")
	}
	return nil
}
