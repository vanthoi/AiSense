package web

import (
	"testing"

	"aisense/internal/diag"
)

func TestDeviceRows(t *testing.T) {
	lans := []localNet{{name: "LAN", port: "lan0"}}
	near := []diag.Neighbor{
		{IP: "2001:db8::5", Device: "lan0", MAC: "AA:bb:00:00:00:01"},
		{IP: "192.168.1.5", Device: "lan0", MAC: "aa:bb:00:00:00:01"},
		{IP: "192.168.1.6", Device: "lan0", MAC: "aa:bb:00:00:00:02", State: []string{"FAILED"}},
		{IP: "203.0.113.1", Device: "wan0", MAC: "aa:bb:00:00:00:03"},
	}
	l := deviceRows(lans, near, []diag.Host{{IP: "192.168.1.5", Down: 10, Up: 1}, {IP: "2001:db8::5", Down: 5}}, map[string]string{"aa:bb:00:00:00:01": "phone"})
	if len(l) != 1 || l[0].IP != "192.168.1.5" || l[0].Down != 15 || l[0].Up != 1 || l[0].Name != "phone" {
		t.Errorf("%+v", l)
	}
}
