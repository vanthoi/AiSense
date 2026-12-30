package usage

import (
	"testing"
	"time"
)

// Traffic counted while the hardware address was unknown belongs to the device
// that has the address, not to a second line of its own.
func TestSameDevice(t *testing.T) {
	const mac = "00:11:22:33:44:55"
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	s := &Store{kept: kept{
		Days:    map[string]map[string]Amount{"2026-01-02": {mac: {1, 2}, "10.0.0.9": {10, 20}, "10.0.0.7": {5, 5}}},
		Devices: map[string]*Device{mac: {Name: "pc", IPs: []string{"10.0.0.9", "fd00::9"}}, "10.0.0.9": {IPs: []string{"10.0.0.9"}}, "10.0.0.7": {IPs: []string{"10.0.0.7"}}},
	}}
	rows := s.Total("2026-01-02", "2026-01-02")
	if len(rows) != 2 || rows[0].Key != mac || rows[0].Up != 11 || rows[0].Down != 22 {
		t.Fatalf("%+v", rows)
	}
	if days, _ := s.History(mac, now); days[len(days)-1].Up != 11 {
		t.Fatalf("history: %+v", days[len(days)-1])
	}
}
