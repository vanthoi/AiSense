package web

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/diag"
	"aisense/internal/sysinfo"
)

// A device on one of the local networks: what it sends and gets now, in bytes a
// second, and today's total to and from the Internet.
type device struct {
	Key       string  `json:"key"` // hardware address
	IP        string  `json:"ip"`
	Name      string  `json:"name,omitempty"`
	Kind      string  `json:"kind"`
	KindSet   string  `json:"kind_set,omitempty"` // as a person said
	Vendor    string  `json:"vendor,omitempty"`   // who made its network part
	Net       string  `json:"net"`
	Down      float64 `json:"down"`
	Up        float64 `json:"up"`
	TodayDown uint64  `json:"today_down"`
	TodayUp   uint64  `json:"today_up"`
}

type localNet struct {
	name, port string
	nets       []netip.Prefix
}

func (s *Server) devices(r *http.Request) (any, error) {
	var lans []localNet
	for _, i := range s.live().Interfaces {
		if i.Type == "wan" || i.Disabled {
			continue
		}
		l := localNet{name: i.Name, port: i.L3()}
		for _, p := range sysinfo.Prefixes(i.L3()) {
			if !p.Addr().IsLinkLocalUnicast() {
				l.nets = append(l.nets, p.Masked())
			}
		}
		lans = append(lans, l)
	}
	near, err := diag.Neighbors(r.Context())
	if err != nil {
		return nil, err
	}
	rates, err := s.watch.Hosts(func(a netip.Addr) bool {
		return slices.ContainsFunc(lans, func(l localNet) bool {
			return slices.ContainsFunc(l.nets, func(p netip.Prefix) bool { return p.Contains(a) })
		})
	}, 10000)
	if err != nil {
		return nil, err
	}
	names := s.machineNames()
	for _, l := range sysinfo.Leases(s.LeaseFile) {
		if mac := strings.ToLower(l.MAC); l.Name != "*" && names[mac] == "" {
			names[mac] = l.Name
		}
	}
	out := deviceRows(lans, near, rates, names)
	macs := []string{}
	for _, d := range out {
		macs = append(macs, d.Key)
	}
	made := vendors(macs)
	for i := range out {
		out[i].Vendor = made[out[i].Key]
		if s.Activity != nil {
			out[i].KindSet = s.Activity.Kind(out[i].Key)
			out[i].Kind = out[i].KindSet
		}
		if out[i].Kind == "" {
			out[i].Kind = guessKind(out[i].Name, out[i].Key, out[i].Vendor)
		}
	}
	if s.Usage != nil {
		today := s.Eng.Time().Format(time.DateOnly)
		for _, u := range s.Usage.Total(today, today) {
			for i := range out {
				if out[i].Key == u.Key {
					out[i].TodayDown, out[i].TodayUp = u.Down, u.Up
				}
			}
		}
	}
	return out, nil
}

// deviceRows joins the addresses of each machine: it is shown by its IPv4
// address, and counts what all of them carry. A neighbour the kernel could not
// reach is gone.
func deviceRows(lans []localNet, near []diag.Neighbor, rates []diag.Host, names map[string]string) []device {
	rate := map[string]diag.Host{}
	for _, h := range rates {
		rate[h.IP] = h
	}
	at := map[string]int{}
	out := []device{}
	for _, n := range near {
		a, err := netip.ParseAddr(n.IP)
		l := slices.IndexFunc(lans, func(l localNet) bool { return l.port == n.Device })
		if err != nil || l < 0 || a.IsLinkLocalUnicast() || slices.Contains(n.State, "FAILED") {
			continue
		}
		mac := strings.ToLower(n.MAC)
		i, ok := at[mac]
		if !ok {
			i, at[mac] = len(out), len(out)
			out = append(out, device{Key: mac, IP: n.IP, Name: names[mac], Net: lans[l].name})
		} else if was, err := netip.ParseAddr(out[i].IP); err == nil && was.Is6() && a.Is4() {
			out[i].IP = n.IP
		}
		out[i].Down += rate[n.IP].Down
		out[i].Up += rate[n.IP].Up
	}
	slices.SortFunc(out, func(a, b device) int {
		x, _ := netip.ParseAddr(a.IP)
		y, _ := netip.ParseAddr(b.IP)
		return x.Compare(y)
	})
	return out
}
