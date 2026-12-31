package main

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/i18n"
	"aisense/internal/nic"
	"aisense/internal/users"
)

var stdin = bufio.NewReader(os.Stdin)

func ask(q, def string) (string, error) {
	q = i18n.T(q)
	if def != "" {
		q += " [" + def + "]"
	}
	fmt.Print(q + ": ")
	s, err := stdin.ReadString('\n')
	if s = strings.TrimSpace(s); s == "" {
		if err != nil {
			return "", errors.New("could not read an answer; use --auto --yes to run without questions")
		}
		return def, nil
	}
	return s, nil
}

func yes(q string, def bool) (bool, error) {
	d := map[bool]string{true: "Y", false: "N"}[def]
	s, err := ask(i18n.T(q)+i18n.T(" (Y = yes, N = no)"), d)
	return strings.HasPrefix(strings.ToLower(s), "c") || strings.HasPrefix(strings.ToLower(s), "y"), err
}

func askPassword() (string, error) {
	echo := func(on string) {
		c := exec.Command("stty", on)
		c.Stdin = os.Stdin
		c.Run()
	}
	for {
		echo("-echo")
		a, err := ask("Web admin password (at least 10 characters, Enter to generate one)", "")
		fmt.Print("\n")
		if err == nil && a != "" {
			var b string
			b, err = ask("Repeat the password", "")
			fmt.Print("\n")
			if err == nil && a != b {
				echo("echo")
				sayln("The two entries do not match.")
				continue
			}
		}
		echo("echo")
		if err != nil {
			return "", err
		}
		if a == "" {
			return generated()
		}
		h, err := users.Hash(a)
		if err == nil {
			return h, nil
		}
		sayln(err.Error())
	}
}

func generated() (string, error) {
	p := rand.Text()[:16]
	say("\n  Admin password (shown only once): %s\n\n", p)
	return users.Hash(p)
}

func printCards(cards []nic.Card) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, i18n.T("  #\tCARD\tMAC\tDRIVER\tCABLE\tIPv4\tNOTE"))
	for i, c := range cards {
		link, addr, note := "no", "-", c.Problem
		if c.Carrier {
			link = "yes"
		}
		if c.Addr.IsValid() {
			addr = c.Addr.String()
		}
		if note == "" && c.Default() {
			note = "has the default route"
		}
		if c.SSH {
			note = strings.TrimPrefix(i18n.T(note)+i18n.T(", you are connected by SSH through this card"), ", ")
		}
		fmt.Fprintf(w, "  %d\t%s\t%s\t%s\t%s\t%s\t%s\n", i+1, c.Name, c.MAC, c.Driver, i18n.T(link), addr, i18n.T(note))
	}
	w.Flush()
}

// pick asks for a card. def < 0 makes the role optional, with 0 for "none".
func pick(cards []nic.Card, role string, def int, taken ...int) (int, error) {
	for {
		s, err := ask(fmt.Sprintf("Card for %s (number, name or MAC)", role), strconv.Itoa(def+1))
		if err != nil {
			return 0, err
		}
		if s == "0" && def < 0 {
			return -1, nil
		}
		i, err := strconv.Atoi(s)
		if i--; err != nil {
			i, err = nic.Find(cards, s)
		}
		switch {
		case err != nil || i < 0 || i >= len(cards):
			sayln("Invalid choice.")
		case slices.Contains(taken, i):
			sayln("This card already has another role.")
		default:
			return i, nil
		}
	}
}

