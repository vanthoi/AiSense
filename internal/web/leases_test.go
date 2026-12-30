package web

import (
	"testing"

	"aisense/internal/sysinfo"
)

func TestLeaseRows(t *testing.T) {
	rows := leaseRows([]sysinfo.Lease{{IP: "10.0.0.100", MAC: "AA:00:00:00:00:01", Name: "*"}, {IP: "10.0.0.9", MAC: "aa:00:00:00:00:02", Name: "tv"}},
		map[string]string{"aa:00:00:00:00:01": "printer"}, nil)
	if rows[0].IP != "10.0.0.9" || rows[0].Name != "tv" || rows[1].Name != "printer" {
		t.Fatalf("%+v", rows)
	}
}
