package engine

import (
	"slices"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/nic"
)

// A VLAN on the LAN card goes away with its interface, and one left behind is
// made again when it is wanted: else the card under it fails.
func TestClearCardVLAN(t *testing.T) {
	card := "00:11:22:33:44:55"
	without := &config.Config{Interfaces: []config.Interface{{ID: "lan", Device: "lan0", MAC: card}}}
	with := &config.Config{Interfaces: []config.Interface{{ID: "lan", Device: "lan0", MAC: card}, {ID: "opt1", Device: "lan0.20", Port: "vlan1"}},
		VLANs: []config.VLAN{{ID: "vlan1", Card: card, Tag: 20}}}
	for _, x := range []struct {
		name    string
		c, prev *config.Config
		gone    bool
	}{{"removed", without, with, true}, {"left behind", with, without, true}, {"kept", with, with, false}, {"not ours", without, without, false}} {
		var ran []string
		e := &Engine{running: x.prev, Links: func() ([]nic.Link, error) {
			return []nic.Link{{Name: "lan0", MAC: card}, {Name: "lan0.20", MAC: card, Kind: "vlan", Tag: 20, Parent: "lan0"}}, nil
		}}
		e.run = func(_ string, name string, args ...string) error {
			ran = append(ran, name+" "+strings.Join(args, " "))
			return nil
		}
		if err := e.clear(x.c, x.prev, []nic.Card{{Name: "lan0", MAC: card}}); err != nil {
			t.Fatal(err)
		}
		if slices.Contains(ran, "ip link del dev lan0.20") != x.gone {
			t.Error(x.name, ran)
		}
	}
}
