package config

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

// Keeping chosen settings alike at different places, say two offices. Unlike a
// pair (HA) each machine keeps its own networks: the source only offers what
// makes sense elsewhere, and the receiver fetches it. Nothing flows back.

// SitePort is where the source answers its receivers.
const SitePort = 3782

type SiteSync struct {
	// Role is "", "source" or "receiver".
	Role string `json:"role,omitempty"`
	// Receivers may fetch from this source.
	Receivers []SiteReceiver `json:"receivers,omitempty"`
	// Source is the address of the source and SourceKey its code, on a receiver.
	Source    string   `json:"source,omitempty"`
	SourceKey string   `json:"source_key,omitempty"`
	Parts     []string `json:"parts,omitempty"` // what a receiver takes
	// Auto are those of Parts that take effect by themselves. The others wait
	// for the administrator. A question waits in either.
	Auto []string `json:"auto,omitempty"`
	// Map says on a receiver which network here stands for one of the source,
	// by their IDs; "-" is none. Not named: the one of the same name.
	Map map[string]string `json:"map,omitempty"`
}

// SiteNet is one inside network of a source.
type SiteNet struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address,omitempty"`
}

// SiteNets are the inside networks a receiver chooses counterparts for.
func (c *Config) SiteNets() (out []SiteNet) {
	for _, i := range c.Interfaces {
		if i.Type == "lan" && !i.Disabled && !(c.HA.Enabled && i.ID == c.HA.Interface) {
			n := SiteNet{ID: i.ID, Name: i.Name, Address: i.Address}
			if p, ok := c.Shared(i.ID); ok {
				n.Address = p.String()
			}
			out = append(out, n)
		}
	}
	return out
}

// SitePairs says which network here each network of the source is, "" for none.
// What the administrator chose counts; without that the same name, and for the
// first LAN the first LAN. None is used twice.
func (c *Config) SitePairs(nets []SiteNet) map[string]string {
	out, used := map[string]string{}, map[string]bool{}
	inside := func(id string) bool { i := c.Iface(id); return i != nil && i.Type == "lan" }
	give := func(from, to string) {
		if out[from] == "" && to != "" && !used[to] && inside(to) {
			out[from], used[to] = to, true
		}
	}
	for _, n := range nets {
		out[n.ID] = ""
	}
	for _, n := range nets {
		give(n.ID, c.Site.Map[n.ID])
	}
	open := func(n SiteNet) bool { return c.Site.Map[n.ID] == "" }
	for _, n := range nets {
		if !open(n) {
			continue
		}
		for _, i := range c.Interfaces {
			if n.Name != "" && strings.EqualFold(i.Name, n.Name) {
				give(n.ID, i.ID)
			}
		}
	}
	for _, n := range nets {
		if open(n) && n.ID == "lan" {
			give("lan", "lan")
		}
	}
	return out
}

