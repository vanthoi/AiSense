package engine

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/nic"
	"aisense/internal/trace"
)

// Which card has which role. A card is known by its own MAC address, and gets
// the name the machine gave it (older installations: the name of its role). During a trial only the
// names of the running system change. The .link files, which give the names at
// boot, follow when the change is confirmed, so that a power cut in between
// starts with the confirmed assignment.

var (
	reOpt = regexp.MustCompile(`^opt[1-9][0-9]?$`)
	// Names AiSense gives; other devices are none of its business.
	reOwn = regexp.MustCompile(`^(wan0|wan[2-9]|lan0|mgmt0|opt[1-9][0-9]?|vlan[1-9][0-9]{0,2}|lagg[0-9]{1,2})$`)
)

func sameCards(a, b *config.Config) bool {
	if a == nil || b == nil || len(a.Interfaces) != len(b.Interfaces) {
		return false
	}
	for _, i := range a.Interfaces {
		if o := b.Iface(i.ID); o == nil || o.Device != i.Device || !strings.EqualFold(o.MAC, i.MAC) || o.Port != i.Port || o.Type != i.Type {
			return false
		}
	}
	return maps.Equal(a.CardNames(), b.CardNames()) && maps.Equal(a.Virtual(), b.Virtual()) && maps.Equal(a.Masters(), b.Masters())
}

// checkCards refuses an assignment that this machine cannot have.
func (e *Engine) checkCards(c *config.Config) error {
	if sameCards(c, e.running) {
		return nil
	}
	for _, i := range c.Interfaces {
		if o := e.running.Iface(i.ID); o != nil {
			if o.Device != i.Device && i.MAC == "" && o.MAC == "" && o.Port == i.Port || o.Type != i.Type {
				return fmt.Errorf("the kind and device name of interface %s cannot be changed, only its card", i.Name)
			}
		} else if err := newInterface(i); err != nil {
			return err
		}
		if i.MAC == "" && i.Port == "" {
			return fmt.Errorf("choose a network card for %s", i.Name)
		}
	}
	known, detected := e.running.CardNames(), false
	cable := map[string]bool{}
	for mac := range c.CardNames() {
		_, ok := known[mac]
		if w := c.WiFi(mac) != nil; ok && (w == (e.running.WiFi(mac) != nil)) {
			continue
		}
		if !detected {
			detected = true
			cards, err := e.Cards()
			if err != nil {
				return err
			}
			for _, k := range cards {
				if k.Problem == "" {
					known[k.MAC] = k.Name
				}
				cable[k.MAC] = !k.WiFi
			}
		}
		if wired, ok := cable[mac]; ok && wired == (c.WiFi(mac) != nil) {
			if wired {
				return fmt.Errorf("the network card with MAC %s has no Wi-Fi", mac)
			}
			return fmt.Errorf("set up the Wi-Fi card with MAC %s under Wireless first", mac)
		}
		if _, ok := known[mac]; !ok {
			return fmt.Errorf("this machine has no usable network card with MAC %s", mac)
		}
	}
	return nil
}

// kernelSignature describes a device as config.Virtual does.
func kernelSignature(l nic.Link, mac map[string]string, c *config.Config) string {
	if l.Kind == "gre" || l.Kind == "ipip" {
		return l.Kind + " " + l.Ends
	}
	if l.Kind == "bond" {
		return "bond " + l.Mode
	}
	if l.Kind != "vlan" {
		return l.Kind
	}
	s := fmt.Sprintf("vlan %d %s", l.Tag, mac[l.Parent])
	for _, i := range c.Interfaces { // its own MAC only counts where one is wanted
		if i.Device == l.Name && i.Port != "" && i.CloneMAC != "" || l.MAC != "" && mac["wire "+l.Parent] != "" && l.MAC != mac["wire "+l.Parent] {
			return s + " " + l.MAC
		}
	}
	return s
}

