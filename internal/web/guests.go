package web

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/diag"
	"aisense/internal/guests"
	"aisense/internal/notify"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

// WatchGuests looks every few seconds for devices that were never seen.
func (s *Server) WatchGuests(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := s.lookForDevices(ctx); err != nil {
				trace.Errorf("looking for new devices: %v", err)
			}
		}
	}
}

func (s *Server) lookForDevices(ctx context.Context) error {
	c, _ := s.Eng.Live()
	g := c.Guests
	if !g.Enabled {
		return s.Guests.Stop()
	}
	// Only the own networks that are watched: never WAN.
	watched := map[string]bool{}
	var nets []netip.Prefix
	for _, i := range c.Interfaces {
		if i.Type == "wan" || i.Disabled || i.ID == g.Zone || // all guests there already
			len(g.Watch) > 0 && !slices.Contains(g.Watch, i.ID) {
			continue
		}
		watched[i.L3()] = true
		if p, err := netip.ParsePrefix(i.Address); err == nil {
			nets = append(nets, p.Masked())
		}
	}
	there := []guests.Seen{}
	for _, l := range sysinfo.Leases(s.LeaseFile) {
		a, err := netip.ParseAddr(l.IP)
		if err == nil && slices.ContainsFunc(nets, func(p netip.Prefix) bool { return p.Contains(a) }) {
			// A lease stays for long after the device left: it only names it.
			there = append(there, guests.Seen{MAC: l.MAC, Name: l.Name})
		}
	}
	named := map[string]string{}
	for _, x := range there {
		named[strings.ToLower(x.MAC)] = x.Name
	}
	near, err := diag.Neighbors(ctx)
	if err != nil {
		return err
	}
	there = there[:0]
	for _, n := range near {
		if !watched[n.Device] || slices.Contains(n.State, "FAILED") {
			continue
		}
		x := guests.Seen{MAC: n.MAC, Name: named[strings.ToLower(n.MAC)]}
		if a, err := netip.ParseAddr(n.IP); err == nil && !a.IsLinkLocalUnicast() {
			x.IPs = []string{n.IP}
		}
		there = append(there, x)
	}
	var known []string
	for mac := range s.machineNames() {
		known = append(known, mac)
	}
	for mac := range named { // had an address before watching began
		known = append(known, mac)
	}
	fresh, changed, err := s.Guests.Watch(s.Eng.Time(), there, known, g.Auto, g.ForgetDays)
	if changed {
		s.Eng.Refresh()
	}
	for _, d := range fresh {
		text := "New device on the network: " + deviceName(d)
		log.Print(text + " (" + d.MAC + ")")
		if !g.Quiet {
			s.newsMu.Lock()
			if len(s.news) < 50 {
				s.news = append(s.news, notify.Event{Kind: "devices", Text: text})
			}
			s.newsMu.Unlock()
		}
	}
	return err
}

func deviceName(d guests.Device) string {
	if d.Name != "" {
		return d.Name
	}
	if d.Heard != "" && d.Heard != "*" {
		return d.Heard
	}
	return d.MAC
}

// takeNews hands over what has to be told about new devices.
func (s *Server) takeNews() []notify.Event {
	s.newsMu.Lock()
	defer s.newsMu.Unlock()
	out := s.news
	s.news = nil
	return out
}

type guestRow struct {
	guests.Device
	Maker  string   `json:"maker,omitempty"`
	Random bool     `json:"random,omitempty"`
	IPs    []string `json:"ips"`
	Me     bool     `json:"me,omitempty"`   // the device this page is read on
	Zone   bool     `json:"zone,omitempty"` // in the guest network now
}

// inZone gives the devices that are in the guest network now, with their
// addresses. All of them are guests, so they are not among the watched ones.
func (s *Server) inZone(ctx context.Context) map[string][]string {
	c, _ := s.Eng.Live()
	i := c.Iface(c.Guests.Zone)
	if c.Guests.Zone == "" || i == nil || i.Disabled {
		return nil
	}
	near, _ := diag.Neighbors(ctx)
	out := map[string][]string{}
	for _, n := range near {
		if n.Device != i.L3() || n.MAC == "" || slices.Contains(n.State, "FAILED") {
			continue
		}
		mac := strings.ToLower(n.MAC)
		if out[mac] == nil {
			out[mac] = []string{}
		}
		if a, err := netip.ParseAddr(n.IP); err == nil && !a.IsLinkLocalUnicast() {
			out[mac] = append(out[mac], n.IP)
		}
	}
	return out
}

// macOf is the hardware address behind an address of the own network.
var macOf = func(ctx context.Context, ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ""
	}
	near, _ := diag.Neighbors(ctx)
	for _, n := range near {
		if b, err := netip.ParseAddr(n.IP); err == nil && b.WithZone("") == a.Unmap().WithZone("") {
			return strings.ToLower(n.MAC)
		}
	}
	return ""
}

func (s *Server) guestList(r *http.Request) (any, error) {
	if s.Guests == nil {
		return []guestRow{}, nil
	}
	list := s.Guests.List()
	there := s.inZone(r.Context())
	known := map[string]bool{}
	for _, d := range list {
		known[d.MAC] = true
	}
	for mac := range there {
		if !known[mac] {
			list = append(list, guests.Device{MAC: mac, Status: guests.Guest, First: s.Eng.Time(), Last: s.Eng.Time()})
		}
	}
	names := s.machineNames()
	macs := []string{}
	for _, d := range list {
		macs = append(macs, d.MAC)
	}
	makers := vendors(macs)
	me := macOf(r.Context(), clientIP(r))
	rows := []guestRow{}
	for _, d := range list {
		if d.Name == "" {
			d.Name = names[d.MAC]
		}
		ips := s.Guests.IPs(d.MAC)
		if ips == nil {
			ips = []string{}
		}
		near, zone := there[d.MAC]
		if zone {
			ips, d.Last = near, s.Eng.Time()
			if d.Status != guests.Blocked {
				d.Status = guests.Guest
			}
		}
		rows = append(rows, guestRow{Device: d, Maker: makers[d.MAC], Random: d.Random(), IPs: ips, Me: d.MAC == me, Zone: zone})
	}
	return rows, nil
}

func (s *Server) guestSet(r *http.Request) (any, error) {
	var in struct {
		Status string
		Name   *string
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	mac := strings.ToLower(r.PathValue("mac"))
	if (in.Status == guests.Guest || in.Status == guests.Blocked) && mac == macOf(r.Context(), clientIP(r)) {
		return nil, errors.New("that is the device you are using now: it would lock you out")
	}
	// A device of the guest network is listed because the firewall hears it,
	// and may not be written down: naming it writes it down. Forgetting any
	// device also drops what was heard of it: an old entry of one that has
	// left would bring it back, as new, the next moment.
	status := in.Status
	_, here := s.inZone(r.Context())[mac]
	if here && status == "" && in.Name != nil {
		status = guests.Guest
	}
	if status == "forget" {
		if err := diag.Unlearn(r.Context(), mac); err != nil {
			return nil, err
		}
	}
	if err := s.Guests.Set(mac, status, in.Name); err != nil && !(here && status == "forget") {
		return nil, err
	}
	log.Printf("device %.20q set to %.10q by %s", mac, in.Status, from(r))
	s.Eng.Refresh()
	return true, nil
}
