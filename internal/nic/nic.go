// Package nic finds physical network cards and proposes WAN/LAN roles.
package nic

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

type Card struct {
	WiFi    bool
	Name    string
	System  string // the name the machine itself gives the card, such as enp1s0
	MAC     string
	Driver  string
	Path    string // hardware location, used for a stable order
	Carrier bool
	Addr    netip.Prefix // current global IPv4, if any
	Dynamic bool         // Addr came from DHCP
	Gateway netip.Addr   // set when this card carries the default route
	Metric  int          // of that default route
	SSH     bool         // an SSH session is using Addr right now
	Problem string       // why the card cannot be used; empty if usable
}

func (c Card) Default() bool { return c.Gateway.IsValid() }

type ipLink struct {
	Ifname   string `json:"ifname"`
	Address  string `json:"address"`
	Permaddr string `json:"permaddr"`
	AddrInfo []struct {
		Family    string `json:"family"`
		Local     string `json:"local"`
		Prefixlen int    `json:"prefixlen"`
		Scope     string `json:"scope"`
		Dynamic   bool   `json:"dynamic"`
	} `json:"addr_info"`
}

type ipRoute struct {
	Dst     string `json:"dst"`
	Gateway string `json:"gateway"`
	Dev     string `json:"dev"`
	Metric  int    `json:"metric"`
}

// Detect reads the cards of the running system.
func Detect() ([]Card, error) {
	links, err := exec.Command("ip", "-j", "addr", "show").Output()
	if err != nil {
		return nil, fmt.Errorf("ip addr: %w", err)
	}
	routes, err := exec.Command("ip", "-j", "-4", "route", "show", "default").Output()
	if err != nil {
		return nil, fmt.Errorf("ip route: %w", err)
	}
	cards, err := parse("/sys/class/net", links, routes)
	if err != nil {
		return nil, err
	}
	// Only used for warnings and tie-breaking, so a missing ss is not fatal.
	conns, _ := exec.Command("ss", "-Htn", "state", "established", "sport = :22").Output()
	markSSH(cards, string(conns))
	for i := range cards {
		out, _ := exec.Command("udevadm", "info", "-q", "property", "/sys/class/net/"+cards[i].Name).Output()
		cards[i].System = systemName(string(out), cards[i].Name)
	}
	return cards, nil
}

// systemName is what the card would be called if nobody renamed it, in the
// order systemd itself chooses. now is used where the machine has no such name.
func systemName(udev, now string) string {
	v := map[string]string{}
	for _, l := range strings.Split(udev, "\n") {
		k, val, _ := strings.Cut(l, "=")
		v[k] = val
	}
	for _, k := range []string{"ID_NET_NAME_ONBOARD", "ID_NET_NAME_SLOT", "ID_NET_NAME_PATH"} {
		if n := v[k]; n != "" && len(n) <= 15 {
			return n
		}
	}
	return now
}

// markSSH reads ss output, whose third column is the local address. With a
// dual-stack sshd that looks like [::ffff:192.168.1.5]:22.
func markSSH(cards []Card, ss string) {
	for _, l := range strings.Split(ss, "\n") {
		f := strings.Fields(l)
		if len(f) < 4 {
			continue
		}
		ap, err := netip.ParseAddrPort(f[2])
		if err != nil {
			continue
		}
		for i := range cards {
			if cards[i].Addr.IsValid() && cards[i].Addr.Addr() == ap.Addr().Unmap() {
				cards[i].SSH = true
			}
		}
	}
}

