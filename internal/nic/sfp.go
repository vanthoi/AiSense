package nic

import (
	"os/exec"
	"strconv"
	"strings"
)

// Module is what an SFP module says about itself and its light.
type Module struct {
	Vendor  string   `json:"vendor"`
	Part    string   `json:"part"`
	Temp    *float64 `json:"temp,omitempty"`    // degrees Celsius
	Voltage *float64 `json:"voltage,omitempty"` // volts
	TxPower *float64 `json:"tx_dbm,omitempty"`
	RxPower *float64 `json:"rx_dbm,omitempty"`
	Alarms  []string `json:"alarms,omitempty"` // limits of the module that are passed
}

// ReadModule asks the card for the module in its cage. false: there is none, or
// the card or module tells nothing.
func ReadModule(card string) (Module, bool) {
	b, err := exec.Command("ethtool", "-m", card).Output()
	if err != nil {
		return Module{}, false
	}
	m := parseModule(string(b))
	return m, m.Temp != nil || m.TxPower != nil || m.RxPower != nil
}

// parseModule reads the text of "ethtool -m".
func parseModule(text string) Module {
	var m Module
	number := func(s string) *float64 {
		f := strings.Fields(s)
		if len(f) == 0 {
			return nil
		}
		n, err := strconv.ParseFloat(f[0], 64)
		if err != nil || !(n > -1000) { // -inf dBm: no light at all
			return nil
		}
		return &n
	}
	for _, line := range strings.Split(text, "\n") {
		key, value, ok := strings.Cut(line, " : ")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		_, dbm, _ := strings.Cut(value, "/") // "3.7019 mW / 5.68 dBm"
		switch {
		case key == "Vendor name":
			m.Vendor = value
		case key == "Vendor PN":
			m.Part = value
		case key == "Module temperature":
			m.Temp = number(value)
		case key == "Module voltage":
			m.Voltage = number(value)
		case key == "Laser output power":
			m.TxPower = number(dbm)
		case key == "Receiver signal average optical power":
			m.RxPower = number(dbm)
		case value == "On" && (strings.HasSuffix(key, "alarm") || strings.HasSuffix(key, "warning")):
			m.Alarms = append(m.Alarms, key)
		}
	}
	return m
}
