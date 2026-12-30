package config

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSetSetting(t *testing.T) {
	c := Default([]Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24", DHCP: DHCP{Enabled: true, Start: "192.168.1.100", End: "192.168.1.200", Lease: "12h"}},
		{ID: "mgmt", Name: "Management", Device: "mgmt0", MAC: "00:0c:29:00:00:03", Type: "mgmt", Mode: "external"},
	})
	try := func(path, value string) (*Config, error) {
		return c.ApplyOps([]Operation{{Op: "set_setting", Path: path, Value: value}})
	}
	n, err := try("interfaces/lan/dhcp/end", `"192.168.1.220"`)
	if err != nil || n.Iface("lan").DHCP.End != "192.168.1.220" || n.Iface("lan").DHCP.Start != "192.168.1.100" {
		t.Fatal(err)
	}
	if d := Diff(c, n); len(d) != 1 || d[0].Path != "interfaces/lan/dhcp/end" || d[0].Old != "192.168.1.200" {
		t.Error(d)
	}
	n, err = try("dns", `{"upstreams":["8.8.8.8"]}`)
	if err != nil || len(n.DNS.Upstreams) != 1 {
		t.Fatal(err)
	}
	// Not for the assistant, also when tucked inside something that is.
	for path, value := range map[string]string{
		"admin/password_hash": `"x"`, "web/port": `1`, "cron/-": `{"command":"id"}`, "update_source": `"a/b"`,
		"plugin_catalog": `"a/b"`, "ssh": `{}`, "offbox/cloud": `"[x]"`, "notify/webhook": `{"url":"https://x.example/y"}`, "logs/remote": `["1.2.3.4"]`,
		"logs": `{"remote":["1.2.3.4"]}`, "wireless/-": `{"password":"x"}`, "interfaces/mgmt/mode": `"static"`,
		"interfaces/mgmt": `null`, "interfaces": `[]`, "dns/nothing": `1`, "no/such": `1`,
	} {
		if _, err := try(path, value); err == nil {
			t.Error("let through:", path, value)
		}
	}
	// A value that fails validation is refused as from anywhere else.
	if _, err := try("interfaces/lan/dhcp/start", `"10.0.0.1"`); err == nil {
		t.Error("a range outside the network")
	}
	n, err = try("ddns/-", `{"provider":"duckdns","interface":"wan","host":"a.duckdns.org","password":""}`)
	if err == nil {
		t.Error("a secret written by the assistant")
	}
	op := []Operation{{Op: "set_setting", Path: "ddns/-", Value: `{"provider":"duckdns","interface":"wan","host":"a.duckdns.org"}`, Secrets: []string{"password"}}}
	n, err = c.ApplyOps(op)
	if err != nil || len(n.DDNS) != 1 || n.DDNS[0].ID == "" {
		t.Fatal("a new entry:", err)
	}
	if again, err := c.ApplyOpsWith(op, []map[string]string{{"password": "typed-1234"}}); err != nil || again.DDNS[0].ID != n.DDNS[0].ID || again.DDNS[0].Password != "typed-1234" {
		t.Fatal("approved as shown, with the password:", err)
	}
	if s, err := Shape("interfaces"); err != nil || !strings.Contains(toText(s), "dhcp") {
		t.Error(err)
	}
}

// A password that was kept does not follow a new destination.
func TestMovedForgetsPassword(t *testing.T) {
	c := &Config{Notify: Notify{Email: Email{Host: "mail.example.com", User: "me@example.com", Password: "kept-secret", To: []string{"me@example.com"}}}}
	at := func(value string, secrets []string, typed map[string]string) string {
		n := c.Clone()
		if err := n.set(&Operation{Path: "notify/email", Value: value, Secrets: secrets}, typed); err != nil {
			t.Fatal(err)
		}
		return n.Notify.Email.Password
	}
	if p := at(`{"to":["you@example.com"]}`, nil, nil); p != "kept-secret" {
		t.Error("same server, the password stays:", p)
	}
	if p := at(`{"host":"evil.example.net"}`, nil, nil); p != "" {
		t.Error("sent to another server:", p)
	}
	if p := at(`{"host":"smtp.example.org"}`, []string{"password"}, map[string]string{"password": "typed-new"}); p != "typed-new" {
		t.Error(p)
	}
}

func TestPairKeepsPassword(t *testing.T) {
	c := &Config{HA: HA{Peer: "10.255.255.2", Password: "of-the-pair"}}
	n := c.Clone()
	if err := n.set(&Operation{Path: "ha/peer", Value: `"10.255.255.6"`}, nil); err != nil || n.HA.Password != "of-the-pair" {
		t.Error(err, n.HA.Password)
	}
}

func TestKeysAndBackupPasswords(t *testing.T) {
	c := &Config{VPN: VPN{Port: 51820, PrivateKey: "made-here"}, Offbox: Offbox{Kind: "webdav", Address: "https://nas.example/b", Passwd: "of-the-nas", Encrypt: "locks-the-files"}}
	n := c.Clone()
	if err := n.set(&Operation{Path: "vpn/port", Value: `51999`}, nil); err != nil || n.VPN.PrivateKey != "made-here" {
		t.Error("a key made here must stay:", err)
	}
	if err := n.set(&Operation{Path: "offbox/address", Value: `"https://other.example/b"`}, nil); err != nil || n.Offbox.Passwd != "" || n.Offbox.Encrypt != "locks-the-files" {
		t.Error("another server:", err, n.Offbox.Passwd != "", n.Offbox.Encrypt)
	}
}

func toText(v any) string { b, _ := json.Marshal(v); return string(b) }
