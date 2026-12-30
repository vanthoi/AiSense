package config

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"aisense/internal/secret"
	"aisense/internal/wg"
)

// Site is another network joined to this one over the VPN, for good. The other
// end may be AiSense, pfSense or anything else that speaks WireGuard.
type Site struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Disabled  bool     `json:"disabled,omitempty"`
	PublicKey string   `json:"public_key"`
	Shared    bool     `json:"shared,omitempty"` // a second key, the same on both sides
	SharedKey string   `json:"shared_key,omitempty"`
	Host      string   `json:"host,omitempty"`  // name or IP; empty: the other side connects to us
	Port      int      `json:"port,omitempty"`  // 0 is 51820
	Networks  []string `json:"networks"`        // behind the other side
	Reach     []string `json:"reach,omitempty"` // LANs the other side may open connections to
	Admin     bool     `json:"admin,omitempty"`
}

func (s Site) EffectivePort() int {
	if s.Port == 0 {
		return 51820
	}
	return s.Port
}

func (v *VPN) Site(id string) *Site {
	for i := range v.Sites {
		if v.Sites[i].ID == id {
			return &v.Sites[i]
		}
	}
	return nil
}

func (c *Config) validateSites(own netip.Prefix) error {
	ids, names, keys := map[string]bool{}, map[string]bool{}, map[string]bool{}
	type used struct {
		p    netip.Prefix
		name string
	}
	nets := []used{{own.Masked(), "VPN"}}
	for _, i := range c.Interfaces {
		if p, err := netip.ParsePrefix(i.Address); err == nil && !i.Disabled {
			nets = append(nets, used{p.Masked(), i.Name})
		}
	}
	for n := range c.VPN.Sites {
		s := &c.VPN.Sites[n]
		if !reID.MatchString(s.ID) || ids[s.ID] {
			return fmt.Errorf("site-to-site: ID %q is invalid or duplicated", s.ID)
		}
		ids[s.ID] = true
		s.Name = strings.TrimSpace(s.Name)
		if err := plainText("name of the site", s.Name); err != nil {
			return err
		}
		if s.Name == "" {
			return errors.New("site-to-site: give the other site a name")
		}
		if names[strings.ToLower(s.Name)] {
			return fmt.Errorf("site-to-site: there are two sites named %q", s.Name)
		}
		names[strings.ToLower(s.Name)] = true
		s.PublicKey = strings.TrimSpace(s.PublicKey)
		if !wg.ValidKey(s.PublicKey) {
			return fmt.Errorf("site-to-site, %s: the public key is not valid. It has 44 characters and ends in =", s.Name)
		}
		if keys[s.PublicKey] {
			return fmt.Errorf("site-to-site, %s: another site has the same public key", s.Name)
		}
		keys[s.PublicKey] = true
		if own, err := wg.PublicKey(c.VPN.PrivateKey); err == nil && own == s.PublicKey {
			return fmt.Errorf("site-to-site, %s: this is the key of this machine. Enter the one of the other side", s.Name)
		}
		if s.Shared && !secret.Sealed(s.SharedKey) && !wg.ValidKey(s.SharedKey) {
			return fmt.Errorf("site-to-site, %s: the shared key is not valid. It has 44 characters and ends in =", s.Name)
		}
		if _, err := netip.ParseAddr(s.Host); s.Host != "" && err != nil && (len(s.Host) > 253 || !reHostName.MatchString(s.Host)) {
			return fmt.Errorf("site-to-site, %s: %q is neither a name such as office.example.com nor an IP address", s.Name, s.Host)
		}
		if s.Port < 0 || s.Port > 65535 {
			return fmt.Errorf("site-to-site, %s: port %d is not valid", s.Name, s.Port)
		}
		if len(s.Networks) == 0 || len(s.Networks) > 64 {
			return fmt.Errorf("site-to-site, %s: enter the networks of the other side, such as 192.168.20.0/24", s.Name)
		}
		for i, t := range s.Networks {
			p, err := netip.ParsePrefix(strings.TrimSpace(t))
			if err != nil || !p.Addr().Is4() || p.Bits() < 8 || p.Addr().IsLoopback() || p.Addr().IsMulticast() || p.Addr().IsLinkLocalUnicast() {
				return fmt.Errorf("site-to-site, %s: %q is not an IPv4 network such as 192.168.20.0/24", s.Name, t)
			}
			p = p.Masked()
			for _, u := range nets {
				if p.Overlaps(u.p) && !s.Disabled {
					return fmt.Errorf("site-to-site, %s: the network %s is also used by %s here. Both sides need different networks: change the LAN address of one of them", s.Name, p, u.name)
				}
			}
			if !s.Disabled {
				nets = append(nets, used{p, s.Name})
			}
			s.Networks[i] = p.String()
		}
		for _, id := range s.Reach {
			if i := c.Iface(id); i == nil || i.Type == "wan" {
				return fmt.Errorf("site-to-site, %s: the interface %q does not exist any more, choose again what the other side may reach", s.Name, id)
			}
		}
	}
	return nil
}

// keepReach forgets interfaces that this machine does not have.
func (v *VPN) keepReach(c *Config) {
	for i := range v.Sites {
		v.Sites[i].Reach = slices.DeleteFunc(slices.Clone(v.Sites[i].Reach), func(id string) bool { x := c.Iface(id); return x == nil || x.Type == "wan" })
	}
}