// Renamed puts what a source sent onto the networks here that stand for its
// own. What belongs to a network without one is left out and named.
func (c *Config) Renamed(sent *Config, nets []SiteNet) (got *Config, skipped []string) {
	got = sent.Clone()
	pairs := c.SitePairs(nets)
	name := map[string]string{}
	for _, n := range nets {
		name[n.ID] = n.Name
	}
	missing := ""
	// here returns the ID here; an ID that is no inside network stays.
	here := func(id string) (string, bool) {
		to, inside := pairs[id]
		if !inside {
			return id, true
		}
		if to == "" {
			missing = name[id]
		}
		return to, to != ""
	}
	ref := func(s string) (string, bool) {
		id, kind, ok := SplitIfaceRef(s)
		if !ok {
			return s, true
		}
		to, fits := here(id)
		return to + ":" + kind, fits
	}
	rules := got.Rules[:0]
	for _, r := range got.Rules {
		ok := true
		set := func(dst *string, f func(string) (string, bool)) {
			v, fits := f(*dst)
			*dst, ok = v, ok && fits
		}
		if r.Interface != Floating {
			set(&r.Interface, here)
		}
		r.Ifaces = slices.Clone(r.Ifaces)
		for i := range r.Ifaces {
			set(&r.Ifaces[i], here)
		}
		set(&r.Src, ref)
		set(&r.Dst, ref)
		if ok {
			rules = append(rules, r)
		} else {
			skipped = append(skipped, fmt.Sprintf("%s: no network here is chosen for %s", r.Description, missing))
		}
	}
	got.Rules = rules
	got.Interfaces = slices.DeleteFunc(got.Interfaces, func(i Interface) bool { _, ok := here(i.ID); return !ok })
	for i := range got.Interfaces {
		got.Interfaces[i].ID, _ = here(got.Interfaces[i].ID)
	}
	got.PortForwards = slices.DeleteFunc(got.PortForwards, func(f PortForward) bool {
		_, a := here(f.Interface)
		_, b := ref(f.Src)
		return !a || !b
	})
	for i := range got.PortForwards {
		f := &got.PortForwards[i]
		f.Interface, _ = here(f.Interface)
		f.Src, _ = ref(f.Src)
	}
	got.Shaper = slices.DeleteFunc(got.Shaper, func(s Shaping) bool { _, ok := here(s.Interface); return !ok })
	for i := range got.Shaper {
		got.Shaper[i].Interface, _ = here(got.Shaper[i].Interface)
	}
	got.NAT.Rules = slices.DeleteFunc(got.NAT.Rules, func(o Outbound) bool { _, ok := here(o.Interface); return !ok })
	for i := range got.NAT.Rules {
		got.NAT.Rules[i].Interface, _ = here(got.NAT.Rules[i].Interface)
	}
	return got, skipped
}

type SiteReceiver struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

