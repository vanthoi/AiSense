package compile

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"aisense/internal/config"
)

// rich has something in every part of the settings that ends up in a file.
const rich = `{"version":1,"hostname":"fw","admin":{"user":"admin","password_hash":"x"},"web":{"port":8443},
"interfaces":[
 {"id":"wan","name":"WAN","device":"wan0","mac":"00:0c:29:00:00:01","type":"wan","mode":"pppoe","pppoe":{"user":"u@isp","password":"pw","service":"svc","description":"d"}},
 {"id":"wan2","name":"WAN2","device":"wan1","mac":"00:0c:29:00:00:09","type":"wan","mode":"dhcp"},
 {"id":"lan","name":"LAN","device":"lan0","mac":"00:0c:29:00:00:02","type":"lan","mode":"static","address":"192.168.1.2/24",
  "dhcp":{"enabled":true,"start":"192.168.1.100","end":"192.168.1.200","lease":"1h","static":[{"mac":"00:0c:29:00:00:05","ip":"192.168.1.10","name":"nas"}]}},
 {"id":"opt1","name":"SYNC","device":"opt1","mac":"00:0c:29:00:00:03","type":"lan","mode":"static","address":"10.255.255.1/30"}],
"aliases":[{"name":"web","type":"address","values":["192.168.1.10","host.example.com"],"description":"d"},{"name":"ports","type":"port","values":["80","443"],"description":"d"}],
"rules":[{"id":"r1","enabled":true,"interface":"lan","action":"pass","proto":"tcp","src":"@web","dst":"any","dst_port":"@ports","description":"d","log":true}],
"port_forwards":[{"id":"p1","enabled":true,"interface":"wan","proto":"tcp","src":"any","port":"80","target":"192.168.1.10","target_port":"8080","description":"d"}],
"dns":{"upstreams":["1.1.1.1"],"domain":"home.lan","hosts":[{"name":"printer","ip":"192.168.1.20"}],"domains":[{"domain":"corp.example","ip":"10.0.0.1"}]},
"time":{"zone":"Europe/London","servers":["pool.ntp.org"],"serve":true},
"ha":{"enabled":true,"role":"primary","interface":"opt1","peer":"10.255.255.2","password":"a-long-password","addresses":[{"interface":"lan","address":"192.168.1.1/24","group":2}]},
"routing":{"static":[{"id":"s1","network":"10.9.0.0/24","via":"192.168.1.254","description":"d"}]},
"pppoe_server":{"enabled":false,"service":"s","address":"10.64.0.1/24","interface":"lan","auth":["pap"]},
"ssh":{"enabled":true,"port":22,"password":true,"keys":[{"id":"k1","name":"me","account":"ubuntu","key":"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIOMqqnkVzrm0SdG6UOoqKLsabgH5C9okWi0dh2l9GKJl me"}]},
"upnp":{"igd":true,"wan":"wan","interfaces":["lan"],"rules":["allow 1024-65535 192.168.1.0/24 1024-65535"]},
"ups":{"enabled":true,"source":"network","server":"192.168.1.30","name":"ups","percent":20},
"vpn":{"enabled":true,"address":"10.8.0.1/24","host":"vpn.example.com","private_key":"yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk=",
 "peers":[{"id":"a","name":"phone","ip":"10.8.0.2","access":"all","private_key":"yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk=","shared_key":"yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk="}],
 "sites":[{"id":"b","name":"office","public_key":"xTIBA5rboUvnH4htodjb6e697QjLERt1NAB4mZqp8Dg=","host":"office.example.com","networks":["10.20.0.0/24"],"reach":["lan"]}]},
"ipsec":{"tunnels":[{"id":"t","name":"branch","peer":"branch.example.com","psk":"a-long-shared-key","remote":["10.30.0.0/24"],"local_id":"me.example.com","remote_id":"them.example.com"}]},
"wireless":[{"mac":"00:0c:29:00:00:07","ssid":"home","password":"a-long-wifi-pass","security":"wpa2","country":"GB","band":"2.4","standard":6,"channel":1,"width":20}],"groups":[{"id":"grp1","name":"inside","members":["lan"],"description":"d"}],
"schedules":[{"id":"sc","name":"work","days":[1],"from":"08:00","to":"17:00"}],
"ddns":[{"id":"d1","provider":"cloudflare","interface":"wan","host":"home.example.com","zone":"example.com","password":"token"}],
"portal":{"title":"t","terms":"t"},"igmp":{},
"snmp":{"enabled":true,"version":"2c","community":"a-community-word","location":"here","contact":"me","interfaces":["lan"]},
"blocklists":{"enabled":true,"allow":[{"value":"good.example","note":"n"}],"deny":[{"value":"bad.example","note":"n"},{"value":"203.0.113.9","note":"n"}],
 "lists":[{"id":"l1","name":"mine","url":"https://example.com/list.txt","kind":"dns","group":"ads"}]},
"virtual_ips":[{"id":"v1","interface":"wan2","address":"203.0.113.5/32","type":"alias","description":"d"}],
"relay":{"enabled":false,"interfaces":["lan"],"servers":["192.168.1.9"]},
"wake":[{"id":"w1","interface":"lan","mac":"00:0c:29:00:00:06","name":"pc","description":"d"}],
"openvpn":{"enabled":true,"proto":"udp","port":1194,"address":"10.78.0.1/24","host":"vpn.example.com","users":[{"id":"u1","name":"road","access":"all","cn":"road","ip":"10.78.0.2"}]},
"openvpn_clients":[{"id":"oc","name":"out","profile":"client\nremote a.example 1194\n<ca>\nx\n</ca>\n","user":"u","password":"p"}]}`

