package pfsense

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"aisense/internal/config"
)

const withLinks = `<?xml version="1.0"?>
<pfsense>
 <system><hostname>fw</hostname><user><name>admin</name></user></system>
 <interfaces>
  <wan><enable/><if>em0</if><descr>WAN</descr><ipaddr>198.51.100.2</ipaddr><subnet>24</subnet></wan>
  <lan><enable/><if>bridge0</if><descr>LAN</descr><ipaddr>10.0.0.1</ipaddr><subnet>24</subnet></lan>
  <opt1><enable/><if>em1</if><descr>P1</descr></opt1>
  <opt2><enable/><if>em2</if><descr>P2</descr></opt2>
  <opt3><enable/><if>lagg0.30</if><descr>SRV</descr><ipaddr>10.0.30.1</ipaddr><subnet>24</subnet></opt3>
  <opt4><enable/><if>gre0</if><descr>BRANCH</descr></opt4>
 </interfaces>
 <bridges><bridged><members>opt1,opt2</members><descr>office</descr><bridgeif>bridge0</bridgeif></bridged></bridges>
 <laggs><lagg><members>em3,em4</members><proto>lacp</proto><laggif>lagg0</laggif></lagg></laggs>
 <vlans><vlan><if>lagg0</if><tag>30</tag><vlanif>lagg0.30</vlanif></vlan><vlan><if>lagg0</if><tag>40</tag><vlanif>lagg0.40</vlanif></vlan></vlans>
 <gres><gre><if>wan</if><remote-addr>203.0.113.7</remote-addr><tunnel-local-addr>10.9.0.1</tunnel-local-addr><tunnel-remote-net>30</tunnel-remote-net><greif>gre0</greif></gre></gres>
</pfsense>`

func TestImportLinks(t *testing.T) {
	f, err := Read([]byte(withLinks))
	if err != nil {
		t.Fatal(err)
	}
	in := base()
	for n, m := range []string{"11", "12", "13", "14"} {
		in.Cards = append(in.Cards, config.Card{MAC: "02:00:00:00:00:" + m, Device: fmt.Sprint("port", n+1)})
	}
	pick := map[string]string{}
	var keys []string
	for _, p := range f.Ports(in) {
		pick[p.Key] = p.Suggest
		keys = append(keys, p.Key)
	}
	if got := strings.Join(keys, " "); got != "wan lan opt1 opt2 opt3 opt4 dev:em3 dev:em4" {
		t.Fatal(got)
	}
	pick["opt1"], pick["opt2"] = "card:02:00:00:00:00:02", "card:02:00:00:00:00:11"
	pick["opt4"] = "new"
	pick["dev:em3"], pick["dev:em4"] = "card:02:00:00:00:00:12", "card:02:00:00:00:00:13"
	c, r, err := f.Import(in, pick)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, n := range r.Notes {
		t.Log(n.Text, n.Args)
		if strings.HasPrefix(n.Text, "Not imported, ") && !strings.Contains(n.Text, "by hand") {
			t.Error("left out:", n.Text, n.Args)
		}
	}
	if len(c.Laggs) != 1 || c.Laggs[0].Mode != "lacp" || len(c.Laggs[0].Members) != 2 {
		t.Errorf("laggs %+v", c.Laggs)
	}
	if len(c.VLANs) != 2 || c.VLANs[0].Card != "lagg0" {
		t.Errorf("vlans %+v", c.VLANs)
	}
	lan := c.Iface("lan")
	if len(c.Bridges) != 1 || lan.Port != c.Bridges[0].ID || lan.MAC != "" || lan.Address != "10.0.0.1/24" || len(c.Bridges[0].Members) != 2 {
		t.Errorf("bridge %+v, lan %+v", c.Bridges, lan)
	}
	if len(c.Tunnels) != 1 || c.Tunnels[0].Local != "198.51.100.2" || c.Tunnels[0].Remote != "203.0.113.7" {
		t.Errorf("tunnels %+v", c.Tunnels)
	}
	var srv, gre *config.Interface
	for k := range c.Interfaces {
		switch c.Interfaces[k].Name {
		case "SRV":
			srv = &c.Interfaces[k]
		case "BRANCH":
			gre = &c.Interfaces[k]
		}
	}
	if srv == nil || srv.Port != c.VLANs[0].ID && srv.Port != c.VLANs[1].ID || srv.Address != "10.0.30.1/24" {
		t.Errorf("srv %+v", srv)
	}
	if gre == nil || gre.Address != "10.9.0.1/30" || gre.Port != c.Tunnels[0].ID {
		t.Errorf("gre %+v", gre)
	}
}

// PPPoE over a VLAN of a LAGG comes across; a tunnel carrying IPv6 is said to
// be left out and leaves nothing half made.
func TestImportPPPoEOnLagg(t *testing.T) {
	f, err := Read([]byte(`<pfsense><interfaces>
	<wan><enable/><if>em0</if><ipaddr>198.51.100.2</ipaddr><subnet>24</subnet></wan>
	<opt1><enable/><if>pppoe1</if><descr>FIBER2</descr><ipaddr>pppoe</ipaddr></opt1>
	<opt2><enable/><if>gif0</if><descr>HE6</descr></opt2></interfaces>
	<laggs><lagg><members>em2,em3</members><proto>failover</proto><laggif>lagg0</laggif></lagg></laggs>
	<vlans><vlan><if>lagg0</if><tag>35</tag><vlanif>lagg0.35</vlanif></vlan></vlans>
	<ppps><ppp><if>pppoe1</if><ports>lagg0.35</ports><username>u</username><password>cHc=</password></ppp></ppps>
	<gifs><gif><if>wan</if><remote-addr>203.0.113.8</remote-addr><tunnel-local-addr>2001:db8:1::2</tunnel-local-addr><gifif>gif0</gifif></gif></gifs></pfsense>`))
	if err != nil {
		t.Fatal(err)
	}
	in := base()
	for n, m := range []string{"11", "12"} {
		in.Cards = append(in.Cards, config.Card{MAC: "02:00:00:00:00:" + m, Device: fmt.Sprint("port", n+1)})
	}
	pick := map[string]string{}
	for _, p := range f.Ports(in) {
		pick[p.Key] = p.Suggest
	}
	c, _, err := f.Import(in, pick)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	k := slices.IndexFunc(c.Interfaces, func(i config.Interface) bool { return i.Name == "FIBER2" })
	if k < 0 || c.Interfaces[k].Mode != "pppoe" || c.Interfaces[k].Type != "wan" || c.VLAN(c.Interfaces[k].Port) == nil || len(c.Tunnels) != 0 {
		t.Errorf("%+v %+v", c.Interfaces, c.Tunnels)
	}
}
