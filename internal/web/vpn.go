package web

import (
	"errors"
	"log"
	"net/http"
	"net/netip"
	"time"

	"rsc.io/qr"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/sysinfo"
	"aisense/internal/wg"
)

type vpnPeer struct {
	ID        string    `json:"id"`
	Online    bool      `json:"online"`
	Endpoint  string    `json:"endpoint"`
	Handshake time.Time `json:"handshake"`
	Received  uint64    `json:"received"`
	Sent      uint64    `json:"sent"`
	IP6       string    `json:"ip6,omitempty"`
}

type vpnView struct {
	Running bool      `json:"running"`
	Host    string    `json:"host"`    // what people connect to
	WAN     string    `json:"wan"`     // address of WAN
	Private bool      `json:"private"` // the Internet cannot reach that address directly
	MTU     int       `json:"mtu"`
	Peers   []vpnPeer `json:"peers"`
	Sites   []vpnPeer `json:"sites"`
	Share   string    `json:"share"` // what another site has to know
	Net6    string    `json:"net6"`  // the IPv6 network of the VPN at this moment
}

var carrierNAT = netip.MustParsePrefix("100.64.0.0/10")

// vpnHost returns the address devices connect to, and that of WAN.
func vpnHost(c *config.Config) (host string, wan netip.Addr) {
	for _, w := range c.WANs() {
		if w.Disabled || wan.IsValid() {
			continue
		}
		for _, p := range sysinfo.Prefixes(w.L3()) {
			if p.Addr().Is4() && !p.Addr().IsLinkLocalUnicast() {
				wan = p.Addr()
				host = wan.String()
				break
			}
		}
	}
	if name := c.PublicName(false); name != "" {
		host = name
	}
	if c.VPN.Host != "" {
		host = c.VPN.Host
	}
	return host, wan
}

// vpnStatus describes the VPN in effect now, not the draft.
func (s *Server) vpnStatus(*http.Request) (any, error) {
	c := s.live()
	host, wan := vpnHost(c)
	v := vpnView{Host: host, MTU: c.VPNMTU(), Peers: []vpnPeer{}, Sites: []vpnPeer{}}
	if wan.IsValid() {
		v.WAN, v.Private = wan.String(), wan.IsPrivate() || carrierNAT.Contains(wan)
	}
	c = compile.WithNet6(c, sysinfo.Prefixes)
	if n, ok := c.VPN.Net6(); ok {
		v.Net6 = n.Masked().String()
	}
	if compile.VPN(c, nil) == nil {
		return v, nil
	}
	v.Share, _ = compile.VPNSite(c, nil, host, sysinfo.Prefixes)
	seen, err := wg.Peers(config.VPNDevice)
	v.Running = err == nil
	for _, p := range c.VPN.Peers {
		pub, err := p.Public()
		if err != nil {
			continue
		}
		x := seen[pub]
		// Keys are renewed every 2 minutes while there is traffic.
		n := vpnPeer{ID: p.ID, Online: time.Since(x.Handshake) < 3*time.Minute, Endpoint: x.Endpoint, Handshake: x.Handshake, Received: x.Received, Sent: x.Sent}
		if a, ok := c.VPN.PeerIP6(p); ok {
			n.IP6 = a.String()
		}
		v.Peers = append(v.Peers, n)
	}
	for _, p := range c.VPN.Sites {
		if x := seen[p.PublicKey]; !p.Disabled {
			v.Sites = append(v.Sites, vpnPeer{ID: p.ID, Online: time.Since(x.Handshake) < 3*time.Minute, Endpoint: x.Endpoint, Handshake: x.Handshake, Received: x.Received, Sent: x.Sent})
		}
	}
	return v, nil
}

// vpnSite returns what the other side of one connection has to enter. It may
// hold the shared key, so this is a POST like vpnClient.
func (s *Server) vpnSite(r *http.Request) (any, error) {
	c := s.live()
	p := c.VPN.Site(r.PathValue("id"))
	if p == nil || !c.VPN.Enabled {
		return nil, errors.New("this site is not in effect yet. Press Apply first, and check that the VPN is on")
	}
	if c.VPN.Locked() {
		return nil, errors.New("the VPN keys were saved on another machine and cannot be decrypted here")
	}
	host, _ := vpnHost(c)
	log.Printf("site-to-site settings for %q shown to %s", p.Name, from(r))
	return compile.VPNSite(c, p, host, sysinfo.Prefixes)
}

// vpnClient returns the settings of one device as text and as a QR code. They
// contain its key, so this is a POST: accounts that only view may not call it.
func (s *Server) vpnClient(r *http.Request) (any, error) {
	c := s.live()
	p := c.VPN.Peer(r.PathValue("id"))
	if p == nil || p.Disabled || !c.VPN.Enabled {
		return nil, errors.New("this device is not in effect yet. Press Apply first, and check that the VPN and the device are on")
	}
	if c.VPN.Locked() {
		return nil, errors.New("the VPN keys were saved on another machine and cannot be decrypted here")
	}
	host, _ := vpnHost(c)
	if c.VPN.Host6 == "" {
		n := *c
		n.VPN.Host6 = compile.PublicHost(c, sysinfo.Prefixes, true)
		c = &n
	}
	text, err := compile.VPNClient(c, *p, host, sysinfo.Prefixes)
	if err != nil {
		return nil, err
	}
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil, err
	}
	rows := make([]string, code.Size)
	for y := range rows {
		b := make([]byte, code.Size)
		for x := range b {
			b[x] = '0'
			if code.Black(x, y) {
				b[x] = '1'
			}
		}
		rows[y] = string(b)
	}
	log.Printf("VPN settings of %q shown to %s", p.Name, from(r))
	return map[string]any{"name": p.Name, "config": text, "qr": rows}, nil
}