// clear takes away VLANs and bridges that c does not have or has differently,
// so that their names are free and systemd-networkd makes them again.
func (e *Engine) clear(c, prev *config.Config, cards []nic.Card) error {
	links, err := e.Links()
	if err != nil {
		return err
	}
	mac := map[string]string{}
	for _, k := range cards {
		mac[k.Name] = k.MAC
	}
	for _, l := range links {
		mac["wire "+l.Name] = l.MAC
	}
	want, names, masters := c.Virtual(), c.CardNames(), c.Masters()
	had := map[string]string{}
	if prev != nil {
		had = prev.Virtual()
	}
	gone := map[string]bool{}
	// VLANs first: the system takes one away together with what it sits on.
	links = slices.Clone(links)
	slices.SortStableFunc(links, func(a, b nic.Link) int {
		last := func(l nic.Link) int {
			if l.Kind == "vlan" {
				return 0
			}
			return 1
		}
		return last(a) - last(b)
	})
	for _, l := range links {
		// A VLAN on a card is named as pfSense does it (lan0.20), so what
		// says it is ours is a configuration that has it. One that is new to
		// this one and there already is made again: systemd-networkd fails the
		// card under a device it did not make.
		ours := reOwn.MatchString(l.Name) || l.Kind == "vlan" && (had[l.Name] != "" || want[l.Name] != "")
		left := l.Kind == "vlan" && prev != nil && had[l.Name] == ""
		if (l.Kind == "vlan" || l.Kind == "bridge" || l.Kind == "bond" || l.Kind == "gre" || l.Kind == "ipip") && ours && (left || want[l.Name] != kernelSignature(l, mac, c)) {
			if err := e.hangUpOn(l.Name); err != nil {
				return err
			}
			if err := e.run("", "ip", "link", "del", "dev", l.Name); err != nil {
				return err
			}
			gone[l.Name] = true
		}
	}
	for _, l := range links {
		name := l.Name
		if n := names[mac[l.Name]]; n != "" {
			name = n
		}
		if l.Master != "" && !gone[l.Master] && !gone[l.Name] && reOwn.MatchString(l.Master) && masters[name] != l.Master {
			if err := e.run("", "ip", "link", "set", "dev", l.Name, "nomaster"); err != nil {
				return err
			}
		}
	}
	return nil
}

// nameCards gives every card the name of its role in c. It returns the names
// that now belong to another card, and whether PPPoE has to connect again.
func (e *Engine) nameCards(c, prev *config.Config) (moved []string, redial bool, err error) {
	if e.paths.Networkd == "" || sameCards(c, prev) {
		return nil, false, nil
	}
	cards, err := e.Cards()
	if err != nil {
		if prev == nil { // at start: the names are nearly always right already
			trace.Errorf("checking the names of the network cards: %v", err)
			return nil, false, nil
		}
		return nil, false, err
	}
	if err := e.clear(c, prev, cards); err != nil {
		if prev == nil {
			trace.Errorf("checking VLANs and bridges: %v", err)
			return nil, false, nil
		}
		return nil, false, err
	}
	for _, w := range c.WANs() {
		if o := prev.Iface(w.ID); o != nil && w.Mode == "pppoe" && !w.Disabled && (w.Port != o.Port || c.Virtual()[w.Device] != prev.Virtual()[w.Device]) {
			redial = true
			if several(compile.PPPoE(c)) {
				if err := e.hangUp(w.L3()); err != nil {
					return nil, redial, err
				}
			}
		}
	}
	now := map[string]string{} // MAC to name
	used := map[string]string{}
	for _, k := range cards {
		if k.Problem == "" {
			now[k.MAC] = k.Name
		}
		used[k.Name] = k.MAC
	}
	type move struct{ from, to string }
	var moves []move
	leaving := map[string]bool{}
	names := c.CardNames()
	var before map[string]string
	if prev != nil {
		before = prev.CardNames()
	}
	for _, mac := range slices.Sorted(maps.Keys(names)) {
		from, ok := now[mac]
		if !ok {
			if e.restoring {
				log.Printf("WARNING: the network card with MAC %s for %s is gone; everything else is restored", mac, names[mac])
			} else if prev != nil && before[mac] != names[mac] {
				return nil, redial, fmt.Errorf("the network card with MAC %s for %s was not found", mac, names[mac])
			}
			continue // gone or unknown before already; the overview says so
		}
		if from != names[mac] {
			moves = append(moves, move{from, names[mac]})
			leaving[from] = true
		}
	}
	// A card without a role may still have a name that is needed.
	for _, m := range moves {
		if mac, ok := used[m.to]; ok && !leaving[m.to] {
			moves = append(moves, move{m.to, "free" + strings.ReplaceAll(mac, ":", "")[4:]})
			leaving[m.to] = true
		}
	}
	// Neither may a card keep the name of a VLAN or bridge: that could not be
	// made, and the role would silently stay on the card.
	for _, dev := range slices.Sorted(maps.Keys(c.Virtual())) {
		if mac, ok := used[dev]; ok && !leaving[dev] {
			moves = append(moves, move{dev, "free" + strings.ReplaceAll(mac, ":", "")[4:]})
			leaving[dev] = true
		}
	}
	quiet := func(dev string) error { // no traffic and no address under the old role
		e.logIf(e.run("", "ip", "addr", "flush", "dev", dev))
		return e.run("", "ip", "link", "set", "dev", dev, "down")
	}
	for mac := range before {
		if dev, ok := now[mac]; ok && names[mac] == "" && !leaving[dev] {
			if err := quiet(dev); err != nil {
				return nil, redial, err
			}
		}
	}
	if len(moves) == 0 {
		return nil, redial, nil
	}
	for _, w := range c.WANs() {
		if !slices.ContainsFunc(moves, func(m move) bool { return m.from == w.Device || m.to == w.Device }) {
			continue
		}
		if err := e.hangUpOn(w.Device); err != nil {
			return nil, redial, err
		}
		redial = redial || w.Mode == "pppoe" && !w.Disabled
	}
	// It must not serve a moment longer, or it might on the wrong network.
	e.dnsStopped = true
	if err := e.run("", "systemctl", "stop", "dnsmasq"); err != nil {
		return nil, redial, err
	}
	// Two steps, because two cards may trade names.
	for n, m := range moves {
		if err := quiet(m.from); err != nil {
			return nil, redial, err
		}
		if err := e.run("", "ip", "link", "set", "dev", m.from, "name", fmt.Sprintf("aisense-%d", n)); err != nil {
			return nil, redial, err
		}
	}
	for n, m := range moves {
		if err := e.run("", "ip", "link", "set", "dev", fmt.Sprintf("aisense-%d", n), "name", m.to); err != nil {
			return nil, redial, err
		}
		if strings.HasPrefix(m.to, "free") {
			continue
		}
		if prev != nil {
			for mac, dev := range before { // systemd does not go back to the default
				if dev == m.from && prev.PortMTU(mac) != 0 {
					e.logIf(e.run("", "ip", "link", "set", "dev", m.to, "mtu", "1500"))
				}
			}
		}
		if err := e.run("", "ip", "link", "set", "dev", m.to, "up"); err != nil {
			return nil, redial, err
		}
		moved = append(moved, m.to)
		log.Printf("network card %s is now %s", m.from, m.to)
	}
	return moved, redial, nil
}