func parse(sys string, linksJSON, routesJSON []byte) ([]Card, error) {
	var links []ipLink
	if err := json.Unmarshal(linksJSON, &links); err != nil {
		return nil, err
	}
	var routes []ipRoute
	if len(strings.TrimSpace(string(routesJSON))) > 0 {
		if err := json.Unmarshal(routesJSON, &routes); err != nil {
			return nil, err
		}
	}
	sort.SliceStable(routes, func(a, b int) bool { return routes[a].Metric < routes[b].Metric })
	var cards []Card
	seen := map[string]int{}
	for _, l := range links {
		dir := filepath.Join(sys, l.Ifname)
		// Only real (or hypervisor-provided) cards have a device link; bridges,
		// VLANs, veth, tunnels and loopback do not.
		dev, err := filepath.EvalSymlinks(filepath.Join(dir, "device"))
		if err != nil || read(dir, "type") != "1" {
			continue
		}
		c := Card{Name: l.Ifname, MAC: strings.ToLower(l.Address), Path: dev, Carrier: read(dir, "carrier") == "1"}
		if _, err := os.Stat(filepath.Join(dir, "phy80211")); err == nil {
			c.WiFi = true
		}
		if l.Permaddr != "" {
			c.MAC = strings.ToLower(l.Permaddr)
		}
		if d, err := filepath.EvalSymlinks(filepath.Join(dir, "device", "driver")); err == nil {
			c.Driver = filepath.Base(d)
		}
		if read(dir, "addr_assign_type") == "1" {
			c.Problem = "random MAC, changes at every boot"
		}
		if c.MAC == "" || c.MAC == "00:00:00:00:00:00" {
			c.Problem = "no MAC address"
		}
		for _, a := range l.AddrInfo {
			if a.Family == "inet" && a.Scope == "global" && !c.Addr.IsValid() {
				if ip, err := netip.ParseAddr(a.Local); err == nil {
					c.Addr, c.Dynamic = netip.PrefixFrom(ip, a.Prefixlen), a.Dynamic
				}
			}
		}
		for _, r := range routes {
			if r.Dev == l.Ifname && r.Gateway != "" {
				c.Gateway, _ = netip.ParseAddr(r.Gateway)
				c.Metric = r.Metric
				break
			}
		}
		if k, dup := seen[c.MAC]; dup {
			c.Problem = "same MAC as " + cards[k].Name
			cards[k].Problem = "same MAC as " + c.Name
		}
		seen[c.MAC] = len(cards)
		cards = append(cards, c)
	}
	sort.SliceStable(cards, func(a, b int) bool { return cards[a].Path < cards[b].Path })
	return cards, nil
}

func read(dir, f string) string {
	b, _ := os.ReadFile(filepath.Join(dir, f))
	return strings.TrimSpace(string(b))
}

// Usable filters out cards that cannot be pinned by MAC, and enforces the
// two-card minimum.
func Usable(cards []Card) ([]Card, error) {
	var out []Card
	for _, c := range cards {
		if c.Problem == "" && !c.WiFi { // Wi-Fi needs more settings than setup asks for
			out = append(out, c)
		}
	}
	if len(out) < 2 {
		return out, fmt.Errorf("AiSense needs at least 2 usable network cards (1 WAN, 1 LAN), this machine has %d", len(out))
	}
	return out, nil
}

// Auto picks WAN and LAN: WAN is the card with the default route (then one
// with a DHCP address, then one with a cable, then the first). If several have
// a default route, the lowest metric wins, then the card not carrying the
// admin's SSH session. With three or more cards, the card carrying SSH becomes
// the management card (mgmt, else -1), provided another card can be the WAN.
// LAN is the first remaining card with a cable, else the
// first remaining one.
func Auto(cards []Card) (wan, lan, mgmt int) {
	mgmt = -1
	if len(cards) >= 3 {
		for i := range cards {
			for j := range cards {
				if mgmt < 0 && i != j && cards[i].SSH && cards[j].Default() {
					mgmt = i
				}
			}
		}
	}
	score := func(c Card) int {
		switch {
		case c.Default():
			return 3
		case c.Dynamic:
			return 2
		case c.Carrier:
			return 1
		}
		return 0
	}
	if mgmt == 0 {
		wan = 1
	}
	for i := range cards {
		if i == mgmt {
			continue
		}
		a, b := cards[i], cards[wan]
		if score(a) > score(b) || (score(a) == score(b) && a.Default() &&
			(a.Metric < b.Metric || (a.Metric == b.Metric && b.SSH && !a.SSH))) {
			wan = i
		}
	}
	lan = -1
	for i := range cards {
		if i != wan && i != mgmt && (lan < 0 || (cards[i].Carrier && !cards[lan].Carrier)) {
			lan = i
		}
	}
	return wan, lan, mgmt
}

// Find resolves a card given by name or MAC.
func Find(cards []Card, s string) (int, error) {
	for i, c := range cards {
		if c.Name == s || c.MAC == strings.ToLower(s) {
			return i, nil
		}
	}
	return -1, fmt.Errorf("card %q not found", s)
}

// FreeLAN returns a gateway address whose /24 does not overlap the given subnets.
func FreeLAN(used ...netip.Prefix) string {
	for _, n := range []int{1, 10, 20, 50} {
		p := netip.PrefixFrom(netip.AddrFrom4([4]byte{192, 168, byte(n), 1}), 24)
		if !slices.ContainsFunc(used, p.Overlaps) {
			return p.String()
		}
	}
	return "10.99.0.1/24"
}
