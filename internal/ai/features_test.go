package ai

import (
	"encoding/json"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/nic"
)

// Requests people make of the assistant, one for each core feature, written
// from what it is told (the shapes and hints) and nothing else: no id, no field
// it is told to leave out. Each must be taken as a proposal, go into the draft
// and pass the checks made before Apply.
var requests = []struct {
	ask     string
	ops     []string
	secrets string // field typed in by the administrator
}{
	{"guest VLAN on the LAN card", []string{
		set("vlans/-", `{"card":"00:0c:29:00:00:02","tag":20,"description":"Guests"}`),
		set("interfaces/-", `{"id":"opt1","name":"Guests","type":"lan","mode":"static","port":"vlan1","address":"192.168.20.1/24","dhcp":{"enabled":true,"start":"192.168.20.100","end":"192.168.20.200","lease":"12h"}}`),
		`{"op":"add_rule","position":"bottom","rule":{"enabled":true,"interface":"opt1","action":"pass","proto":"any","src":"opt1:net","src_port":"","dst":"any","dst_port":"","log":false,"description":"out"}}`}, ""},
	{"a second local network on a free card", []string{
		set("interfaces/-", `{"id":"opt1","name":"Office","type":"lan","mode":"static","mac":"00:0c:29:00:00:09","address":"192.168.30.1/24"}`)}, ""},
	{"a second Internet line on a free card", []string{
		set("interfaces/-", `{"id":"wan2","name":"WAN2","type":"wan","mode":"dhcp","mac":"00:0c:29:00:00:09","block_private":true}`),
		set("routing", `{"groups":[{"id":"gw1","name":"both","members":[{"wan":"wan","tier":1},{"wan":"wan2","tier":2}]}],"default":"gw1"}`)}, ""},
	{"the Internet line uses PPPoE", []string{set("interfaces/wan/pppoe", `{"user":"abc@isp"}`), set("interfaces/wan", `{"mode":"pppoe"}`)}, "password"},
	{"always the same address for the printer", []string{set("interfaces/lan/dhcp", `{"static":[{"mac":"00:11:22:33:44:55","ip":"192.168.1.60","name":"printer"}]}`)}, ""},
	{"a name for the NAS", []string{set("dns", `{"hosts":[{"name":"nas","ip":"192.168.1.10"}]}`)}, ""},
	{"open the camera to the Internet", []string{`{"op":"add_port_forward","port_forward":{"enabled":true,"interface":"wan","proto":"tcp","src":"any","port":"8080","target":"192.168.1.10","target_port":"80","description":"camera"}}`}, ""},
	{"block a machine in work hours", []string{
		set("schedules/-", `{"name":"work","days":[1,2,3,4,5],"from":"08:00","to":"17:00"}`),
		set("rules/-", `{"enabled":true,"interface":"lan","action":"block","proto":"any","src":"192.168.1.50","dst":"any","schedule":"work","description":"work hours"}`)}, ""},
	{"limit the speed of one machine", []string{set("limits/-", `{"name":"kid","target":"192.168.1.60","down":10,"up":5}`)}, ""},
	{"share the line fairly", []string{set("shaper/-", `{"interface":"wan","down":90,"up":45}`)}, ""},
	{"a WireGuard VPN for my phone", []string{set("vpn", `{"enabled":true,"address":"10.8.0.1/24","peers":[{"name":"phone","access":"all"}]}`)}, ""},
	{"join the other office with WireGuard", []string{set("vpn", `{"enabled":true,"address":"10.8.0.1/24","sites":[{"name":"branch","host":"branch.example.com","public_key":"xTIBA5rboUvnH4htodjb6e697QjLERt1NAB4mZqp8Dg=","networks":["192.168.50.0/24"],"reach":["lan"]}]}`)}, ""},
	{"an OpenVPN server with one user", []string{set("openvpn", `{"enabled":true,"address":"10.9.0.1/24","users":[{"name":"anh","access":"home"}]}`)}, ""},
	{"IKEv2 for phones", []string{set("ipsec/mobile/users/-", `{"name":"anh"}`), set("ipsec/mobile", `{"enabled":true,"network":"10.10.0.0/24","access":"home","host":"vpn.example.com"}`)}, "password"},
	{"an IPsec tunnel to another firewall", []string{set("ipsec/tunnels/-", `{"name":"branch","peer":"203.0.113.7","remote":["192.168.60.0/24"]}`)}, "psk"},
	{"Wi-Fi from the card of this machine", []string{
		set("wireless/-", `{"mac":"00:0c:29:00:00:0b","ssid":"Home","security":"wpa2","band":"2.4","channel":6,"country":"VN","width":20,"standard":6}`),
		set("interfaces/-", `{"id":"opt1","name":"Wifi","type":"lan","mode":"static","mac":"00:0c:29:00:00:0b","address":"192.168.40.1/24"}`)}, "password"},
	{"two free cards as one switch", []string{set("bridges/-", `{"members":["00:0c:29:00:00:09","00:0c:29:00:00:0a"]}`)}, ""},
	{"two cables for one line", []string{set("laggs/-", `{"mode":"failover","members":["00:0c:29:00:00:09","00:0c:29:00:00:0a"]}`)}, ""},
	{"a sign-in page for guests", []string{set("portal", `{"enabled":true,"interfaces":["lan"],"accept":true,"title":"Guests","hours":8}`)}, ""},
	{"a route to another network", []string{set("routing/static/-", `{"network":"10.50.0.0/16","via":"192.168.1.254"}`)}, ""},
	{"block ads for everyone", []string{set("blocklists", `{"enabled":true,"lists":[{"id":"ads1","name":"ads","url":"https://example.com/ads.txt","kind":"dns"}]}`)}, ""},
	{"mail me when something happens", []string{set("notify/email", `{"enabled":true,"host":"smtp.example.com","user":"me@example.com","to":["me@example.com"]}`)}, "password"},
	{"tell me on Telegram", []string{set("notify/telegram", `{"enabled":true,"chat":"123456789"}`)}, "token"},
	{"keep backups on another machine", []string{set("offbox", `{"enabled":true,"kind":"sftp","address":"192.168.1.10","user":"backup"}`)}, "encrypt"},
	{"a name that follows my address", []string{set("ddns/-", `{"provider":"noip","interface":"wan","host":"nha.example.com","user":"me"}`)}, "password"},
	{"games open their own ports", []string{set("upnp", `{"igd":true,"interfaces":["lan"]}`)}, ""},
	{"a monitoring program reads this firewall", []string{set("snmp", `{"enabled":true,"user":"monitor","interfaces":["lan"]}`)}, "password,privacy"},
	{"leave with another public address", []string{
		set("virtual_ips/-", `{"interface":"wan","address":"203.0.113.10/32"}`),
		set("nat", `{"outbound":"hybrid","rules":[{"enabled":true,"interface":"wan","src":"192.168.1.10","dst":"any","to":"203.0.113.10"}]}`)}, ""},
	{"one public address for the server", []string{set("virtual_ips/-", `{"interface":"wan","address":"203.0.113.11/32"}`), set("nat/one_to_one/-", `{"enabled":true,"interface":"wan","external":"203.0.113.11","internal":"192.168.1.20"}`)}, ""},
	{"IPv6 for the LAN", []string{set("interfaces/wan", `{"ipv6":{"mode":"dhcp"}}`), set("interfaces/lan", `{"ipv6":{"mode":"track","server":true,"start":"::1000","end":"::1fff","ra":{"mode":"managed"}}}`)}, ""},
	{"other DNS servers", []string{set("dns", `{"upstreams":["8.8.8.8","8.8.4.4"]}`)}, ""},
	{"attack protection, stricter", []string{set("protect", `{"scan_ports":10,"ban_minutes":120}`)}, ""},
	{"name this firewall", []string{set("hostname", `"office"`)}, ""},
	{"turn off card offloading", []string{set("offload", `{"no_tso":true}`)}, ""},
	{"wake a computer", []string{set("wake/-", `{"interface":"lan","mac":"00:11:22:33:44:55","name":"pc"}`)}, ""},
	{"a PPPoE server for tenants", []string{set("pppoe_server", `{"enabled":true,"interface":"lan","address":"10.20.0.1/24","auth":["mschap2"]}`)}, ""},
	{"keep logs for a month", []string{set("logs", `{"days":30,"max_mb":500}`)}, ""},
	{"tune for slow links", []string{set("advanced", `{"optimization":"conservative"}`)}, ""},
	{"allow more connections", []string{set("max_states", `200000`)}, ""},
	{"log what is blocked by default", []string{set("log_default_deny", `true`)}, ""},
	{"back up on its own", []string{set("auto_backup", `{"minutes":60,"keep":20}`)}, ""},
	{"restart a service that stops", []string{set("watchdog", `{"seconds":30}`)}, ""},
	{"pass address requests to a server", []string{
		set("interfaces/-", `{"id":"opt1","name":"Office","type":"lan","mode":"static","mac":"00:0c:29:00:00:09","address":"192.168.30.1/24"}`),
		set("relay", `{"enabled":true,"interfaces":["opt1"],"servers":["192.168.1.10"]}`)}, ""},
	{"the same for IPv6, off", []string{set("relay6", `{"enabled":false}`)}, ""},
	{"a GRE tunnel", []string{set("tunnels/-", `{"kind":"gre","local":"192.168.1.1","remote":"203.0.113.7"}`)}, ""},
	{"rules for two networks at once", []string{
		set("interfaces/-", `{"id":"opt1","name":"Office","type":"lan","mode":"static","mac":"00:0c:29:00:00:09","address":"192.168.30.1/24"}`),
		set("groups/-", `{"name":"inside","members":["lan","opt1"]}`)}, ""},
	{"a proxy for TV multicast", []string{set("igmp", `{"enabled":true,"upstream":"wan","downstream":["lan"]}`)}, ""},
	{"shut down when the power fails", []string{set("ups", `{"enabled":true,"source":"network","server":"192.168.1.20","name":"ups","percent":20,"minutes":5}`)}, ""},
	{"tell my own program", []string{set("notify/webhook", `{"enabled":true}`)}, "url"},
	{"two machines, one stands in", []string{
		set("interfaces/-", `{"id":"opt1","name":"Sync","type":"lan","mode":"static","mac":"00:0c:29:00:00:09","address":"10.255.255.1/30"}`),
		set("ha", `{"enabled":true,"role":"primary","interface":"opt1","peer":"10.255.255.2","addresses":[{"interface":"lan","address":"192.168.1.254/24","group":1}]}`)}, "ha:password"},
	{"an alias for the cameras, and close them off", []string{
		`{"op":"set_alias","alias":{"name":"cameras","type":"address","values":["192.168.1.50"],"description":"cameras"}}`,
		set("rules/-", `{"enabled":true,"interface":"lan","action":"block","proto":"any","src":"@cameras","dst":"any","description":"no Internet for cameras"}`)}, ""},
	{"the clock of Vietnam", []string{set("time", `{"zone":"Asia/Ho_Chi_Minh","serve":true}`)}, ""},
}

