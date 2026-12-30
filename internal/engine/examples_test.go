package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"aisense/internal/config"
)

// What the assistant is given as examples must also pass the real nft. Needs a
// network namespace of its own: AISENSE_NFT=1 unshare -rn go test -run Examples
func TestExamplesWithNft(t *testing.T) {
	if os.Getenv("AISENSE_NFT") == "" {
		t.Skip("needs nft in a namespace")
	}
	d := t.TempDir()
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
		{ID: "opt1", Name: "OPT1", Device: "opt1", MAC: "00:0c:29:00:00:03", Type: "lan", Mode: "static", Address: "10.255.255.1/30"},
	})
	for k, m := range []string{"00:0c:29:00:00:09", "00:0c:29:00:00:0a", "00:0c:29:00:00:0b"} {
		c.Cards = append(c.Cards, config.Card{MAC: m, Device: []string{"port1", "port2", "port3"}[k]})
	}
	b, _ := json.Marshal(c)
	p := Paths{Config: filepath.Join(d, "c.json"), State: d, Dnsmasq: filepath.Join(d, "d"), Netplan: filepath.Join(d, "n"), PPPoE: filepath.Join(d, "p")}
	os.WriteFile(p.Config, b, 0o600)
	e, err := New(p, Exec, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	all := c
	for _, s := range config.Assistable {
		o, ok := config.Examples[s]
		if !ok {
			continue
		}
		o.Op = "set_setting"
		n, err := c.ApplyOps([]config.Operation{o})
		if err == nil {
			err = e.Check(n)
		}
		if err != nil {
			t.Errorf("%s: %v", s, err)
		}
		// And all that goes together, for looking at the pages filled in.
		if more, err := all.ApplyOps([]config.Operation{o}); err == nil && e.Check(more) == nil {
			all = more
		} else {
			t.Logf("not together with the ones before: %s: %v", s, err)
		}
	}
	if out := os.Getenv("AISENSE_EXAMPLES"); out != "" {
		b, _ := json.Marshal(all)
		os.WriteFile(out, b, 0o600)
	}
}