var reSiteName = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.\-]{0,252}[a-zA-Z0-9])?$`)

// SiteParts are what can be alike at two places. The page has the same list.
var SiteParts = []string{"rules", "aliases", "schedules", "names", "blocklists", "users", "nat", "shaper", "dhcp", "lan"}

func (s SiteSync) validate() error {
	switch s.Role {
	case "":
		return nil
	case "source":
		seen := map[string]bool{}
		for _, r := range s.Receivers {
			if r.Name == "" || !reCode.MatchString(r.Key) {
				return errors.New("sync between places: each receiver needs a name and the code of its machine")
			}
			if seen[r.Key] {
				return fmt.Errorf("sync between places: the code of %s is there twice", r.Name)
			}
			seen[r.Key] = true
		}
	case "receiver":
		if s.Source != "" {
			if _, err := netip.ParseAddr(s.Source); err != nil && !reSiteName.MatchString(s.Source) {
				return errors.New("sync between places: the address of the source is not an address or a name")
			}
		}
		if s.SourceKey != "" && !reCode.MatchString(s.SourceKey) {
			return errors.New("sync between places: that is not the code of a machine")
		}
		for _, p := range s.Parts {
			if !slices.Contains(SiteParts, p) {
				return fmt.Errorf("sync between places: unknown part %q", p)
			}
		}
		for _, p := range s.Auto {
			if !slices.Contains(s.Parts, p) {
				return fmt.Errorf("sync between places: %q takes effect by itself but is not taken", p)
			}
		}
	default:
		return fmt.Errorf("sync between places: unknown role %q", s.Role)
	}
	return nil
}

func (c *Config) lanNets() (out []netip.Prefix) {
	for _, i := range c.Interfaces {
		if i.Type == "lan" {
			if p, err := netip.ParsePrefix(i.Address); err == nil {
				out = append(out, p.Masked())
			}
		}
	}
	return out
}

// SiteContent is what a source gives for the parts asked: lists only, and of
// the rules only those marked as shared, with what they name.
func (c *Config) SiteContent(parts []string) *Config {
	from := c.Clone()
	out := &Config{}
	has := func(p string) bool { return slices.Contains(parts, p) }
	if has("rules") {
		for _, r := range from.Rules {
			if r.Shared {
				r.Gateway, r.GatewayStrict = "", false // the ways out differ
				out.Rules = append(out.Rules, r)
			}
		}
	}
	// A shared rule may name an alias or a schedule.
	if has("aliases") || has("rules") {
		for _, a := range from.Aliases {
			if has("aliases") || ruleNames(out.Rules, a.Name) {
				out.Aliases = append(out.Aliases, a)
			}
		}
	}
	for _, s := range from.Schedules {
		if has("schedules") || slices.ContainsFunc(out.Rules, func(r Rule) bool { return r.Schedule == s.ID }) {
			out.Schedules = append(out.Schedules, s)
		}
	}
	if has("names") {
		out.DNS.Hosts, out.DNS.Domains = from.DNS.Hosts, from.DNS.Domains
	}
	if has("blocklists") {
		out.Blocklists.Allow, out.Blocklists.Deny, out.Blocklists.Lists = from.Blocklists.Allow, from.Blocklists.Deny, from.Blocklists.Lists
	}
	if has("users") {
		out.AuthServers = from.AuthServers
	}
	if has("nat") {
		out.PortForwards, out.NAT = from.PortForwards, from.NAT
	}
	if has("shaper") {
		out.Shaper, out.Limits = from.Shaper, from.Limits
	}
	// Of the interfaces only the inside ones: WAN and its dialling stay at home.
	if has("dhcp") || has("lan") {
		for _, i := range from.Interfaces {
			// The link between the two of a pair is theirs alone.
			if i.Type == "lan" && i.Mode == "static" && !i.Disabled && !(from.HA.Enabled && i.ID == from.HA.Interface) {
				n := Interface{ID: i.ID, Address: i.Address}
				// Of a pair, the address both hold is the one that counts.
				if p, ok := from.Shared(i.ID); ok {
					n.Address = p.String()
				}
				if has("dhcp") {
					n.DHCP = i.DHCP
				}
				out.Interfaces = append(out.Interfaces, n)
			}
		}
	}
	return out
}

func ruleNames(rules []Rule, alias string) bool {
	return slices.ContainsFunc(rules, func(r Rule) bool {
		return slices.ContainsFunc([]string{r.Src, r.Dst, r.SrcPort, r.DstPort}, func(v string) bool { return strings.EqualFold(v, alias) })
	})
}

// Fit turns what a source sent into what it means on this machine: addresses
// move from the source's networks into those here, and what has no place here
// is left out and named.
func (c *Config) Fit(sent *Config, parts []string) (got *Config, skipped []string) {
	got = sent.Clone()
	has := func(p string) bool { return slices.Contains(parts, p) }
	skip := func(what, why string) { skipped = append(skipped, what+": "+why) }

	// What each network of the source is here.
	type move struct{ from, to netip.Prefix }
	var moves []move
	for i := range got.Interfaces {
		from := &got.Interfaces[i]
		to := c.Iface(from.ID)
		if to == nil || to.Type != "lan" || to.Mode != "static" {
			continue
		}
		a, err1 := netip.ParsePrefix(from.Address)
		b, err2 := netip.ParsePrefix(to.Address)
		if err1 != nil || err2 != nil {
			continue
		}
		if has("lan") && from.Address != to.Address {
			// Taking the network of the source would cut the way to it.
			if src, err := netip.ParseAddr(c.Site.Source); err == nil && a.Masked().Contains(src) {
				skip(from.ID+" "+from.Address, "the source is reached in this network")
			} else if slices.ContainsFunc(c.VPN.Sites, func(s Site) bool {
				return slices.ContainsFunc(s.Networks, func(n string) bool { q, err := netip.ParsePrefix(n); return err == nil && q.Overlaps(a) })
			}) {
				skip(from.ID+" "+from.Address, "a tunnel to another place uses this network")
			} else if to.DHCP.Enabled && a.Bits() > 29 {
				skip(from.ID+" "+from.Address, "too small for the DHCP served here")
				from.Address = to.Address
			} else {
				continue // taken as it is, see FollowSite
			}
		}
		moves = append(moves, move{a, b})
	}
	// moved returns the address here, and false when there is no place for it.
	moved := func(s string) (string, bool) {
		x, err := netip.ParseAddr(s)
		if err != nil || !x.Is4() {
			return s, true
		}
		for _, m := range moves {
			if !m.from.Masked().Contains(x) {
				continue
			}
			if x == m.from.Addr() { // the source itself stands for this machine
				return m.to.Addr().String(), true
			}
			host := func(a netip.Addr) uint32 { b := a.As4(); return binary.BigEndian.Uint32(b[:]) }
			off := host(x) - host(m.from.Masked().Addr())
			var b [4]byte
			binary.BigEndian.PutUint32(b[:], host(m.to.Masked().Addr())+off)
			y := netip.AddrFrom4(b)
			return y.String(), m.to.Masked().Contains(y) && y != m.to.Addr()
		}
		return s, true
	}

	got.Rules = slices.DeleteFunc(got.Rules, func(r Rule) bool {
		fits := r.Interface == "float" || c.Iface(r.Interface) != nil || slices.ContainsFunc(c.Groups, func(g Group) bool { return g.ID == r.Interface })
		for _, id := range r.Ifaces {
			fits = fits && c.Iface(id) != nil
		}
		if !fits {
			skip(r.Description, "this machine has no interface "+r.Interface)
		}
		return !fits
	})

	if has("dhcp") {
		for i := range got.Interfaces {
			d := &got.Interfaces[i].DHCP
			name := "DHCP " + got.Interfaces[i].ID
			if to := c.Iface(got.Interfaces[i].ID); !d.Enabled || to == nil || to.Type != "lan" || to.Mode != "static" {
				*d = DHCP{}
				continue
			}
			ok := true
			one := func(s *string) {
				v, fits := moved(*s)
				*s, ok = v, ok && fits
			}
			one(&d.Start)
			one(&d.End)
			one(&d.Gateway)
			for j := range d.DNS {
				one(&d.DNS[j])
			}
			if !ok {
				skip(name, "the network here is too small for it")
				*d = DHCP{}
				continue
			}
			d.Static = slices.DeleteFunc(d.Static, func(l StaticLease) bool {
				_, fits := moved(l.IP)
				if !fits {
					skip(name+" "+l.Name+" "+l.IP, "the network here is too small for it")
				}
				return !fits
			})
			for j := range d.Static {
				d.Static[j].IP, _ = moved(d.Static[j].IP)
			}
			for j := range d.BlockedIPs {
				d.BlockedIPs[j], _ = moved(d.BlockedIPs[j])
			}
		}
	}

	if has("nat") {
		nets := c.lanNets()
		got.PortForwards = slices.DeleteFunc(got.PortForwards, func(f PortForward) bool {
			fits := c.Iface(f.Interface) != nil
			if v, ok := moved(f.Target); ok {
				if a, err := netip.ParseAddr(v); err == nil && !has("lan") {
					fits = fits && slices.ContainsFunc(nets, func(p netip.Prefix) bool { return p.Contains(a) })
				}
			} else {
				fits = false
			}
			if !fits {
				skip(f.Description+" → "+f.Target, "no such network here")
			}
			return !fits
		})
		for j := range got.PortForwards {
			got.PortForwards[j].Target, _ = moved(got.PortForwards[j].Target)
		}
		got.NAT.OneToOne = nil // needs addresses on WAN, which differ
		got.NAT.Rules = slices.DeleteFunc(got.NAT.Rules, func(o Outbound) bool { return c.Iface(o.Interface) == nil })
	}
	if has("shaper") {
		got.Shaper = slices.DeleteFunc(got.Shaper, func(s Shaping) bool { return c.Iface(s.Interface) == nil })
	}
	return got, skipped
}

// FollowSite brings mine up to date with what a source sent, already fitted to
// this machine (see Fit). The source's entries are added, changed and removed
// with it; entries made here stay. m.Base are the Items of what was last in
// effect here, m.Theirs the answers, m.Decline what is not wanted.
func (c *Config) FollowSite(got *Config, parts []string, m *Merger) (next *Config, err error) {
	has := func(p string) bool { return slices.Contains(parts, p) }
	mine := c.Clone()
	// Settings of one interface, not entries of a list.
	whole := func(key, label string, have, want any) bool {
		if bytes.Equal(sum(have), sum(want)) || bytes.Equal(m.Base[key], sum(want)) {
			return false // alike, or edited here since it came
		}
		return m.apply(Question{Key: key, Keys: []string{key}, Label: label, There: show(want)}, "update")
	}
	for _, from := range got.Interfaces {
		to := mine.Iface(from.ID)
		if to == nil || to.Type != "lan" || to.Mode != "static" {
			continue
		}
		if has("lan") && to.Address != from.Address {
			src, err := netip.ParseAddr(c.Site.Source)
			p, perr := netip.ParsePrefix(from.Address)
			cut := perr != nil || err == nil && p.Masked().Contains(src) || slices.ContainsFunc(c.VPN.Sites, func(s Site) bool {
				return slices.ContainsFunc(s.Networks, func(n string) bool { q, err := netip.ParsePrefix(n); return err == nil && q.Overlaps(p) })
			})
			if !cut && whole("lan/"+from.ID, "LAN "+to.Name+": "+from.Address, to.Address, from.Address) {
				// What is served there moves along with the network.
				to.DHCP = moveDHCP(to.DHCP, to.Address, from.Address)
				to.Address = from.Address
			}
		}
		if has("dhcp") && from.DHCP.Enabled {
			want := scalars(from.DHCP)
			if whole("dhcp/"+from.ID, "DHCP "+to.Name+": "+from.DHCP.Start+" - "+from.DHCP.End, scalars(to.DHCP), want) {
				keep := to.DHCP
				to.DHCP = from.DHCP
				to.DHCP.Static, to.DHCP.Blocked, to.DHCP.BlockedIPs = keep.Static, keep.Blocked, keep.BlockedIPs
			}
		}
	}
	their := mine.Clone()
	if has("rules") {
		their.Rules = got.Rules
	}
	if has("aliases") || has("rules") {
		their.Aliases = got.Aliases
	}
	if has("schedules") || has("rules") {
		their.Schedules = got.Schedules
	}
	if has("names") {
		their.DNS.Hosts, their.DNS.Domains = got.DNS.Hosts, got.DNS.Domains
	}
	if has("blocklists") {
		their.Blocklists.Allow, their.Blocklists.Deny, their.Blocklists.Lists = got.Blocklists.Allow, got.Blocklists.Deny, got.Blocklists.Lists
	}
	if has("users") {
		their.AuthServers = got.AuthServers
	}
	if has("nat") {
		their.PortForwards, their.NAT.Rules = got.PortForwards, got.NAT.Rules
	}
	if has("shaper") {
		their.Shaper, their.Limits = got.Shaper, got.Limits
	}
	// Fixed addresses, one by one.
	if has("dhcp") {
		for i := range their.Interfaces {
			to := &their.Interfaces[i]
			if from := got.Iface(to.ID); from != nil && from.DHCP.Enabled {
				to.DHCP.Static = from.DHCP.Static
			}
		}
	}
	// Without "aliases" or "schedules" only what the rules need came: nothing
	// else of those is removed for not being there.
	m.Follow, m.Keep = true, map[string]bool{"nat/one_to_one": true}
	if !has("aliases") {
		m.Keep["aliases"] = true
	}
	if !has("schedules") {
		m.Keep["schedules"] = true
	}
	next = &Config{}
	if err := m.Add("", mine, their, next); err != nil {
		return nil, err
	}
	// What the company shares counts before the rules of this place.
	if has("rules") {
		at := map[string]int{}
		for i, r := range got.Rules {
			at[r.ID] = i + 1
		}
		slices.SortStableFunc(next.Rules, func(a, b Rule) int {
			x, y := at[a.ID], at[b.ID]
			switch {
			case x != 0 && y != 0:
				return x - y
			case x != 0:
				return -1
			case y != 0:
				return 1
			}
			return 0
		})
	}
	next.Normalize()
	return next, nil
}

// moveDHCP lets the DHCP settings follow their LAN to a new network: every
// address keeps its place in it, or the usual range is taken when the new one
// is too small. The page does the same when the address is changed by hand.
func moveDHCP(d DHCP, from, to string) DHCP {
	a, err1 := netip.ParsePrefix(from)
	b, err2 := netip.ParsePrefix(to)
	if err1 != nil || err2 != nil || !a.Addr().Is4() || !b.Addr().Is4() || b.Bits() < 8 || b.Bits() > 29 {
		return d
	}
	num := func(x netip.Addr) uint32 { q := x.As4(); return binary.BigEndian.Uint32(q[:]) }
	text := func(n uint32) string {
		var q [4]byte
		binary.BigEndian.PutUint32(q[:], n)
		return netip.AddrFrom4(q).String()
	}
	base, size := num(b.Masked().Addr()), uint32(1)<<(32-b.Bits())
	inside := func(p netip.Prefix, s string) bool {
		x, err := netip.ParseAddr(s)
		return err == nil && p.Masked().Contains(x)
	}
	move := func(s string) string {
		if !inside(a, s) {
			return s
		}
		x := netip.MustParseAddr(s)
		if x == a.Addr() {
			return b.Addr().String()
		}
		if off := num(x) - num(a.Masked().Addr()); off < size-1 {
			return text(base + off)
		}
		return s
	}
	d.Gateway = move(d.Gateway)
	d.DNS = slices.Clone(d.DNS)
	for i := range d.DNS {
		d.DNS[i] = move(d.DNS[i])
	}
	d.Static = slices.Clone(d.Static)
	for i := range d.Static {
		d.Static[i].IP = move(d.Static[i].IP)
	}
	d.BlockedIPs = slices.Clone(d.BlockedIPs)
	for i := range d.BlockedIPs {
		d.BlockedIPs[i] = move(d.BlockedIPs[i])
	}
	if d.Start != "" && !(inside(b, d.Start) && inside(b, d.End)) {
		d.Start, d.End = move(d.Start), move(d.End)
		if !inside(b, d.Start) || !inside(b, d.End) {
			span := min(size, 256)
			low, high := span/2, span-2
			if span == 256 {
				low, high = 100, 200
			}
			d.Start, d.End = text(base+low), text(base+high)
		}
	}
	return d
}

// scalars is DHCP without its lists of single machines.
func scalars(d DHCP) DHCP {
	d.Static, d.Blocked, d.BlockedIPs = nil, nil, nil
	return d
}

// SiteItems are the Items of what was sent, with those of the settings that are
// compared as a whole.
func SiteItems(got *Config) (map[string][]byte, error) {
	out, err := Items("", got)
	if err != nil {
		return nil, err
	}
	for _, i := range got.Interfaces {
		out["lan/"+i.ID] = sum(i.Address)
		out["dhcp/"+i.ID] = sum(scalars(i.DHCP))
	}
	return out, nil
}

// SiteState sums up what is in effect here, to see what of the source's has
// arrived.
func (c *Config) SiteState() (map[string][]byte, error) {
	return SiteItems(c)
}
