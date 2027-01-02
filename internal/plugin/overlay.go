package plugin

import (
	"net/netip"
	"runtime"
	"strings"

	"aisense/internal/compile"
)

// Overlays are the tunnel cards of the enabled plugins. The engine calls this
// under its own lock, so it reads what publish left.
func (m *Manager) Overlays() []compile.Overlay {
	if o := m.overlays.Load(); o != nil {
		return *o
	}
	return nil
}

// publish follows the plugins with a tunnel: after one was added, removed,
// switched or set, the rules are made again.
func (m *Manager) publish() {
	out := []compile.Overlay{}
	for _, p := range m.list() {
		m.mu.Lock()
		if p.Enabled && p.Manifest.Tunnel != "" {
			v := p.values(false)
			out = append(out, compile.Overlay{Device: p.Manifest.Tunnel, Admin: v["reach_admin"] == "true", LAN: v["reach_lan"] == "true", Internet: v["reach_internet"] == "true", Cards: strings.FieldsFunc(v["cards"], func(r rune) bool { return r == ',' })})
		}
		if p.Enabled && p.inline() {
			v := p.values(false)
			out = append(out, compile.Overlay{IPS: true, Start: v["ips_scope"] == "start of each connection", Queues: min(runtime.NumCPU(), 8), Cards: strings.FieldsFunc(v["cards"], func(r rune) bool { return r == ',' })})
		}
		if p.Enabled && p.Manifest.allows("filter") && p.Filter != nil {
			out = append(out, compile.Overlay{DNSPort: p.Filter.Port, Filtered: p.Filter.Devices, Cut: p.Filter.Cut})
		}
		if p.Enabled && p.Manifest.allows("routing") {
			out = append(out, routing(p.values(false)))
		}
		m.mu.Unlock()
	}
	m.overlays.Store(&out)
	if m.eng != nil {
		go m.eng.Refresh() // the caller may hold what Refresh waits for
	}
}

// routing reads from the settings what a routing plugin needs let in. Only
// addresses that read as such are taken.
func routing(v map[string]string) (o compile.Overlay) {
	if v["ospf"] == "true" {
		o.OSPF = append([]string{}, strings.FieldsFunc(v["ospf_cards"], func(r rune) bool { return r == ',' })...)
	}
	if v["bgp"] == "true" {
		for _, n := range strings.Split(v["bgp_neighbors"], ",") {
			if f := strings.Fields(n); len(f) == 2 {
				if a, err := netip.ParseAddr(f[0]); err == nil && a.Zone() == "" && !a.IsUnspecified() {
					o.BGP = append(o.BGP, a.Unmap())
				}
			}
		}
	}
	return o
}
