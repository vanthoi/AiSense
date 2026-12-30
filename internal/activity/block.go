package activity

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/config"
)

// BlockTable is the nftables table that keeps devices from sites and apps.
const BlockTable = "inet aisense_apps"

const maxBlocks = 500

// Block keeps one device from one site or app at the times it names. It goes by
// the addresses the device's own look-ups gave: a device with private DNS or a
// VPN is not held by it, and an address two sites share follows the one asked
// for last.
type Block struct {
	ID   string `json:"id"`
	MAC  string `json:"mac"`
	Site string `json:"site"`
	Days []int  `json:"days"` // 0 is Sunday
	From string `json:"from"` // as in a schedule: From equal to To is all day
	To   string `json:"to"`
	// Until, in seconds since 1970, ends the block by itself, so that one that
	// was forgotten does not stay; 0 stays until lifted.
	Until int64 `json:"until,omitempty"`
}

func (b Block) over(now time.Time) bool { return b.Until != 0 && now.Unix() >= b.Until }

func (b Block) active(now time.Time) bool {
	return !b.over(now) && config.Schedule{Days: b.Days, From: b.From, To: b.To}.Active(now)
}

// Blocks lists what is blocked.
func (s *Store) Blocks() []Block {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Block{}, s.d.Blocks...)
}

// AddBlock keeps a block, in place of one of the same device and site.
func (s *Store) AddBlock(b Block) error {
	mac, err := net.ParseMAC(b.MAC)
	if err != nil || len(mac) != 6 {
		return errors.New("this is not a hardware address")
	}
	b.MAC = mac.String()
	if b.Site == "" || len(b.Site) > 100 || strings.HasPrefix(b.Site, "(") {
		return errors.New("choose a site or app")
	}
	if len(b.Days) == 0 || slices.ContainsFunc(b.Days, func(d int) bool { return d < 0 || d > 6 }) {
		return errors.New("choose at least one day")
	}
	for _, t := range []string{b.From, b.To} {
		if v, err := time.Parse("15:04", t); err != nil || v.Format("15:04") != t {
			return errors.New("write times as 08:00")
		}
	}
	b.ID = b.MAC + " " + b.Site
	s.mu.Lock()
	s.d.Blocks = slices.DeleteFunc(s.d.Blocks, func(x Block) bool { return x.ID == b.ID })
	if len(s.d.Blocks) >= maxBlocks {
		s.mu.Unlock()
		return errors.New("there are too many blocks")
	}
	s.d.Blocks = append(s.d.Blocks, b)
	s.dirty = true
	s.mu.Unlock()
	s.wake()
	return s.save()
}

// RemoveBlock lifts a block.
func (s *Store) RemoveBlock(id string) error {
	s.mu.Lock()
	s.d.Blocks = slices.DeleteFunc(s.d.Blocks, func(x Block) bool { return x.ID == id })
	s.dirty = true
	s.mu.Unlock()
	s.wake()
	return s.save()
}

// wake has Run look at the blocks now and not at its next turn.
func (s *Store) wake() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// blockedSite tells whether some block names the site. The caller holds the lock.
func (s *Store) blockedSite(site string) bool {
	return slices.ContainsFunc(s.d.Blocks, func(b Block) bool { return b.Site == site })
}

// blockRules is the table with the addresses closed now, "" without blocks.
func (s *Store) blockRules(macs map[netip.Addr]string, now time.Time) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.d.Blocks) == 0 {
		return ""
	}
	closed := map[use]bool{}
	for _, b := range s.d.Blocks {
		if b.active(now) {
			closed[use{b.MAC, b.Site}] = true
		}
	}
	var el4, el6 []string
	for p, k := range s.names {
		mac := macs[p.client]
		if mac == "" || !closed[use{mac, k.site}] {
			continue
		}
		if p.server.Is4() {
			el4 = append(el4, mac+" . "+p.server.String())
		} else {
			el6 = append(el6, mac+" . "+p.server.String())
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "table %s\ndelete table %s\ntable %s {\n", BlockTable, BlockTable, BlockTable)
	for _, f := range []struct {
		n  string
		el []string
	}{{"4", el4}, {"6", el6}} {
		fmt.Fprintf(&out, "\tset closed%s {\n\t\ttype ether_addr . ipv%s_addr\n", f.n, f.n)
		if len(f.el) > 0 {
			slices.Sort(f.el)
			fmt.Fprintf(&out, "\t\telements = { %s }\n", strings.Join(slices.Compact(f.el), ", "))
		}
		out.WriteString("\t}\n")
	}
	// Every packet is asked, so what is already open stops too.
	out.WriteString("\tchain forward {\n\t\ttype filter hook forward priority -5; policy accept;\n" +
		"\t\tether saddr . ip daddr @closed4 counter reject\n\t\tether saddr . ip6 daddr @closed6 counter reject\n\t}\n}\n")
	return out.String()
}

// enforce brings the kernel in line with the blocks.
func (s *Store) enforce(ctx context.Context, now time.Time) error {
	want := ""
	s.mu.Lock()
	// What has run out goes from the list too.
	before := len(s.d.Blocks)
	s.d.Blocks = slices.DeleteFunc(s.d.Blocks, func(b Block) bool { return b.over(now) })
	s.dirty = s.dirty || len(s.d.Blocks) != before
	any := len(s.d.Blocks) > 0
	s.mu.Unlock()
	if any {
		macs, err := neighbors(ctx)
		if err != nil {
			return err
		}
		want = s.blockRules(macs, now)
	}
	table := strings.Fields(BlockTable)
	if want == "" {
		if s.blocked != "-" { // once at the start too: one may be left over
			if _, err := nft(ctx, "", append([]string{"list", "table"}, table...)...); err == nil {
				if _, err := nft(ctx, "", append([]string{"delete", "table"}, table...)...); err != nil {
					return err
				}
			}
			s.blocked = "-"
		}
		return nil
	}
	if want == s.blocked {
		if _, err := nft(ctx, "", append([]string{"list", "table"}, table...)...); err == nil {
			return nil
		} // else someone flushed it
	}
	if _, err := nft(ctx, want, "-f", "-"); err != nil {
		return err
	}
	s.blocked = want
	return nil
}
