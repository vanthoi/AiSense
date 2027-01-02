package engine

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strings"

	"aisense/internal/compile"
)

// The sets of limited machines hold the addresses dnsmasq has learned for the
// allowed names. Loading the rules empties them, while the machines still have
// the answers and do not ask again: they are carried over.

var reLearned = regexp.MustCompile(`(?m)^\s*set (zd_[A-Za-z0-9]+_[46]) \{`)

// learner is a kernel that can tell what a set holds.
type learner interface {
	Elements(set string) ([]byte, error)
}

func (NFT) Elements(set string) ([]byte, error) {
	s, err := nftOut(append(append([]string{"-j", "list", "set"}, strings.Fields(compile.Table)...), set)...)
	return []byte(s), err
}

// learned gives the commands that put back, into the sets rs declares, what the
// rules in place hold now.
func (e *Engine) learned(rs string) string {
	k, ok := e.kernel.(learner)
	if !ok {
		return ""
	}
	var out strings.Builder
	for _, m := range reLearned.FindAllStringSubmatch(rs, -1) {
		b, err := k.Elements(m[1])
		if err != nil {
			continue // a new set
		}
		if list := addresses(b); len(list) > 0 {
			fmt.Fprintf(&out, "add element %s %s { %s }\n", compile.Table, m[1], strings.Join(list, ", "))
		}
	}
	return out.String()
}

// addresses reads the elements of "nft -j list set".
func addresses(b []byte) (out []string) {
	var l struct {
		Nftables []struct {
			Set *struct {
				Elem []json.RawMessage `json:"elem"`
			} `json:"set"`
		} `json:"nftables"`
	}
	if json.Unmarshal(b, &l) != nil {
		return nil
	}
	for _, x := range l.Nftables {
		if x.Set == nil {
			continue
		}
		for _, e := range x.Set.Elem {
			var plain string
			var timed struct {
				Elem struct {
					Val string `json:"val"`
				} `json:"elem"`
			}
			if json.Unmarshal(e, &plain) != nil && json.Unmarshal(e, &timed) == nil {
				plain = timed.Elem.Val
			}
			if a, err := netip.ParseAddr(plain); err == nil && a.Zone() == "" {
				out = append(out, a.String())
			}
		}
	}
	return out
}