// Removing and switching off what is there, by the ID the assistant has read.
func TestAssistantRemoves(t *testing.T) {
	a, e, _ := newAssistant(t)
	seed := []config.Operation{
		{Op: "set_alias", Alias: &config.Alias{Name: "cameras", Type: "address", Values: []string{"192.168.1.50"}}},
		{Op: "add_port_forward", PortForward: &config.PortForward{ID: "p1", Enabled: true, Interface: "wan", Proto: "tcp", Src: "any", Port: "8080", Target: "192.168.1.10"}},
		{Op: "add_rule", Rule: &config.Rule{ID: "r1", Enabled: true, Interface: "lan", Action: "block", Proto: "any", Src: "any", Dst: "203.0.113.9"}},
	}
	if err := e.ApplyOps(seed); err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"title":"T","explanation":"E","operations":[{"op":"set_rule_enabled","id":"r1","enabled":false},{"op":"delete_rule","id":"r1"},{"op":"delete_port_forward","id":"p1"},{"op":"delete_alias","id":"cameras"}]}`)
	if _, err := a.call("propose_changes", raw); err != nil {
		t.Fatal(err)
	}
	if err := a.Decide(a.View().Proposals[0].ID, true); err != nil {
		t.Fatal(err)
	}
	if d := e.Draft(); len(d.PortForwards) != 0 || len(d.Aliases) != 0 {
		t.Error(d.PortForwards, d.Aliases)
	}
}

// Every part of the settings the assistant may change has a request above. A new
// part added to AiSense fails here until it has one. openvpn_clients is made by
// pasting a profile on its page: the assistant only changes one that is there.
func TestEveryPartHasARequest(t *testing.T) {
	asked := map[string]bool{"openvpn_clients": true}
	for _, r := range requests {
		for _, s := range r.ops {
			var o config.Operation
			json.Unmarshal([]byte(s), &o)
			switch o.Op {
			case "set_setting":
				asked[strings.SplitN(o.Path, "/", 2)[0]] = true
			case "add_rule":
				asked["rules"] = true
			case "set_alias":
				asked["aliases"] = true
			case "add_port_forward":
				asked["port_forwards"] = true
			}
		}
	}
	for _, s := range config.Assistable {
		if !asked[s] {
			t.Error("no request tries", s)
		}
	}
}

// typedAt is the operation that asks for the secret: the first, but for HA,
// whose link has to be made before it.
func typedAt(secrets string) int {
	if secrets == "ha:password" {
		return 1
	}
	return 0
}

func set(path, value string) string {
	b, _ := json.Marshal(map[string]any{"op": "set_setting", "path": path, "value": value})
	return string(b)
}

func TestAssistantCoreFeatures(t *testing.T) {
	for _, r := range requests {
		t.Run(r.ask, func(t *testing.T) {
			a, e, _ := newAssistant(t)
			if err := e.ApplyOps([]config.Operation{{Op: "set_setting", Path: "interfaces/wan", Value: `{"mode":"dhcp"}`}}); err != nil {
				t.Fatal(err)
			}
			e.Cards = func() ([]nic.Card, error) {
				return []nic.Card{{Name: "wan0", MAC: "00:0c:29:00:00:01"}, {Name: "lan0", MAC: "00:0c:29:00:00:02"}, {Name: "ens40", MAC: "00:0c:29:00:00:09"},
					{Name: "ens41", MAC: "00:0c:29:00:00:0a"}, {Name: "wlp1s0", MAC: "00:0c:29:00:00:0b", WiFi: true}}, nil
			}
			var ops []config.Operation
			secrets := []map[string]string{}
			for i, s := range r.ops {
				var o config.Operation
				if err := json.Unmarshal([]byte(s), &o); err != nil {
					t.Fatal(err)
				}
				typed := map[string]string{}
				// The assistant names the field; the administrator types it.
				if r.secrets != "" && i == typedAt(r.secrets) {
					for _, f := range strings.Split(strings.TrimPrefix(r.secrets, "ha:"), ",") {
						o.Secrets = append(o.Secrets, f)
						typed[f] = "typed-Secret-12345"
						if f == "url" {
							typed[f] = "https://hooks.example.com/x"
						}
						if f == "token" {
							typed[f] = "123456:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw"
						}
					}
				}
				ops, secrets = append(ops, o), append(secrets, typed)
			}
			raw, _ := json.Marshal(map[string]any{"title": r.ask, "explanation": "x", "operations": ops})
			if _, err := a.call("propose_changes", raw); err != nil {
				t.Fatal("propose: ", err)
			}
			if err := a.Decide(a.View().Proposals[0].ID, true, secrets...); err != nil {
				t.Fatal("preview: ", err)
			}
			if err := e.Check(e.Draft()); err != nil {
				t.Fatal("apply: ", err)
			}
		})
	}
}
