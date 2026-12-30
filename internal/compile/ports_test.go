package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestPorts(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", Port: "vlan1", Type: "wan", Mode: "pppoe", PPPoE: config.PPPoE{User: "u", Password: "p", MTU: 1500}},
		{ID: "lan", Name: "LAN", Device: "lan0", Port: "bridge0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.VLANs = []config.VLAN{{ID: "vlan1", Card: "02:00:00:00:00:01", Tag: 10}}
	c.Bridges = []config.Bridge{{ID: "bridge0", Members: []string{"02:00:00:00:00:02", "02:00:00:00:00:04"}}}
	c.Wireless = []config.Wireless{{MAC: "02:00:00:00:00:04", SSID: "Nh\u00e0", Password: "12345678", Security: "mixed", Country: "VN", Band: "5", Channel: 40, Width: 80, Standard: 6}}
	c.Groups = []config.Group{{ID: "grp1", Name: "All", Members: []string{"lan", "wan"}}}
	c.Rules = append(c.Rules, config.Rule{ID: "g", Enabled: true, Interface: "grp1", Action: "block", Proto: "any", Src: "any", Dst: "1.1.1.1"})
	c.Normalize()
	np := Netplan(c)
	for _, w := range []string{"vlans:\n    \"wan0\":\n      id: 10\n      link: \"port1\"\n      mtu: 1508", "bridges:\n    \"lan0\":\n      interfaces: [\"port2\"]", "\"port1\":\n      mtu: 1508"} {
		if !strings.Contains(np, w) {
			t.Errorf("netplan lacks %q:\n%s", w, np)
		}
	}
	if s := NetworkdDropIns(c)["10-netplan-port3.network.d/aisense.conf"]; !strings.Contains(s, "KeepMaster=yes") {
		t.Errorf("systemd would take the Wi-Fi card out of the bridge: %q", s)
	}
	w := WiFi(c)["port3"]
	for _, x := range []string{"bridge=lan0", "ssid2=4e68c3a0", "ht_capab=[HT40-]", "vht_oper_centr_freq_seg0_idx=42", "wpa_key_mgmt=WPA-PSK SAE"} {
		if !strings.Contains(w, x) {
			t.Errorf("hostapd lacks %q:\n%s", x, w)
		}
	}
	rs, err := Nftables(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	g, i := strings.Index(rs, `iifname { "lan0", "pppoe0" } jump if_grp1`), strings.Index(rs, `iifname "lan0" jump if_lan`)
	if g < 0 || i < g {
		t.Errorf("group rules must come before those of the interface: %d %d", g, i)
	}
	c.Interfaces[1].Disabled = true
	if len(WiFi(c)) != 0 {
		t.Error("Wi-Fi keeps running although its LAN is turned off")
	}
}

func TestSixGHz(t *testing.T) {
	for width, want := range map[int]string{20: "op_class=131\n", 40: "op_class=132\nhe_oper_chwidth=0\nhe_oper_centr_freq_seg0_idx=35\n", 80: "op_class=133\nhe_oper_chwidth=1\nhe_oper_centr_freq_seg0_idx=39\n", 160: "op_class=134\nhe_oper_chwidth=2\nhe_oper_centr_freq_seg0_idx=47\n"} {
		c := config.Default([]config.Interface{{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:04", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
		c.Wireless = []config.Wireless{{MAC: "02:00:00:00:00:04", SSID: "x", Password: "12345678", Security: "wpa3", Country: "VN", Band: "6", Channel: 37, Width: width, Standard: 6}}
		if s := WiFi(c)["lan0"]; !strings.Contains(s, want) || strings.Contains(s, "ieee80211n=1") || !strings.Contains(s, "ieee80211w=2") {
			t.Errorf("%d MHz lacks %q:\n%s", width, want, s)
		}
	}
}
