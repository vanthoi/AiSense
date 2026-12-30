package blocklist

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"aisense/internal/config"
)

const (
	maxBytes   = 48 << 20
	maxEntries = 500_000   // addresses of one list
	maxNames   = 1_000_000 // names of one list
)

// Addresses no list may block: they are not on the Internet, or blocking them
// would cut off this network.
var reserved = prefixes("0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12",
	"192.0.0.0/24", "192.168.0.0/16", "224.0.0.0/3")
var global6 = netip.MustParsePrefix("2000::/3")

func prefixes(s ...string) (out []netip.Prefix) {
	for _, x := range s {
		out = append(out, netip.MustParsePrefix(x))
	}
	return
}

func usable(p netip.Prefix) bool {
	if p.Addr().Is4() {
		return p.Bits() >= 8 && !slices.ContainsFunc(reserved, p.Overlaps)
	}
	// Wider ones would block a large part of the Internet.
	return p.Bits() >= 19 && global6.Contains(p.Addr())
}

func lines(b []byte, f func(string)) error {
	s := bufio.NewScanner(bytes.NewReader(b))
	s.Buffer(make([]byte, 64<<10), 1<<20)
	for s.Scan() {
		f(s.Text())
	}
	return s.Err()
}

// Parse reads a list of the given kind (ip4, ip6 or dns) and returns its
// entries, sorted and without doubles.
func Parse(b []byte, kind string) ([]string, error) {
	if kind == "dns" {
		return parseNames(b)
	}
	return parseAddresses(b, kind == "ip6")
}

// parseAddresses takes one address or network per line; what follows "#", ";"
// or a space is a remark. Private and reserved networks are left out.
func parseAddresses(b []byte, six bool) ([]string, error) {
	var out []netip.Prefix
	bad, other, n := 0, 0, 0
	err := lines(b, func(l string) {
		if i := strings.IndexAny(l, "#;"); i >= 0 {
			l = l[:i]
		}
		f := strings.Fields(l)
		if len(f) == 0 || n > maxEntries {
			return
		}
		p, err := config.ParseAddress(f[0])
		switch {
		case err != nil || p.Addr().Zone() != "":
			bad++
		case p.Addr().Is6() != six:
			other++
		case usable(p.Masked()):
			out = append(out, p.Masked())
			n++
		}
	})
	if err != nil {
		return nil, err
	}
	if n > maxEntries {
		return nil, fmt.Errorf("the list has more than %d addresses", maxEntries)
	}
	if len(out) == 0 && other > 0 {
		return nil, errors.New("the list has no addresses of this version of IP")
	}
	if len(out) == 0 || bad > len(out)+other {
		return nil, errors.New("this is not a list of addresses, or it is empty")
	}
	// Drop what another entry already covers.
	slices.SortFunc(out, func(a, b netip.Prefix) int {
		if c := a.Addr().Compare(b.Addr()); c != 0 {
			return c
		}
		return a.Bits() - b.Bits()
	})
	var text []string
	var last netip.Prefix
	for _, p := range out {
		if last.IsValid() && last.Overlaps(p) {
			continue
		}
		last = p
		if p.IsSingleIP() {
			text = append(text, p.Addr().String())
		} else {
			text = append(text, p.String())
		}
	}
	return text, nil
}

// parseNames reads the usual forms of lists of names: hosts files, one name per
// line, the "||name^" lines of ad blockers and dnsmasq settings. Lines that
// need a browser to be understood (paths, options) are left out.
func parseNames(b []byte) ([]string, error) {
	names, except := map[string]bool{}, map[string]bool{}
	bad := 0
	err := lines(b, func(l string) {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' || l[0] == '!' || l[0] == '[' || len(names) > maxNames {
			return
		}
		into := names
		if r, ok := strings.CutPrefix(l, "@@"); ok {
			l, into = r, except
		}
		switch {
		case strings.HasPrefix(l, "||"):
			r, ok := strings.CutSuffix(strings.TrimSuffix(l[2:], "|"), "^")
			if !ok {
				return
			}
			l = r
		case strings.HasPrefix(l, "address=/"), strings.HasPrefix(l, "local=/"), strings.HasPrefix(l, "server=/"):
			l = strings.Split(l, "/")[1]
		default:
			l, _, _ = strings.Cut(l, "#")
			f := strings.Fields(l)
			switch {
			case len(f) == 0:
				return
			case len(f) == 1:
				l = strings.TrimPrefix(f[0], "*.")
			default: // a hosts file: the address comes first
				if _, err := netip.ParseAddr(f[0]); err != nil {
					bad++
					return
				}
				for _, x := range f[1:] {
					if d := config.Domain(x); d != "" && d != "localhost.localdomain" {
						into[d] = true
					}
				}
				return
			}
		}
		if d := config.Domain(l); d != "" {
			into[d] = true
		} else {
			bad++
		}
	})
	if err != nil {
		return nil, err
	}
	if len(names) > maxNames {
		return nil, fmt.Errorf("the list has more than %d names", maxNames)
	}
	if len(names) == 0 || bad > len(names) {
		return nil, errors.New("this is not a list of names, or it is empty")
	}
	out := make([]string, 0, len(names))
	for n := range names {
		if !covered(except, n) && !covered(names, parent(n)) { // a name covers those below it
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out, nil
}

func parent(n string) string {
	_, p, _ := strings.Cut(n, ".")
	return p
}

// covered reports whether n or a name above it is in the set.
func covered[V comparable](set map[string]V, n string) bool {
	var none V
	for ; n != ""; n = parent(n) {
		if set[n] != none {
			return true
		}
	}
	return false
}
