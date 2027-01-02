package plugin

import (
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"slices"
)

// Filter is what a filtering plugin asks for: the DNS of these devices is
// answered on Port by the plugin, and the Cut ones have no Internet. It is kept
// with the plugin, so that the rules are right from the first moment after a
// restart.
type Filter struct {
	Port    int      `json:"port"`
	Devices []string `json:"devices"` // MAC or IP addresses
	Cut     []string `json:"cut"`
}

// The ports a filter may listen on; no service of AiSense is among them.
const filterLow, filterHigh = 5300, 5399

func (f *Filter) check() error {
	if f.Port < filterLow || f.Port > filterHigh {
		return errors.New("the port of a filter is between 5300 and 5399")
	}
	if len(f.Devices) > 500 || len(f.Cut) > 500 {
		return errors.New("at most 500 devices")
	}
	for _, d := range slices.Concat(f.Devices, f.Cut) {
		if a, err := netip.ParseAddr(d); err == nil && a.Zone() == "" && !a.IsUnspecified() {
			continue
		}
		if m, err := net.ParseMAC(d); err != nil || len(m) != 6 {
			return errors.New("a device is a MAC or an IP address")
		}
	}
	return nil
}

// Device is one a plugin that filters may choose: a device of the own network
// or of the VPN.
type Device struct {
	Name string   `json:"name"`
	MAC  string   `json:"mac,omitempty"` // empty for a device of the VPN
	IPs  []string `json:"ips"`
	VPN  string   `json:"vpn,omitempty"` // the ID of the VPN device
}

func (m *Manager) setFilter(p *installed, f Filter) error {
	if err := f.check(); err != nil {
		return err
	}
	a, _ := json.Marshal(f)
	m.mu.Lock()
	b, _ := json.Marshal(p.Filter)
	same := string(a) == string(b)
	p.Filter = &f
	m.mu.Unlock()
	if same {
		return nil
	}
	if err := m.save(); err != nil {
		return err
	}
	m.publish()
	return nil
}
