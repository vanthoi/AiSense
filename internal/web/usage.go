package web

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/diag"
	"aisense/internal/sysinfo"
)

// Who tells which device is behind each address of the networks: by its
// hardware address, which stays when a phone changes its IPv6 address.
func (s *Server) Who(ctx context.Context) (map[string]string, map[string]string) {
	macs, names := map[string]string{}, map[string]string{} // names by IP and by hardware address
	for _, l := range sysinfo.Leases(s.LeaseFile) {
		if l.MAC != "" {
			macs[l.IP] = strings.ToLower(l.MAC)
		}
		if l.Name != "*" {
			names[l.IP] = l.Name
			if l.MAC != "" {
				names[strings.ToLower(l.MAC)] = l.Name
			}
		}
	}
	near, _ := diag.Neighbors(ctx) // without them the leases still tell
	for _, n := range near {
		macs[n.IP] = strings.ToLower(n.MAC)
	}
	// What the admin called a machine counts more than what it calls itself.
	for _, i := range s.live().Interfaces {
		for _, x := range i.DHCP.Static {
			if x.Name != "" {
				names[strings.ToLower(x.MAC)], names[x.IP] = x.Name, x.Name
			}
		}
	}
	return macs, names
}

// usageSpan gives the first and last date of a period.
func usageSpan(period string, now time.Time) (string, string, bool) {
	day := func(t time.Time) string { return t.Format(time.DateOnly) }
	first := time.Date(now.Year(), now.Month(), 1, 12, 0, 0, 0, now.Location())
	switch period {
	case "today":
		return day(now), day(now), true
	case "yesterday":
		y := day(now.AddDate(0, 0, -1))
		return y, y, true
	case "week":
		return day(now.AddDate(0, 0, -6)), day(now), true
	case "30days":
		return day(now.AddDate(0, 0, -29)), day(now), true
	case "month":
		return day(first), day(now), true
	case "lastmonth":
		return day(first.AddDate(0, -1, 0)), day(first.AddDate(0, 0, -1)), true
	}
	return "", "", false
}

func (s *Server) usageView(r *http.Request) (any, error) {
	now := s.Eng.Time()
	q := r.URL.Query()
	if q.Has("device") { // "" is all of them together
		days, months := s.Usage.History(q.Get("device"), now)
		return map[string]any{"days": days, "months": months}, nil
	}
	from, to, ok := usageSpan(q.Get("period"), now)
	if !ok {
		return nil, errors.New("there is no such period")
	}
	rows := s.Usage.Total(from, to)
	macs, _ := s.Who(r.Context())
	var nets []netip.Prefix // of the local networks, as they are now
	for _, i := range s.live().Interfaces {
		if i.Type == "lan" && !i.Disabled {
			for _, p := range sysinfo.Prefixes(i.L3()) {
				if !p.Addr().IsLinkLocalUnicast() {
					nets = append(nets, p.Masked())
				}
			}
		}
	}
	for i := range rows {
		rows[i].V4, rows[i].V6 = current(rows[i].Key, rows[i].IPs, macs, nets)
	}
	return map[string]any{"from": from, "to": to, "rows": rows}, nil
}

// current picks the address of each family that a device uses now. One it
// answers on counts most, then one that fits a local network as it is now (a
// provider hands out new IPv6 prefixes), then the one seen last.
func current(mac string, ips []string, macs map[string]string, nets []netip.Prefix) (v4, v6 string) {
	best := [2]int{-1, -1}
	for _, ip := range ips { // the newest last
		a, err := netip.ParseAddr(ip)
		if err != nil {
			continue
		}
		rank, f := 0, 0
		if macs[ip] == mac {
			rank = 1
		}
		if slices.ContainsFunc(nets, func(p netip.Prefix) bool { return p.Contains(a) }) {
			rank += 2
		}
		if a.Is6() {
			f = 1
		}
		if rank < best[f] {
			continue
		}
		best[f] = rank
		if f == 0 {
			v4 = ip
		} else {
			v6 = ip
		}
	}
	return v4, v6
}