func setup(args []string) error {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	auto := fs.Bool("auto", false, "pick WAN (the card with the default route) and LAN automatically")
	wanSel := fs.String("wan", "", "WAN card, by name or MAC")
	lanSel := fs.String("lan", "", "LAN card, by name or MAC")
	mgmtSel := fs.String("mgmt", "", "SSH/web management card (optional, needs 3 cards), by name or MAC")
	lanIP := fs.String("lan-ip", "", "LAN address, for example 192.168.1.1/24")
	wanAdmin := fs.String("wan-admin", "", "yes|no: open SSH and the admin page on WAN")
	noAsk := fs.Bool("yes", false, "ask nothing, use defaults")
	dry := fs.Bool("dry-run", false, "only print the files that would be written")
	root := fs.String("root", "/", "root directory to write to (for testing)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *root == "/" && !*dry && os.Geteuid() != 0 {
		return errors.New("root is required: sudo aisense setup")
	}
	all, err := nic.Detect()
	if err != nil {
		return err
	}
	sayln("Network cards found:")
	printCards(all)
	fmt.Print("\n")
	cards, err := nic.Usable(all)
	if err != nil {
		return err
	}
	if len(cards) != len(all) {
		sayln("Usable cards:")
		printCards(cards)
	}

	at := func(p string) string { return filepath.Join(*root, p) }
	paths := engine.DefaultPaths()
	var old *config.Config
	if b, err := os.ReadFile(at(paths.Config)); err == nil {
		if old, err = config.Parse(b); err != nil {
			return fmt.Errorf("%s: %w", paths.Config, err)
		}
	}
	// Settings of an installation that was removed: with all their cards still
	// here they are used as they are, VLANs and all.
	asIs := old != nil && *wanSel == "" && *lanSel == "" && *mgmtSel == "" && *lanIP == "" && allPresent(old, all)
	var r roles
	var c *config.Config
	if asIs {
		sayln("Existing configuration found, and all its network cards are here: everything is kept as it was.")
		r, c, err = rolesOf(old, cards), old, old.Validate()
	} else {
		if old != nil {
			sayln("Existing configuration found: rules, aliases, DHCP and the password are kept; only the cards are assigned again.")
		}
		if r, err = choose(cards, *auto, *noAsk, *wanSel, *lanSel, *mgmtSel); err != nil {
			return err
		}
		c, err = build(cards, r, *lanIP, *noAsk, old)
	}
	if err != nil {
		return err
	}

	overWAN := r.wan >= 0 && cards[r.wan].SSH
	for i, card := range cards {
		if asIs {
			break
		}
		if !card.SSH || i == r.wan || i == r.mgmt {
			continue
		}
		if l := c.Iface("lan"); i != r.lan {
			say("\nWARNING: you are connected by SSH through %s (%s). This card is neither WAN nor LAN, so the connection will be lost after the reboot.\n", card.Name, card.Addr.Addr())
		} else if p, err := netip.ParsePrefix(l.Address); err != nil || p.Addr() != card.Addr.Addr() {
			say("\nWARNING: you are connected by SSH through %s. After the reboot its address becomes %s.\n", card.Addr.Addr(), l.Address)
		}
	}
	switch *wanAdmin {
	case "yes", "no":
		c.Web.WANAdmin = *wanAdmin == "yes"
	case "":
		if overWAN {
			sayln("\nYou are connected by SSH through the WAN card. Unless administration is open on WAN, you will lose the connection after the reboot.")
		}
		if *noAsk {
			if overWAN && !c.Web.WANAdmin {
				return errors.New("state it clearly: --wan-admin=yes or --wan-admin=no")
			}
		} else if c.Web.WANAdmin, err = yes("Open SSH and the admin page on WAN?", overWAN || c.Web.WANAdmin); err != nil {
			return err
		}
	default:
		return errors.New("--wan-admin only accepts yes or no")
	}

	sayln("\nCard assignment:")
	for _, i := range c.Interfaces {
		addr := i.Address
		if i.Mode != "static" {
			addr = map[string]string{"dhcp": "DHCP", "pppoe": "PPPoE", "external": "not configured"}[i.Mode]
		}
		if i.DHCP.Enabled {
			addr += ", DHCP server " + i.DHCP.Start + " to " + i.DHCP.End
		}
		fmt.Printf("  %-8s %-6s MAC %s  %s\n", i.Name, i.Device, i.MAC, i18n.T(addr))
	}
	sayAccess(c, cards, os.Getenv("SUDO_USER"))
	ruleset, err := compile.Nftables(c, nil)
	if err != nil {
		return err
	}
	files := map[string]string{paths.Netplan: compile.Netplan(c), paths.Dnsmasq: compile.Dnsmasq(c), paths.Ruleset(): ruleset}
	for _, i := range c.Interfaces {
		if i.MAC == "" {
			continue // a VLAN or bridge
		}
		n, s := compile.LinkFile(i.MAC, i.Device)
		files["/etc/systemd/network/"+n] = s
	}
	files["/etc/issue.d/aisense.issue"] = issue(c)
	if _, err := os.Stat(at("/etc/cloud")); err == nil {
		files["/etc/cloud/cloud.cfg.d/99-aisense-network.cfg"] = "# AiSense manages the network.\nnetwork: {config: disabled}\n"
	}
	if *dry {
		for p, s := range files {
			fmt.Printf("\n===== %s\n%s", p, s) // a file as it is, never translated
		}
		return nil
	}
	if !*noAsk {
		if ok, err := yes("\nWrite this configuration?", true); err != nil || !ok {
			return errors.Join(err, errors.New("cancelled, nothing was changed"))
		}
	}
	if c.Admin.PasswordHash == "" {
		if *noAsk {
			c.Admin.PasswordHash, err = generated()
		} else {
			c.Admin.PasswordHash, err = askPassword()
		}
		if err != nil {
			return err
		}
	}
	return install(at, paths, c, files)
}

