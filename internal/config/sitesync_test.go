package config

import "testing"

func TestMoveDHCP(t *testing.T) {
	d := DHCP{Enabled: true, Start: "192.168.20.100", End: "192.168.20.150", Static: []StaticLease{{IP: "192.168.20.5"}}}
	got := moveDHCP(d, "192.168.20.1/24", "10.1.2.1/24")
	if got.Start != "10.1.2.100" || got.End != "10.1.2.150" || got.Static[0].IP != "10.1.2.5" || d.Static[0].IP != "192.168.20.5" {
		t.Fatal(got, d)
	}
	// Too small for the range: the usual one of that size.
	got = moveDHCP(d, "192.168.20.1/24", "10.255.255.1/29")
	if got.Start != "10.255.255.4" || got.End != "10.255.255.6" {
		t.Fatal(got)
	}
}

func TestSiteKeepsPairLinkHome(t *testing.T) {
	c := &Config{Interfaces: []Interface{
		{ID: "lan", Type: "lan", Mode: "static", Address: "192.168.1.2/24"},
		{ID: "opt1", Type: "lan", Mode: "static", Address: "10.255.255.1/30"}},
		HA: HA{Enabled: true, Interface: "opt1", Addresses: []SharedAddress{{Interface: "lan", Address: "192.168.1.1/24"}}}}
	got := c.SiteContent([]string{"lan"})
	if len(got.Interfaces) != 1 || got.Interfaces[0].Address != "192.168.1.1/24" {
		t.Fatal(got.Interfaces)
	}
}

func TestSiteNetworksByName(t *testing.T) {
	c := &Config{Interfaces: []Interface{{ID: "lan", Type: "lan", Name: "Office"}, {ID: "opt1", Type: "lan", Name: "Guest"}, {ID: "opt2", Type: "lan", Name: "camera"}}}
	nets := []SiteNet{{ID: "lan", Name: "LAN"}, {ID: "opt1", Name: "Camera"}, {ID: "opt2", Name: "Printers"}}
	sent := &Config{Rules: []Rule{{ID: "a", Interface: "opt1", Src: "opt1:net", Dst: "any"}, {ID: "b", Interface: "opt2", Src: "any", Dst: "any", Description: "print"}}}
	got, skipped := c.Renamed(sent, nets)
	if len(got.Rules) != 1 || got.Rules[0].Interface != "opt2" || got.Rules[0].Src != "opt2:net" || len(skipped) != 1 {
		t.Fatal(got.Rules, skipped)
	}
	c.Site.Map = map[string]string{"opt2": "opt1", "opt1": "-"}
	if p := c.SitePairs(nets); p["lan"] != "lan" || p["opt1"] != "" || p["opt2"] != "opt1" {
		t.Fatal(p)
	}
}

func TestMergeAsksAboutTwins(t *testing.T) {
	rule := func(id, action string) Rule {
		return Rule{ID: id, Enabled: true, Interface: "lan", Action: action, Proto: "tcp", Src: "any", Dst: "any", DstPort: "25", Description: id}
	}
	mine := &Config{Rules: []Rule{rule("here", "pass")}}
	theirs := &Config{Rules: []Rule{rule("there", "block")}}
	for _, take := range []bool{false, true} {
		m := &Merger{Follow: true, Theirs: map[string]bool{"twin/rules/id=there": take}}
		out := &Config{}
		if err := m.Add("", mine, theirs, out); err != nil {
			t.Fatal(err)
		}
		want := map[bool]string{false: "here", true: "there"}[take]
		if len(m.Questions) != 1 || m.Questions[0].Kind != "clash" || len(out.Rules) != 1 || out.Rules[0].ID != want {
			t.Fatal(take, m.Questions, out.Rules)
		}
	}
}