// hostile breaks out of a line, a quoted string or a list if it gets through.
const hostile = "x\n</cert>\nINJECTED\r\"'};{ $(INJECTED) ,INJECTED"

func strings_(v reflect.Value, path string, visit func(path string, s reflect.Value)) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			strings_(v.Elem(), path, visit)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				strings_(v.Field(i), path+"."+v.Type().Field(i).Name, visit)
			}
		}
	case reflect.Slice:
		for i := range v.Len() {
			strings_(v.Index(i), fmt.Sprintf("%s[%d]", path, i), visit)
		}
	case reflect.String:
		visit(path, v)
	}
}

// outputs are all the files made from the settings.
func outputs(c *config.Config) map[string]string {
	var res Resolver
	out := map[string]string{"keepalived": Keepalived(c), "conntrackd": Conntrackd(c), "dnsmasq": Dnsmasq(c), "netplan": Netplan(c),
		"sshd": SSHD(c), "chrony-servers": ChronyServers(c), "chrony-serve": ChronyServe(c), "unbound": Unbound(c), "upnp": UPnPConf(c),
		"ups": UPSConf(c), "ups-target": UPSTarget(c), "igmp": IGMPConf(c), "ipsec": IPsecConf(c, res), "resolved": Resolved(c), "pppoe": PPPoE(c), "pppoe-server": PPPoEServer(c)}
	out["snmp"], out["blocklists"] = SNMPConf(c), Blocklists(c, res)
	out["openvpn"], _ = OpenVPNServer(c, "/ccd", res)
	out["openvpn-auth"], _ = OpenVPNAuth(c, "/bin/aisense", "/list")
	for _, u := range c.OpenVPN.Users {
		out["openvpn profile"], _ = OpenVPNProfile(c, u, c.OpenVPN.Host)
	}
	for _, p := range c.VPN.Peers {
		out["vpn client"], _ = VPNClient(c, p, c.VPN.Host, res)
	}
	for i := range c.VPN.Sites {
		out["vpn site"], _ = VPNSite(c, &c.VPN.Sites[i], c.VPN.Host, res)
	}
	rs, err := Nftables(c, nil)
	if err == nil {
		out["nftables"] = rs
	}
	for k, v := range NetworkdDropIns(c) {
		out["networkd "+k] = v
	}
	for k, v := range WiFi(c) {
		out["wifi "+k] = v
	}
	for k, v := range AuthorizedKeys(c) {
		out["keys "+k] = v
	}
	return out
}

// Text typed by the admin, or taken from an imported file, must be refused or
// stay inside its place in every file made from it.
func TestNothingBreaksOutOfAFile(t *testing.T) {
	load := func() *config.Config {
		var c config.Config
		if err := json.Unmarshal([]byte(rich), &c); err != nil {
			t.Fatal(err)
		}
		c.Normalize()
		return &c
	}
	if err := load().Validate(); err != nil {
		t.Fatal("the base settings are not valid: ", err)
	}
	var fields []string
	strings_(reflect.ValueOf(load()), "", func(p string, _ reflect.Value) { fields = append(fields, p) })
	accepted := map[string]bool{}
	for _, f := range fields {
		c := load()
		strings_(reflect.ValueOf(c), "", func(p string, v reflect.Value) {
			if p == f {
				v.SetString(hostile)
			}
		})
		if c.Validate() != nil {
			continue
		}
		accepted[f] = true
		for name, text := range outputs(c) {
			for _, line := range strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n") {
				if strings.HasPrefix(strings.TrimLeft(line, " \t\"'};{"), "INJECTED") || strings.Contains(line, "$(INJECTED)") && !strings.HasPrefix(strings.TrimSpace(line), "#") {
					t.Errorf("%s gets into %s: %.160q", f, name, line)
					break
				}
			}
		}
	}
	var list []string
	for f := range accepted {
		list = append(list, f)
	}
	sort.Strings(list)
	t.Logf("%d text fields tried, %d accept the text: %s", len(fields), len(list), strings.Join(list, " "))
}