// allPresent says whether this machine has every card the settings name.
func allPresent(c *config.Config, cards []nic.Card) bool {
	has := func(mac string) bool {
		return mac == "" || slices.ContainsFunc(cards, func(k nic.Card) bool { return strings.EqualFold(k.MAC, mac) })
	}
	for _, i := range c.Interfaces {
		if !has(i.MAC) {
			return false
		}
	}
	for _, k := range c.Cards {
		if !has(k.MAC) {
			return false
		}
	}
	return c.Iface("wan") != nil
}

// rolesOf finds the cards of WAN, LAN and management; -1 where there is none.
func rolesOf(c *config.Config, cards []nic.Card) roles {
	at := func(id string) int {
		i := c.Iface(id)
		if i == nil || i.MAC == "" {
			return -1
		}
		return slices.IndexFunc(cards, func(k nic.Card) bool { return strings.EqualFold(k.MAC, i.MAC) })
	}
	return roles{at("wan"), at("lan"), at("mgmt")}
}

// roles holds indexes into the card list; mgmt is -1 when there is none.
type roles struct{ wan, lan, mgmt int }

func choose(cards []nic.Card, auto, noAsk bool, wanSel, lanSel, mgmtSel string) (r roles, err error) {
	r.wan, r.lan, r.mgmt = nic.Auto(cards)
	if wanSel != "" || lanSel != "" || mgmtSel != "" {
		if wanSel == "" || lanSel == "" {
			return r, errors.New("both --wan and --lan are required")
		}
		r.mgmt = -1
		if r.wan, err = nic.Find(cards, wanSel); err != nil {
			return
		}
		if r.lan, err = nic.Find(cards, lanSel); err != nil {
			return
		}
		if mgmtSel != "" {
			if r.mgmt, err = nic.Find(cards, mgmtSel); err != nil {
				return
			}
		}
		if r.wan == r.lan || r.wan == r.mgmt || r.lan == r.mgmt {
			err = errors.New("each role needs a different card")
		}
		return
	}
	if auto || noAsk {
		return
	}
	line := i18n.T("Automatic choice") + ": WAN = " + cards[r.wan].Name + ", LAN = " + cards[r.lan].Name
	if r.mgmt >= 0 {
		line += i18n.T(", management (SSH) = ") + cards[r.mgmt].Name
	}
	fmt.Println(line)
	for {
		s, err := ask("Choose cards: (a) automatic, (m) by hand", "a")
		if err != nil {
			return r, err
		}
		switch strings.ToLower(s) {
		case "a", "auto":
			return r, nil
		case "m", "manual":
			return manual(cards, r)
		}
	}
}

func manual(cards []nic.Card, r roles) (roles, error) {
	free := func(taken ...int) int {
		for i := range cards {
			if !slices.Contains(taken, i) {
				return i
			}
		}
		return -1
	}
	var err error
	if r.wan, err = pick(cards, "WAN", r.wan); err != nil {
		return r, err
	}
	if r.lan == r.wan {
		r.lan = free(r.wan, r.mgmt)
		if r.lan < 0 {
			r.lan = free(r.wan)
		}
	}
	if r.lan, err = pick(cards, "LAN", r.lan, r.wan); err != nil || len(cards) < 3 {
		r.mgmt = -1
		return r, err
	}
	r.mgmt, err = pick(cards, "SSH/web management, 0 = none", -1, r.wan, r.lan)
	return r, err
}

