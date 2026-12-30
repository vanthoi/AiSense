package pfsense

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"aisense/internal/config"
)

func base() *config.Config {
	c := &config.Config{Version: 1, Hostname: "aisense", Admin: config.Admin{User: "admin", PasswordHash: "x"}, Web: config.Web{Port: 8443},
		Interfaces: []config.Interface{
			{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
			{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
			{ID: "mgmt", Name: "Management", Device: "mgmt0", MAC: "02:00:00:00:00:03", Type: "mgmt", Mode: "dhcp"},
		},
		Rules: []config.Rule{{ID: "old", Enabled: true, Interface: "lan", Action: "pass", Proto: "any", Src: "lan:net", Dst: "any", Description: "old rule"}},
		DNS:   config.DNS{Upstreams: []string{"9.9.9.9"}},
	}
	c.Normalize()
	return c
}

var choose = map[string]string{"wan": "if:wan", "lan": "if:lan", "opt1": "vlan:lan"}

func load(t *testing.T) (*config.Config, Report) {
	t.Helper()
	b, err := os.ReadFile("testdata/config.xml")
	if err != nil {
		t.Fatal(err)
	}
	f, err := Read(b)
	if err != nil {
		t.Fatal(err)
	}
	in := base()
	suggested := map[string]string{}
	for _, p := range f.Ports(in) {
		suggested[p.Key] = p.Suggest
	}
	for k, v := range choose {
		if suggested[k] != v {
			t.Errorf("suggested for %s: %q, want %q", k, suggested[k], v)
		}
	}
	c, r, err := f.Import(in, choose)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(in.Rules) != 1 || in.Interfaces[1].Address != "192.168.1.1/24" {
		t.Error("the given configuration was changed")
	}
	return c, r
}

func notes(r Report) (all string) {
	for _, n := range r.Notes {
		all += n.Text + " " + strings.Join(n.Args, " | ") + "\n"
	}
	return all
}

func TestImport(t *testing.T) {
	c, r := load(t)
	said := notes(r)
	t.Log(said)
	wan, lan, iot := c.Iface("wan"), c.Iface("lan"), c.Iface("opt1")
	secret, _ := base64.StdEncoding.DecodeString("czNjcmV0")
	if wan.Mode != "pppoe" || wan.PPPoE.User != "user@isp" || wan.PPPoE.Password != string(secret) || !wan.BlockPrivate || !wan.BlockBogons {
		t.Errorf("wan: %+v", wan)
	}
	if lan.Address != "10.0.0.1/24" || !lan.DHCP.Enabled || lan.DHCP.Start != "10.0.0.100" || lan.DHCP.Lease != "2h" || len(lan.DHCP.Static) != 1 {
		t.Errorf("lan: %+v", lan)
	}
	if iot == nil || iot.Address != "10.0.20.1/24" || iot.Name != "IOT" || c.VLAN(iot.Port) == nil || c.VLAN(iot.Port).Tag != 20 {
		t.Fatalf("VLAN interface: %+v", iot)
	}
	if a := c.Alias("servers"); a == nil || strings.Join(a.Values, " ") != "10.0.0.5 10.0.0.6" {
		t.Errorf("nested alias: %+v", a)
	}
	if a := c.Alias("webports"); a == nil || strings.Join(a.Values, " ") != "80 8000-8100" {
		t.Errorf("port alias: %+v", a)
	}
	var got []string
	for _, x := range c.Rules {
		not := ""
		if x.DstNot {
			not = "!"
		}
		got = append(got, x.Interface+" "+x.Action+" "+x.Src+" "+not+x.Dst+" "+x.DstPort)
	}
	want := []string{"opt1 block opt1:net lan:net ", "opt1 pass opt1:net any ", "opt1 block opt1:net !lan:net ", "lan pass lan:net @servers @webports", "lan pass lan:net any "}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rules:\n%s", strings.Join(got, "\n"))
	}
	if len(c.PortForwards) != 2 {
		t.Fatalf("forwards: %+v", c.PortForwards)
	}
	web, open := c.PortForwards[0], c.PortForwards[1]
	if !web.Enabled || web.Target != "10.0.0.5" || web.Port != "443" || web.Src != "203.0.113.0/24" {
		t.Errorf("forward takes the source of its rule: %+v", web)
	}
	if open.Enabled || open.TargetPort != "22" {
		t.Errorf("a forward nothing let through must be off: %+v", open)
	}
	if c.NAT.Outbound != "hybrid" || len(c.NAT.Rules) != 1 {
		t.Errorf("outbound: %+v", c.NAT)
	}
	if len(c.Routing.Static) != 1 || c.Routing.Static[0].Via != "10.0.0.2" {
		t.Errorf("static routes: %+v", c.Routing.Static)
	}
	if len(c.Schedules) != 1 || c.Schedules[0].From != "08:00" || len(c.Schedules[0].Days) != 3 {
		t.Errorf("schedules: %+v", c.Schedules)
	}
	if len(c.DDNS) != 1 || c.DDNS[0].Host != "home.example.org" || c.DDNS[0].Zone != "example.org" || c.DDNS[0].Password != string(secret) {
		t.Errorf("dynamic DNS: %+v", c.DDNS)
	}
	if !c.DNS.Recursive || c.DNS.Upstreams[0] != "1.1.1.1" || len(c.DNS.Hosts) != 1 || c.DNS.Hosts[0].Name != "nas.lan.example" {
		t.Errorf("DNS: %+v", c.DNS)
	}
	for _, say := range []string{"OpenVPN", "switched off", "changes from"} {
		if !strings.Contains(said, say) {
			t.Errorf("no note about %q", say)
		}
	}
}

func TestNotPfsense(t *testing.T) {
	for _, b := range []string{"hello", "<opnsense/>", "---- BEGIN config.xml ----\nAAAA"} {
		if _, err := Read([]byte(b)); err == nil {
			t.Errorf("%q was read", b)
		}
	}
}

// A group names the gateway pfSense made itself for a DHCP line.
func TestDynamicGatewayInGroup(t *testing.T) {
	f, err := Read([]byte(`<pfsense><interfaces><wan><if>em0</if><descr>Fiber</descr><ipaddr>dhcp</ipaddr></wan></interfaces>
<gateways><gateway_group><name>Main</name><item>FIBER_DHCP|1|address</item></gateway_group></gateways></pfsense>`))
	if err != nil {
		t.Fatal(err)
	}
	base := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:11:22:33:44:55", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:11:22:33:44:66", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	im := &importer{f: f, c: base, r: Report{}, at: map[string]string{"wan": "wan"}, gws: map[string]string{}, sched: map[string]string{}}
	im.routing()
	if im.gws["FIBER_DHCP"] != "wan" || len(im.c.Routing.Groups) != 1 {
		t.Errorf("groups: %+v %+v", im.c.Routing.Groups, im.r.Notes)
	}
}

// A backup made by pfSense CE 2.9.2 with most of what the import covers, taken
// into a machine with four cards. What comes across must not get less.
func TestBackupOfPfsense292(t *testing.T) {
	b, err := os.ReadFile("testdata/pfsense-2.9.2.xml")
	if err != nil {
		t.Fatal(err)
	}
	f, err := Read(b)
	if err != nil {
		t.Fatal(err)
	}
	base := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "ens160", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "ens161", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	with := base.Clone()
	with.Cards = []config.Card{{MAC: "00:0c:29:00:00:03", Device: "ens162"}, {MAC: "00:0c:29:00:00:04", Device: "ens163"}}
	choose := map[string]string{}
	for _, p := range f.Ports(with) {
		choose[p.Key] = p.Suggest
	}
	c, report, err := f.Import(base, choose)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, n := range report.Counts {
		got[n.What] = fmt.Sprintf("%d/%d", n.Done, n.Of)
	}
	// Left out: an alias that downloads and a CARP address. The gateway group keeps
	// its WAN; its second gateway is a router behind a LAN.
	for what, want := range map[string]string{"Interfaces": "5/5", "Aliases": "4/5", "Static routes": "1/1", "Schedules": "1/1", "Virtual IPs": "1/2",
		"Rules": "18/18", "Port forwards": "3/3", "Outbound NAT": "1/1", "1:1 NAT": "1/1", "DNS names": "2/2", "DNS domains": "1/1", "Dynamic DNS": "1/1", "Wake-on-LAN": "1/1", "Gateway groups": "1/1"} {
		if got[what] != want {
			t.Errorf("%s: %s, want %s", what, got[what], want)
		}
	}
	if !slices.ContainsFunc(c.Rules, func(r config.Rule) bool {
		return r.Description == "limited" && r.MaxConn == 100 && r.PerSource == 10
	}) {
		t.Error("the limits of the rule were not taken over")
	}
	if d := c.Iface("opt3"); d == nil || d.Type != "lan" {
		t.Errorf("a LAN with a router behind it must stay a LAN: %+v", c.Interfaces)
	}
	if t.Failed() {
		for _, n := range report.Notes {
			t.Log(n.Text, n.Args)
		}
	}
}

// Taking the same backup in again, as one does after mending something,
// changes nothing and leaves nothing out that came the first time.
func TestImportTwice(t *testing.T) {
	b, err := os.ReadFile("testdata/pfsense-2.9.2.xml")
	if err != nil {
		t.Fatal(err)
	}
	f, err := Read(b)
	if err != nil {
		t.Fatal(err)
	}
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "ens160", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "ens161", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.Cards = []config.Card{{MAC: "00:0c:29:00:00:03", Device: "ens162"}, {MAC: "00:0c:29:00:00:04", Device: "ens163"}}
	var first string
	var counts []string
	for round := range 2 {
		choose := map[string]string{}
		for _, p := range f.Ports(c) {
			choose[p.Key] = p.Suggest
		}
		out, report, err := f.Import(c, choose)
		if err != nil {
			t.Fatal(err)
		}
		c = out
		// IDs are new each time, and only the order within one tab counts.
		same := c.Clone()
		for k := range same.Rules {
			same.Rules[k].ID = ""
		}
		for k := range same.PortForwards {
			same.PortForwards[k].ID = ""
		}
		for k := range same.NAT.OneToOne {
			same.NAT.OneToOne[k].ID = ""
		}
		for k := range same.NAT.Rules {
			same.NAT.Rules[k].ID = ""
		}
		for k := range same.DDNS {
			same.DDNS[k].ID = ""
		}
		slices.SortStableFunc(same.Rules, func(a, b config.Rule) int { return strings.Compare(a.Interface, b.Interface) })
		slices.SortFunc(same.VirtualIPs, func(a, b config.VirtualIP) int { return strings.Compare(a.Address, b.Address) })
		j, _ := json.Marshal(same)
		var n []string
		for _, x := range report.Counts {
			n = append(n, fmt.Sprintf("%s %d/%d", x.What, x.Done, x.Of))
		}
		if round == 0 {
			first, counts = string(j), n
			continue
		}
		if !slices.Equal(n, counts) {
			t.Errorf("counts %q\nwere %q", n, counts)
		}
		if string(j) != first {
			k := 0
			for k < len(j) && k < len(first) && j[k] == first[k] {
				k++
			}
			t.Errorf("changed at:\n%.300s\nwas:\n%.300s", j[max(0, k-100):], first[max(0, k-100):])
		}
	}
}
