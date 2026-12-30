package activity

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/netip"
	"os/exec"
	"slices"
	"strings"
	"time"

	"aisense/internal/diag"
)

// Table is the nftables table that counts while this is on.
const Table = "inet aisense_sites"

const (
	// Unknown gathers the bytes to addresses no name was seen for.
	Unknown = "(unknown)"
	// A minute counts as use when this much moved in it; what a sleeping phone
	// does on its own stays below.
	busy     = 500_000
	maxNames = 50_000
)

type pair struct{ client, server netip.Addr }

// known is the site an address belongs to and the name it was looked up by.
type known struct{ site, name string }

type use struct{ mac, site string }

// traffic is what counting the bytes needs between two looks. Names and server
// are under the Store's lock; the rest belongs to Run.
type traffic struct {
	names  map[pair]known
	server map[netip.Addr]known // for a client that did not ask itself

	rules   string
	blocked string // the table of blocks as last loaded
	last    map[string]uint64
	minute  map[use]uint64
	at      time.Time
}

// learn notes which name the addresses in an answer belong to.
func (s *Store) learn(client netip.Addr, name string, addresses []netip.Addr) {
	name = strings.ToLower(name)
	site := Site(name)
	if site == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.blockedSite(site) {
		defer s.wake() // close the new address at once
	} else {
		for _, a := range addresses {
			if s.blockedSite(s.names[pair{client, a}].site) {
				defer s.wake() // and open one that now belongs to another
			}
		}
	}
	if s.names == nil || len(s.names) > maxNames {
		s.names, s.server = map[pair]known{}, map[netip.Addr]known{}
	}
	for _, a := range addresses {
		s.names[pair{client, a}], s.server[a] = known{site, name}, known{site, name}
	}
}

func (s *Store) site(p pair) known {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n := s.names[p]; n.site != "" {
		return n
	}
	if n := s.server[p.server]; n.site != "" {
		return n
	}
	return known{site: Unknown}
}

// rules counts what passes between the local ports and the Internet, by pair of
// addresses. After the filter rules: what they drop is not counted.
func rules(lans, wans []string) string {
	if len(lans) == 0 || len(wans) == 0 {
		return ""
	}
	set := func(l []string) string {
		l = slices.Clone(l)
		slices.Sort(l)
		for i := range l {
			l[i] = fmt.Sprintf("%q", l[i])
		}
		return "{ " + strings.Join(slices.Compact(l), ", ") + " }"
	}
	in, out := set(lans), set(wans)
	var b strings.Builder
	fmt.Fprintf(&b, "table %s\ndelete table %s\ntable %s {\n", Table, Table, Table)
	for _, f := range []string{"4", "6"} {
		kind := "ipv" + f + "_addr"
		for _, way := range []string{"up", "down"} {
			fmt.Fprintf(&b, "\tset %s%s { type %s . %s; size 65536; flags dynamic,timeout; timeout 10m; }\n", way, f, kind, kind)
		}
	}
	b.WriteString("\tchain forward {\n\t\ttype filter hook forward priority 11; policy accept;\n")
	// Look-ups are not use of a site.
	b.WriteString("\t\tmeta l4proto { tcp, udp } th dport { 53, 853 } return\n\t\tmeta l4proto { tcp, udp } th sport { 53, 853 } return\n")
	for _, f := range []struct{ n, ip string }{{"4", "ip"}, {"6", "ip6"}} {
		fmt.Fprintf(&b, "\t\tiifname %s oifname %s meta nfproto ipv%s update @up%s { %s saddr . %s daddr counter }\n", in, out, f.n, f.n, f.ip, f.ip)
		fmt.Fprintf(&b, "\t\tiifname %s oifname %s meta nfproto ipv%s update @down%s { %s daddr . %s saddr counter }\n", out, in, f.n, f.n, f.ip, f.ip)
	}
	b.WriteString("\t}\n}\n")
	return b.String()
}

func nft(ctx context.Context, stdin string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nft", args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if e, ok := err.(*exec.ExitError); ok {
		err = fmt.Errorf("nft: %s", strings.TrimSpace(string(e.Stderr)))
	}
	return out, err
}

type counted struct {
	way string
	pair
	bytes uint64
}

// elements reads the sets of the table as nft gives them in JSON.
func elements(out []byte) ([]counted, error) {
	var doc struct {
		Nftables []struct {
			Set *struct {
				Name string
				Elem []struct {
					Elem struct {
						Val     struct{ Concat []string }
						Counter struct{ Bytes uint64 }
					}
				}
			}
		}
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, err
	}
	var l []counted
	for _, o := range doc.Nftables {
		if o.Set == nil {
			continue
		}
		for _, e := range o.Set.Elem {
			if v := e.Elem.Val.Concat; len(v) == 2 {
				c, err1 := netip.ParseAddr(v[0])
				d, err2 := netip.ParseAddr(v[1])
				if err1 == nil && err2 == nil {
					l = append(l, counted{o.Set.Name, pair{c, d}, e.Elem.Counter.Bytes})
				}
			}
		}
	}
	return l, nil
}

// neighbors gives the hardware address behind each address nearby.
func neighbors(ctx context.Context) (map[netip.Addr]string, error) {
	near, err := diag.Neighbors(ctx)
	if err != nil {
		return nil, err
	}
	macs := map[netip.Addr]string{}
	for _, n := range near {
		if a, err := netip.ParseAddr(n.IP); err == nil {
			macs[a] = strings.ToLower(n.MAC)
		}
	}
	return macs, nil
}

