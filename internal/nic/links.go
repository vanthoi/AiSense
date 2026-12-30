package nic

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Link is a network device of any kind, as the kernel has it now.
type Link struct {
	Name   string
	MAC    string
	Kind   string // vlan, bridge...; "" for a card
	Tag    int    // of a VLAN
	Parent string // of a VLAN
	Master string // the bridge or bond it belongs to
	Mode   string // of a bond
	Ends   string // of a tunnel: "local remote"
}

func Links() ([]Link, error) {
	b, err := exec.Command("ip", "-d", "-j", "link", "show").Output()
	if err != nil {
		return nil, fmt.Errorf("ip link: %w", err)
	}
	return parseLinks(b)
}

func parseLinks(b []byte) ([]Link, error) {
	var l []struct {
		Ifname, Address, Link, Master string
		Linkinfo                      struct {
			Kind string `json:"info_kind"`
			Data struct {
				ID     int    `json:"id"`
				Mode   string `json:"mode"`  // of a bond
				Local  string `json:"local"` // of a tunnel
				Remote string `json:"remote"`
			} `json:"info_data"`
		} `json:"linkinfo"`
	}
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, err
	}
	var out []Link
	for _, x := range l {
		k := Link{Name: x.Ifname, MAC: strings.ToLower(x.Address), Kind: x.Linkinfo.Kind, Master: x.Master}
		if k.Kind == "bond" {
			k.Mode = x.Linkinfo.Data.Mode
		}
		if k.Kind == "gre" || k.Kind == "ipip" {
			k.Ends = x.Linkinfo.Data.Local + " " + x.Linkinfo.Data.Remote
		}
		if k.Kind == "vlan" {
			k.Tag, k.Parent = x.Linkinfo.Data.ID, x.Link
		}
		out = append(out, k)
	}
	return out, nil
}
