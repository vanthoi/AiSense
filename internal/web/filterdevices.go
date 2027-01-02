package web

import (
	"context"
	"net/netip"
	"slices"
	"strings"

	"aisense/internal/diag"
	"aisense/internal/plugin"
	"aisense/internal/sysinfo"
)

// FilterDevices lists what a filtering plugin may choose: the devices seen on
// the networks of this machine, never one on WAN, and those of the VPN.
func (s *Server) FilterDevices(ctx context.Context) []plugin.Device {
	c, _ := s.Eng.Live()
	wan := map[string]bool{}
	for _, i := range c.Interfaces {
		if i.Type == "wan" {
			wan[i.L3()], wan[i.Device] = true, true
		}
	}
	names := s.machineNames()
	by := map[string]*plugin.Device{}
	add := func(mac, ip, name string) {
		mac = strings.ToLower(mac)
		d := by[mac]
		if d == nil {
			d = &plugin.Device{MAC: mac, Name: names[mac], IPs: []string{}}
			by[mac] = d
		}
		if d.Name == "" {
			d.Name = name
		}
		if a, err := netip.ParseAddr(ip); err == nil && !a.IsLinkLocalUnicast() && !slices.Contains(d.IPs, ip) {
			d.IPs = append(d.IPs, ip)
		}
	}
	for _, l := range sysinfo.Leases(s.LeaseFile) {
		add(l.MAC, l.IP, l.Name)
	}
	near, _ := diag.Neighbors(ctx)
	for _, n := range near {
		if !wan[n.Device] {
			add(n.MAC, n.IP, "")
		}
	}
	out := []plugin.Device{}
	for _, d := range by {
		slices.Sort(d.IPs)
		out = append(out, *d)
	}
	for _, p := range c.VPN.Peers {
		if p.Disabled {
			continue
		}
		d := plugin.Device{Name: p.Name, VPN: p.ID, IPs: []string{}}
		if a, err := netip.ParseAddr(p.IP); err == nil && !p.Only6() {
			d.IPs = append(d.IPs, a.String())
		}
		if a, ok := c.VPN.PeerIP6(p); ok {
			d.IPs = append(d.IPs, a.String())
		}
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b plugin.Device) int {
		if v := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); v != 0 {
			return v
		}
		return strings.Compare(a.MAC+a.VPN, b.MAC+b.VPN)
	})
	return out
}
