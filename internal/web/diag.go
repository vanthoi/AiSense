package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/netip"
	"slices"
	"time"

	"aisense/internal/config"
	"aisense/internal/diag"
	"aisense/internal/sysinfo"
)

// The diagnostic tools send packets and see traffic, so running one is a POST,
// which accounts that only view cannot do.

type diagAsk struct {
	Host, Server, Device string
	Port, Count          int
}

var diagBusy = make(chan struct{}, 2)

func busy() (func(), error) {
	select {
	case diagBusy <- struct{}{}:
		return func() { <-diagBusy }, nil
	default:
		return nil, errors.New("two tools are running already, wait until one is done")
	}
}

// card is the network device of an interface of the configuration.
func (s *Server) card(id string) (string, error) {
	c := s.live()
	if id == "" {
		return "", nil
	}
	if i := c.Iface(id); i != nil {
		return i.L3(), nil
	}
	if id == config.VPNDevice {
		return id, nil
	}
	return "", errors.New("choose an interface that exists")
}

func (s *Server) diagTool(r *http.Request) (any, error) {
	var in diagAsk
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		return nil, err
	}
	dev, err := s.card(in.Device)
	if err != nil {
		return nil, err
	}
	done, err := busy()
	if err != nil {
		return nil, err
	}
	defer done()
	ctx, end := context.WithTimeout(r.Context(), 45*time.Second)
	defer end()
	switch r.PathValue("tool") {
	case "ping":
		return diag.Ping(ctx, in.Host, dev, in.Count)
	case "trace":
		return diag.Traceroute(ctx, in.Host, dev)
	case "lookup":
		return diag.Lookup(ctx, in.Host, in.Server)
	case "port":
		return diag.Port(ctx, in.Host, in.Port)
	}
	return nil, errors.New("there is no such tool")
}

func (s *Server) capture(r *http.Request) (any, error) {
	var f diag.Filter
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&f); err != nil {
		return nil, err
	}
	dev, err := s.card(f.Device)
	if err != nil {
		return nil, err
	}
	f.Device = dev
	done, err := busy()
	if err != nil {
		return nil, err
	}
	defer done()
	log.Printf("packet capture on %s (from %s)", dev, from(r))
	return diag.Run(r.Context(), f)
}

func (s *Server) power(r *http.Request) (any, error) {
	var in struct{ Action string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		return nil, err
	}
	log.Printf("%s asked for (from %s)", in.Action, from(r))
	return true, s.Eng.Power(in.Action)
}

func (s *Server) wake(r *http.Request) (any, error) {
	var in struct{ Interface, MAC string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil {
		return nil, err
	}
	dev, err := s.card(in.Interface)
	if err != nil || dev == "" {
		return nil, errors.New("choose an interface that exists")
	}
	if err := diag.Wake(dev, in.MAC); err != nil {
		return nil, err
	}
	log.Printf("Wake-on-LAN sent to %s on %s (from %s)", in.MAC, dev, from(r))
	return true, nil
}

// traffic is who uses the network of one interface now. local looks at the
// machines of that network, else at those on the far side of it.
func (s *Server) traffic(r *http.Request) (any, error) {
	c := s.live()
	i := c.Iface(r.URL.Query().Get("interface"))
	if i == nil {
		return nil, errors.New("choose an interface that exists")
	}
	var locals []netip.Prefix
	var own []netip.Addr
	for _, x := range c.Interfaces {
		for _, p := range sysinfo.Prefixes(x.L3()) {
			own = append(own, p.Addr())
			if x.Type != "wan" {
				locals = append(locals, p.Masked())
			}
		}
	}
	in := func(l []netip.Prefix, a netip.Addr) bool {
		return slices.ContainsFunc(l, func(p netip.Prefix) bool { return p.Contains(a) })
	}
	var mine func(netip.Addr) bool
	if i.Type == "wan" { // every machine here, or everyone out there
		far := r.URL.Query().Get("filter") == "remote"
		mine = func(a netip.Addr) bool { return !slices.Contains(own, a) && in(locals, a) != far }
	} else {
		var near []netip.Prefix
		for _, p := range sysinfo.Prefixes(i.L3()) {
			near = append(near, p.Masked())
		}
		far := r.URL.Query().Get("filter") == "remote"
		mine = func(a netip.Addr) bool { return !slices.Contains(own, a) && in(near, a) != far }
	}
	hosts, err := s.watch.Hosts(mine, 30)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, l := range sysinfo.Leases(s.LeaseFile) {
		if l.Name != "*" {
			names[l.IP] = l.Name
		}
	}
	type row struct {
		diag.Host
		Name string `json:"name,omitempty"`
	}
	out := []row{}
	for _, h := range hosts {
		out = append(out, row{h, names[h.IP]})
	}
	return out, nil
}