func build(cards []nic.Card, r roles, lanIP string, noAsk bool, old *config.Config) (*config.Config, error) {
	w := cards[r.wan]
	wi := config.Interface{ID: "wan", Name: "WAN", Device: deviceName(w, "wan0"), MAC: w.MAC, Type: "wan", Mode: "dhcp", BlockPrivate: true, BlockBogons: true}
	if w.Addr.IsValid() && !w.Dynamic { // keep a static WAN address that already works
		wi.Mode, wi.Address = "static", w.Addr.String()
		if w.Default() {
			wi.Gateway = w.Gateway.String()
		}
	}
	li := config.Interface{ID: "lan", Name: "LAN", Device: deviceName(cards[r.lan], "lan0"), MAC: cards[r.lan].MAC, Type: "lan", Mode: "static"}
	if old != nil {
		if o := old.Iface("wan"); o != nil {
			wi = *o
			wi.Device, wi.MAC = deviceName(w, "wan0"), w.MAC
		}
		if o := old.Iface("lan"); o != nil {
			li = *o
			li.Device, li.MAC = deviceName(cards[r.lan], "lan0"), cards[r.lan].MAC
		}
	}
	// A DHCP address on the LAN card means that network already has a DHCP
	// server: a second one would hand out conflicting leases.
	l := cards[r.lan]
	var mgmtNet netip.Prefix
	if r.mgmt >= 0 {
		mgmtNet = cards[r.mgmt].Addr
	}
	foreignDHCP := l.Dynamic && l.Addr.IsValid()
	if lanIP == "" && li.Address == "" {
		lanIP = nic.FreeLAN(w.Addr, mgmtNet)
		if foreignDHCP && !l.Addr.Overlaps(w.Addr) && !l.Addr.Overlaps(mgmtNet) {
			lanIP = l.Addr.String()
		}
		if !noAsk {
			var err error
			if lanIP, err = ask("LAN address of the firewall", lanIP); err != nil {
				return nil, err
			}
		}
	}
	if lanIP != "" && lanIP != li.Address {
		p, err := netip.ParsePrefix(lanIP)
		if err != nil || !p.Addr().Is4() || p.Bits() > 29 || p.Bits() < 8 {
			return nil, fmt.Errorf("LAN address %q must look like 192.168.1.1/24, with a prefix from /8 to /29", lanIP)
		}
		if w.Addr.IsValid() && p.Overlaps(w.Addr) {
			return nil, fmt.Errorf("LAN network %s overlaps WAN network %s", p.Masked(), w.Addr.Masked())
		}
		if mgmtNet.IsValid() && p.Overlaps(mgmtNet) {
			return nil, fmt.Errorf("LAN network %s overlaps management network %s", p.Masked(), mgmtNet.Masked())
		}
		li.Mode, li.Address, li.DHCP = "static", lanIP, dhcpRange(p)
		if foreignDHCP && p.Overlaps(l.Addr) {
			li.DHCP.Enabled = false
			say("The network of LAN card %s already has another DHCP server, so the AiSense DHCP server is off. Turn it on in the DHCP page after stopping the other one.\n", l.Name)
		}
	}
	ifs := []config.Interface{wi, li}
	if r.mgmt >= 0 {
		m := cards[r.mgmt]
		mi := config.Interface{ID: "mgmt", Name: "Management", Type: "mgmt", Mode: "dhcp"}
		if m.Addr.IsValid() && !m.Dynamic {
			mi.Mode, mi.Address = "static", m.Addr.String()
		}
		if old != nil && old.Iface("mgmt") != nil {
			mi = *old.Iface("mgmt")
		}
		mi.Device, mi.MAC = deviceName(m, "mgmt0"), m.MAC
		ifs = append(ifs, mi)
	}
	// Only WAN, LAN and, if asked for, management are set up: the other ports
	// stay off until somebody adds them. Ones added earlier are kept.
	if old != nil {
		for _, o := range old.Interfaces {
			if o.Type != "lan" || o.ID == "lan" || o.Mode == "external" {
				continue
			}
			for i, c := range cards {
				if i != r.wan && i != r.lan && i != r.mgmt && strings.EqualFold(c.MAC, o.MAC) {
					o.Device = deviceName(c, o.ID)
					ifs = append(ifs, o)
				}
			}
		}
	}
	c := config.Default(ifs)
	if old != nil {
		if len(old.VLANs)+len(old.Bridges) > 0 {
			sayln("VLANs and bridges are removed, because the cards are assigned from scratch. Make them again on the web page.")
		}
		old.VLANs, old.Bridges, old.Cards = nil, nil, nil
		for i := range ifs {
			ifs[i].Port = ""
		}
		old.Interfaces = ifs
		c = old
	}
	c.Normalize()
	return c, c.Validate()
}