// count loads the table when it is wanted and missing, takes it away when not,
// and adds up what passed since the last look.
func (s *Store) count(ctx context.Context, lans, wans []string, now time.Time) error {
	want := rules(lans, wans)
	if want == "" {
		if s.rules != "" {
			s.rules, s.last, s.minute = "", nil, nil
			_, err := nft(ctx, "", append([]string{"delete", "table"}, strings.Fields(Table)...)...)
			return err
		}
		return nil
	}
	list := append([]string{"-j", "list", "table"}, strings.Fields(Table)...)
	out, err := nft(ctx, "", list...)
	if want != s.rules || err != nil { // new, changed, or flushed by someone
		if _, err := nft(ctx, want, "-f", "-"); err != nil {
			return err
		}
		s.rules, s.last, s.minute, s.at = want, map[string]uint64{}, map[use]uint64{}, now
		return nil
	}
	l, err := elements(out)
	if err != nil {
		return err
	}
	macs, err := neighbors(ctx)
	if err != nil {
		return err
	}
	s.add4(l, macs, now)
	return nil
}

// add4 turns the counters into sums by device and site, and, a minute on, into
// minutes of use.
func (s *Store) add4(l []counted, macs map[netip.Addr]string, now time.Time) {
	type amount struct{ up, down uint64 }
	grew := map[use]amount{}
	seen := map[string]uint64{}
	hosts := map[use]map[string]uint64{}
	for _, c := range l {
		key, n := c.way+" "+c.client.String()+" "+c.server.String(), c.bytes
		seen[key] = n
		if old := s.last[key]; n >= old {
			n -= old
		} // else it expired and started over
		mac := macs[c.client]
		if n == 0 || mac == "" || resolver(c.server.String()) {
			continue
		}
		k := s.site(c.pair)
		u := use{mac, k.site}
		if hosts[u] == nil {
			hosts[u] = map[string]uint64{}
		}
		// A name a page cannot show as it is was never taken in.
		hosts[u][strings.ReplaceAll(k.name, " ", "")+" "+c.server.String()] += n
		a := grew[u]
		if strings.HasPrefix(c.way, "up") {
			a.up += n
		} else {
			a.down += n
		}
		grew[u] = a
	}
	s.last = seen
	s.mu.Lock()
	defer s.mu.Unlock()
	for u, a := range grew {
		s.change(u.mac, u.site, now, func(x *Stat) {
			x.Up += a.up
			x.Down += a.down
			if x.Hours == nil {
				x.Hours = map[int]uint64{}
			}
			x.Hours[now.Hour()] += a.up + a.down
			for key, n := range hosts[u] {
				s.note(x, key, n)
			}
		})
		s.minute[u] += a.up + a.down
		var unnamed []string
		if u.site == Unknown {
			for key := range hosts[u] {
				_, ip, _ := strings.Cut(key, " ")
				unnamed = append(unnamed, ip)
			}
		}
		s.watch(u.mac, a.up, unnamed, now)
	}
	if now.Sub(s.at) >= time.Minute {
		for u, n := range s.minute {
			if n >= busy && u.site != Unknown {
				s.change(u.mac, u.site, now, func(x *Stat) { x.Minutes++ })
			}
		}
		s.minute, s.at = map[use]uint64{}, now
	}
}

// answer reads a DNS reply: who asked, for which name, and the addresses given.
// p starts at the IP header.
func answer(p []byte) (client netip.Addr, name string, addresses []netip.Addr) {
	head := 40
	v4 := len(p) > 0 && p[0]>>4 == 4
	if v4 {
		head = int(p[0]&0xf) * 4
	}
	if head < 20 || len(p) < head+8+12 || binary.BigEndian.Uint16(p[head:]) != 53 {
		return
	}
	q := p[head+8:]
	if q[2]&0x80 == 0 || binary.BigEndian.Uint16(q[4:]) != 1 {
		return
	}
	// skip goes over a name, which may end by pointing elsewhere.
	skip := func(at int) int {
		for at < len(q) {
			switch n := int(q[at]); {
			case n == 0:
				return at + 1
			case n >= 0xc0:
				return at + 2
			default:
				at += n + 1
			}
		}
		return len(q)
	}
	var labels []string
	at := 12
	for at < len(q) && q[at] > 0 && q[at] <= 63 && at+1+int(q[at]) <= len(q) && len(labels) <= 40 {
		labels = append(labels, string(q[at+1:at+1+int(q[at])]))
		at += 1 + int(q[at])
	}
	at = skip(at) + 4
	for _, l := range labels {
		for _, c := range []byte(l) {
			if !(c == '-' || c == '_' || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z') {
				return
			}
		}
	}
	for range min(int(binary.BigEndian.Uint16(q[6:])), 50) {
		at = skip(at)
		if at+10 > len(q) {
			break
		}
		kind, n := binary.BigEndian.Uint16(q[at:]), int(binary.BigEndian.Uint16(q[at+8:]))
		at += 10
		if at+n > len(q) {
			break
		}
		if kind == 1 && n == 4 || kind == 28 && n == 16 {
			a, _ := netip.AddrFromSlice(q[at : at+n])
			addresses = append(addresses, a)
		}
		at += n
	}
	if len(addresses) == 0 {
		return netip.Addr{}, "", nil
	}
	if v4 {
		client = netip.AddrFrom4([4]byte(p[16:20]))
	} else {
		client = netip.AddrFrom16([16]byte(p[24:40]))
	}
	return client, strings.Join(labels, "."), addresses
}
