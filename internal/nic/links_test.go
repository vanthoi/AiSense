package nic

import "testing"

func TestParseLinks(t *testing.T) {
	l, err := parseLinks([]byte(`[{"ifname":"lo","address":"00:00:00:00:00:00"},{"ifname":"wan0","link":"port1","address":"02:AA:00:00:00:01","linkinfo":{"info_kind":"vlan","info_data":{"protocol":"802.1Q","id":10}}},{"ifname":"port2","master":"lan0","address":"02:aa:00:00:00:02","linkinfo":{"info_slave_kind":"bridge"}}]`))
	if err != nil || len(l) != 3 || l[1] != (Link{"wan0", "02:aa:00:00:00:01", "vlan", 10, "port1", "", "", ""}) || l[2].Master != "lan0" || l[2].Kind != "" {
		t.Errorf("%+v %v", l, err)
	}
}