// deviceName is the card's own name; role stands in where none is known.
func deviceName(c nic.Card, role string) string {
	if c.System != "" {
		return c.System
	}
	return role
}

// dhcpRange hands out the upper half of the first 256 addresses, never the
// firewall's own address.
func dhcpRange(p netip.Prefix) config.DHCP {
	base := p.Masked().Addr().As4()
	size := 1 << min(32-p.Bits(), 8)
	at := func(off int) netip.Addr {
		b := base
		b[3] += byte(off)
		return netip.AddrFrom4(b)
	}
	lo, hi := size/2, size-2
	if size == 256 {
		lo, hi = 100, 200
	}
	if own := p.Addr(); !own.Less(at(lo)) && !at(hi).Less(own) {
		lo, hi = 2, size/2-1
		if own == at(lo) {
			lo++
		}
		if !own.Less(at(lo)) && !at(hi).Less(own) {
			return config.DHCP{Lease: "12h"} // unusual layout: leave DHCP off
		}
	}
	return config.DHCP{Enabled: true, Start: at(lo).String(), End: at(hi).String(), Lease: "12h"}
}

func writeJSON(path string, c *config.Config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return engine.WriteFile(path, b, 0o600)
}

func install(at func(string) string, paths engine.Paths, c *config.Config, files map[string]string) error {
	for _, d := range []string{filepath.Dir(paths.Config), paths.State} {
		if err := os.MkdirAll(at(d), 0o700); err != nil {
			return err
		}
	}
	if err := writeJSON(at(paths.Config), c); err != nil {
		return err
	}
	if err := os.Remove(at(filepath.Join(paths.State, "draft.json"))); err != nil && !os.IsNotExist(err) {
		return err
	}
	// Other netplan files refer to the old card names; keep them for uninstall.
	backup := at(filepath.Join(paths.State, "netplan-backup"))
	yamls, _ := filepath.Glob(at("/etc/netplan/*.yaml"))
	for _, y := range yamls {
		if filepath.Base(y) == filepath.Base(paths.Netplan) {
			continue
		}
		if err := os.MkdirAll(backup, 0o700); err != nil {
			return err
		}
		b, err := os.ReadFile(y)
		if err != nil {
			return err
		}
		if err := engine.WriteFile(filepath.Join(backup, filepath.Base(y)), b, 0o600); err != nil {
			return err
		}
		if err := os.Remove(y); err != nil {
			return err
		}
		say("Moved %s to %s\n", y, backup)
	}
	links, _ := filepath.Glob(at("/etc/systemd/network/10-aisense-*.link"))
	for _, l := range links {
		if err := os.Remove(l); err != nil {
			return err
		}
	}
	for p, s := range files {
		mode := os.FileMode(0o600)
		if strings.HasSuffix(p, ".link") || strings.HasSuffix(p, ".cfg") || strings.HasSuffix(p, ".issue") {
			mode = 0o644 // udev and cloud-init files are conventionally world-readable
		}
		if err := engine.WriteFile(at(p), []byte(s), mode); err != nil {
			return err
		}
	}
	sayln("Configuration written. It takes effect after a reboot.")
	return nil
}
