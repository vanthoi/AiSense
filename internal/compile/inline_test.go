package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestInline(t *testing.T) {
	c := &config.Config{Version: 1, Hostname: "fw", Admin: config.Admin{User: "admin", PasswordHash: "x"}, Web: config.Web{Port: 8443}, Interfaces: []config.Interface{
		{ID: "wan", Device: "eth0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "eth1", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
		{ID: "mgmt", Device: "eth2", Type: "mgmt", Mode: "external"},
	}}
	out, err := Nftables(c, nil)
	if err != nil || strings.Contains(out, "queue") {
		t.Fatal("queued without a plugin that asks for it", err)
	}
	out, err = Nftables(c, nil, Overlay{IPS: true, Queues: 4})
	if err != nil || !strings.Contains(out, "iifname @ips_gate counter queue flags bypass,fanout to 0-3") || !strings.Contains(out, "set ips_gate") {
		t.Fatal(err, out)
	}
	if strings.Contains(out, "0x20000000") {
		t.Fatal("the whole of every connection is inspected unless asked otherwise")
	}
	start, err := Nftables(c, nil, Overlay{IPS: true, Queues: 2, Start: true})
	if err != nil || !strings.Contains(start, "ct mark & 0x20000000 != 0 accept") || strings.Index(start, "ct mark & 0x20000000") > strings.Index(start, "iifname @ips_gate") {
		t.Fatal(err, start)
	}
	if got := InlineCards(c, Overlay{IPS: true}); len(got) != 1 || got[0] != "eth1" {
		t.Fatal("the LAN when no card is named:", got)
	}
	if got := InlineCards(c, Overlay{IPS: true, Cards: []string{"eth0", "gone"}}); len(got) != 1 || got[0] != "eth0" {
		t.Fatal(got)
	}
}

func TestInlineGateIsNoChange(t *testing.T) {
	empty := "\tset ips_gate {\n\t\ttype ifname\n\t\tflags timeout\n\t}"
	open := "\tset ips_gate {\n\t\ttype ifname\n\t\tflags timeout\n\t\telements = { \"eth1\" timeout 10s }\n\t}"
	if StripDynamic(open) != StripDynamic(empty) {
		t.Fatal(StripDynamic(open))
	}
}