// writeLinks makes the names of the confirmed config those of the next boot.
func (e *Engine) writeLinks() error {
	if e.paths.Networkd == "" {
		return nil
	}
	keep, changed := map[string]bool{}, false
	var errs []error
	for mac, dev := range e.running.CardNames() {
		name, s := compile.LinkFile(mac, dev)
		keep[name] = true
		f := filepath.Join(e.paths.Networkd, name)
		if cur, _ := os.ReadFile(f); string(cur) == s {
			continue
		}
		if err := os.MkdirAll(e.paths.Networkd, 0o755); err != nil {
			return err
		}
		changed = true
		errs = append(errs, WriteFile(f, []byte(s), 0o644))
	}
	old, _ := filepath.Glob(filepath.Join(e.paths.Networkd, "10-aisense-*.link"))
	for _, f := range old {
		if !keep[filepath.Base(f)] {
			changed = true
			errs = append(errs, os.Remove(f))
		}
	}
	reload := false
	for name, s := range map[string]string{compile.IdleName: compile.IdleCards(e.running), compile.UpName: compile.UpCards(e.running)} {
		f := filepath.Join(e.paths.Networkd, name)
		cur, err := os.ReadFile(f)
		switch {
		case s == "" && err == nil:
			errs = append(errs, os.Remove(f))
			reload = true
		case s != "" && string(cur) != s:
			if err := os.MkdirAll(e.paths.Networkd, 0o755); err != nil {
				return err
			}
			errs = append(errs, WriteFile(f, []byte(s), 0o644))
			reload = true
		}
	}
	if reload {
		e.logIf(e.run("", "networkctl", "reload"))
	}
	if changed { // it names the cards first at boot; takes a while, so nobody waits for it
		errs = append(errs, e.run("", "systemd-run", "--quiet", "--collect", "/bin/sh", "-c", "! command -v update-initramfs || update-initramfs -u"))
	}
	return errors.Join(errs...)
}
