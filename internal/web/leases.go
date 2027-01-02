package web

import (
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"aisense/internal/diag"
	"aisense/internal/sysinfo"
)

type leaseRow struct {
	sysinfo.Lease
	Online bool   `json:"online"`
	Web    string `json:"web,omitempty"`  // http or https, when the machine has a page
	Kind   string `json:"kind,omitempty"` // as on the map: computer, phone, tv, …
}

// leases lists who was given an address, in the order of the addresses, with
// the name the admin gave or the last one the machine was known by.
func (s *Server) leases(r *http.Request) (any, error) {
	known := s.machineNames()
	near, _ := diag.Neighbors(r.Context()) // without them nobody shows as online
	rows := leaseRows(sysinfo.Leases(s.LeaseFile), known, near)
	s.leaseKinds(rows)
	s.leaseKinds(rows)
	if r.URL.Query().Get("web") != "" {
		findWeb(r.Context(), rows)
	}
	return rows, nil
}

func leaseRows(leases []sysinfo.Lease, known map[string]string, near []diag.Neighbor) []leaseRow {
	here := map[string]bool{}
	for _, n := range near {
		if !slices.Contains(n.State, "FAILED") {
			here[strings.ToLower(n.MAC)] = true
		}
	}
	rows := []leaseRow{}
	for _, l := range leases {
		mac := strings.ToLower(l.MAC)
		if n := known[mac]; n != "" {
			l.Name = n
		}
		rows = append(rows, leaseRow{Lease: l, Online: here[mac]})
	}
	slices.SortStableFunc(rows, func(a, b leaseRow) int {
		x, _ := netip.ParseAddr(a.IP)
		y, _ := netip.ParseAddr(b.IP)
		return x.Compare(y)
	})
	return rows
}

// machineNames are the names by hardware address: the last one a machine was
// known by, or the one the admin gave it, which wins.
func (s *Server) machineNames() map[string]string {
	known := map[string]string{}
	if s.Usage != nil {
		known = s.Usage.Names()
	}
	// What a machine calls itself when asked, if it said no name before.
	if s.Announced != nil {
		for mac, name := range s.Announced.Names() {
			if n := known[mac]; n == "" || n == "*" {
				known[mac] = name
			}
		}
	}
	for _, i := range s.live().Interfaces {
		for _, x := range i.DHCP.Static {
			if x.Name != "" {
				known[strings.ToLower(x.MAC)] = x.Name
			}
		}
	}
	// What a person called it goes before what it calls itself.
	if s.Activity != nil {
		maps.Copy(known, s.Activity.Names())
	}
	return known
}

type neighborRow struct {
	diag.Neighbor
	Name string `json:"name,omitempty"`
}

// neighbors is the ARP and NDP table, with the name of each machine.
func (s *Server) neighbors(r *http.Request) (any, error) {
	near, err := diag.Neighbors(r.Context())
	if err != nil {
		return nil, err
	}
	leased, known := map[string]string{}, s.machineNames()
	for _, l := range sysinfo.Leases(s.LeaseFile) {
		if l.Name != "*" {
			leased[strings.ToLower(l.MAC)] = l.Name
		}
	}
	rows := make([]neighborRow, len(near))
	for i, n := range near {
		mac := strings.ToLower(n.MAC)
		name := known[mac]
		if name == "" {
			name = leased[mac]
		}
		rows[i] = neighborRow{n, name}
	}
	slices.SortStableFunc(rows, func(a, b neighborRow) int {
		x, _ := netip.ParseAddr(a.IP)
		y, _ := netip.ParseAddr(b.IP)
		return x.Compare(y)
	})
	return rows, nil
}

// leaseKinds says what each machine is, as the map does: what a person chose,
// else a guess. Only a computer can be woken, for one.
func (s *Server) leaseKinds(rows []leaseRow) {
	macs := []string{}
	for _, r := range rows {
		macs = append(macs, strings.ToLower(r.MAC))
	}
	made := vendors(macs)
	for i, mac := range macs {
		if s.Activity != nil {
			rows[i].Kind = s.Activity.Kind(mac)
		}
		if rows[i].Kind == "" {
			rows[i].Kind = guessKind(rows[i].Name, mac, made[mac])
		}
	}
}
