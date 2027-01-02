package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"aisense/internal/usage"
)

// assistantFacts is what the assistant can look up that only this server knows.
// It sends what the pages show; no keys and no settings to paste elsewhere.
func (s *Server) assistantFacts(name string) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, "GET", "/", nil)
	if err != nil {
		return nil, err
	}
	switch name {
	case "get_gateways":
		return s.gateways(), nil
	case "get_devices":
		return s.devices(r)
	case "get_traffic":
		if s.Usage == nil {
			return nil, errors.New("the traffic is not counted")
		}
		now := s.Eng.Time()
		day := func(d int) string { return now.AddDate(0, 0, d).Format(time.DateOnly) }
		top := func(from string) []usage.Row {
			rows := s.Usage.Total(from, day(0))
			return rows[:min(len(rows), 50)]
		}
		return map[string]any{"today": top(day(0)), "last_7_days": top(day(-6)), "unit": "bytes"}, nil
	case "get_vpn":
		out, err := s.vpnStatus(r)
		if err != nil {
			return nil, err
		}
		v, ok := out.(vpnView)
		if !ok {
			return nil, errors.New("the VPN state cannot be read")
		}
		c := s.live()
		one := func(name string, p vpnPeer) map[string]any {
			return map[string]any{"name": name, "connected": p.Online, "from": p.Endpoint, "last_handshake": p.Handshake, "received": p.Received, "sent": p.Sent}
		}
		devices, sites := []any{}, []any{}
		for _, p := range v.Peers {
			if x := c.VPN.Peer(p.ID); x != nil {
				devices = append(devices, one(x.Name, p))
			}
		}
		for _, p := range v.Sites {
			if x := c.VPN.Site(p.ID); x != nil {
				sites = append(sites, one(x.Name, p))
			}
		}
		return map[string]any{"running": v.Running, "devices": devices, "sites": sites}, nil
	}
	return nil, errors.New("there is nothing like this to look up")
}
