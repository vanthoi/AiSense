package config

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"

	"aisense/internal/secret"
	"aisense/internal/wg"
)

// VPN lets people reach this network from outside, with WireGuard.
type VPN struct {
	Enabled  bool   `json:"enabled,omitempty"`
	Address  string `json:"address,omitempty"`  // of this machine inside the VPN, with the size of its network
	Address6 string `json:"address6,omitempty"` // the same for IPv6, such as "fd10:77::1/64", or "wan"; empty: IPv4 only
	Port     int    `json:"port,omitempty"`     // UDP; 0 is 51820
	Host     string `json:"host,omitempty"`     // name or address people connect to; empty is the address of WAN
	// Host6 is a name or IPv6 address for devices that connect over IPv6.
	Host6      string `json:"host6,omitempty"`
	MTU        int    `json:"mtu,omitempty"` // 0 is automatic
	PrivateKey string `json:"private_key,omitempty"`
	Peers      []Peer `json:"peers,omitempty"`
	Sites      []Site `json:"sites,omitempty"`
}

// Peer is one device that may connect. Its keys are made here, so that its
// settings can be shown again as a QR code.
type Peer struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Disabled   bool   `json:"disabled,omitempty"`
	IP         string `json:"ip,omitempty"`     // empty: the next free one
	IP6        string `json:"ip6,omitempty"`    // empty: made from IP, see PeerIP6
	Family     string `json:"family,omitempty"` // empty: both | ipv4 | ipv6 (the rest goes outside) | ipv6only (the rest is cut off)
	Via        string `json:"via,omitempty"`    // empty: to Host | ipv6: to Host6
	Access     string `json:"access"`           // home: only the LANs | all: the Internet through here as well
	Admin      bool   `json:"admin,omitempty"`  // may open SSH and the admin page
	PrivateKey string `json:"private_key,omitempty"`
	SharedKey  string `json:"shared_key,omitempty"`
	// PublicKey is set for a device that made its key itself, as one moved from
	// another firewall did. Its settings cannot be shown here.
	PublicKey string `json:"public_key,omitempty"`
}

// Only6 reports whether the device has an IPv6 address alone in the VPN.
func (p Peer) Only6() bool { return p.Family == "ipv6" || p.Family == "ipv6only" }

// Public is the key this machine knows the device by.
func (p Peer) Public() (string, error) {
	if p.PublicKey != "" {
		return p.PublicKey, nil
	}
	return wg.PublicKey(p.PrivateKey)
}

const (
	// VPNDevice is the network device of the VPN. It is not "wg0", which
	// someone may already use for a tunnel of their own.
	VPNDevice  = "vpn0"
	vpnPurpose = "vpn"
	vpnAddress = "10.77.0.1/24"
	// VPNFromWAN as Address6 takes a part of the prefix the provider gives.
	VPNFromWAN = "wan"
)

var reHostName = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z][a-zA-Z0-9-]{0,61}[a-zA-Z0-9]$`)

func (v VPN) EffectivePort() int {
	if v.Port == 0 {
		return 51820
	}
	return v.Port
}

// OwnVPN6 is the IPv6 address WireGuard takes when it makes its own. Phones and
// computers rank an fd address below IPv4, so sites that have both would never
// be reached by IPv6. The block kept for documentation is routed nowhere, is
// ranked like any public one, and leaves through this machine by NAT.
const OwnVPN6 = "2001:db8:a153:77::1/64"

var ownBlock = netip.MustParsePrefix("2001:db8:a153::/48")

// Private says whether an address is one of the inside: private, or of the
// block WireGuard makes its own addresses from.
func Private(a netip.Addr) bool { return a.IsPrivate() || ownBlock.Contains(a) }

// Net6 is the IPv6 address of this machine inside the VPN, when there is one.
func (v VPN) Net6() (netip.Prefix, bool) {
	p, err := netip.ParsePrefix(v.Address6)
	return p, err == nil && p.Addr().Is6() && !p.Addr().Is4In6()
}

// PeerIP6 is the IPv6 address of a device. One without its own gets the number
// its IPv4 address has in the network: 10.77.0.2 becomes fd10:77::2.
func (v VPN) PeerIP6(p Peer) (netip.Addr, bool) {
	six, ok := v.Net6()
	if !ok || p.Family == "ipv4" {
		return netip.Addr{}, false
	}
	if a, err := netip.ParseAddr(p.IP6); err == nil {
		return a, true
	}
	four, e1 := netip.ParsePrefix(v.Address)
	a, e2 := netip.ParseAddr(p.IP)
	if e1 != nil || e2 != nil || !a.Is4() || !four.Contains(a) {
		return netip.Addr{}, false
	}
	n, base, host := six.Masked().Addr().As16(), four.Masked().Addr().As4(), a.As4()
	offset := binary.BigEndian.Uint32(host[:]) - binary.BigEndian.Uint32(base[:])
	binary.BigEndian.PutUint32(n[12:], binary.BigEndian.Uint32(n[12:])|offset)
	return netip.AddrFrom16(n), true
}

// VPNMTU is the largest packet inside the VPN. WireGuard adds up to 80 bytes,
// and the result has to fit through WAN.
func (c *Config) VPNMTU() int {
	if c.VPN.MTU != 0 {
		return c.VPN.MTU
	}
	m := 1420
	for _, w := range c.WANs() {
		m = min(m, w.L3MTU()-80)
	}
	return max(m, 576)
}

func (v *VPN) Peer(id string) *Peer {
	for i := range v.Peers {
		if v.Peers[i].ID == id {
			return &v.Peers[i]
		}
	}
	return nil
}

func (v *VPN) secrets() []*string {
	l := []*string{&v.PrivateKey}
	for i := range v.Peers {
		l = append(l, &v.Peers[i].PrivateKey, &v.Peers[i].SharedKey)
	}
	for i := range v.Sites {
		if v.Sites[i].Shared {
			l = append(l, &v.Sites[i].SharedKey)
		}
	}
	return l
}

// Locked reports whether a key could not be decrypted.
func (v VPN) Locked() bool {
	return slices.ContainsFunc(v.secrets(), func(s *string) bool { return secret.Sealed(*s) })
}

// HideSecrets removes the keys, for showing the settings.
func (v *VPN) HideSecrets() {
	for _, s := range v.secrets() {
		*s = ""
	}
}

// KeepSecrets takes keys that HideSecrets removed from o.
func (v *VPN) KeepSecrets(o *VPN) {
	keep := func(s *string, old string) {
		if *s == "" {
			*s = old
		}
	}
	keep(&v.PrivateKey, o.PrivateKey)
	for i := range v.Peers {
		if p := o.Peer(v.Peers[i].ID); p != nil {
			keep(&v.Peers[i].PrivateKey, p.PrivateKey)
			keep(&v.Peers[i].SharedKey, p.SharedKey)
		}
	}
	for i := range v.Sites {
		if s := o.Site(v.Sites[i].ID); s != nil && v.Sites[i].Shared && s.Shared {
			keep(&v.Sites[i].SharedKey, s.SharedKey)
		}
	}
}

// Complete makes missing keys and hands out missing addresses. A VPN that is
// off and has nobody in it forgets its key: that is the way to start afresh.
func (v *VPN) Complete() {
	if !v.Enabled && len(v.Peers)+len(v.Sites) == 0 {
		v.PrivateKey = ""
		return
	}
	if v.Address == "" {
		v.Address = vpnAddress
	}
	if v.PrivateKey == "" {
		v.PrivateKey = wg.NewPrivateKey()
	}
	for i := range v.Sites {
		if s := &v.Sites[i]; !s.Shared {
			s.SharedKey = ""
		} else if s.SharedKey == "" {
			s.SharedKey = wg.NewSharedKey()
		}
	}
	pfx, err := netip.ParsePrefix(v.Address)
	used := map[string]bool{}
	for i := range v.Peers {
		p := &v.Peers[i]
		if p.PublicKey == "" && p.PrivateKey == "" {
			p.PrivateKey = wg.NewPrivateKey()
		}
		if p.PublicKey == "" && p.SharedKey == "" {
			p.SharedKey = wg.NewSharedKey()
		}
		// After the network was changed everyone needs a new address.
		if a, e := netip.ParseAddr(p.IP); err == nil && e == nil && !pfx.Contains(a) {
			p.IP = ""
		}
		used[p.IP] = true
	}
	if err != nil {
		return // Validate explains it
	}
	next := pfx.Masked().Addr()
	for i := range v.Peers {
		if v.Peers[i].IP != "" {
			continue
		}
		for next = next.Next(); usableIP(pfx, next) != nil || used[next.String()]; next = next.Next() {
			if !pfx.Contains(next) {
				return
			}
		}
		v.Peers[i].IP = next.String()
	}
}

// usableIP checks that a device in the network of the server s can have a.
func usableIP(s netip.Prefix, a netip.Addr) error {
	if !s.Contains(a) || a == s.Addr() || a == s.Masked().Addr() || !s.Contains(a.Next()) {
		return fmt.Errorf("VPN: %s is not a free address in %s", a, s.Masked())
	}
	return nil
}

func (c *Config) validateVPN() error {
	v := &c.VPN
	if !v.Enabled && len(v.Peers)+len(v.Sites) == 0 && v.Address == "" {
		return nil
	}
	pfx, err := netip.ParsePrefix(v.Address)
	if err != nil || !pfx.Addr().Is4() || pfx.Bits() < 16 || pfx.Bits() > 29 || !pfx.Addr().IsPrivate() || pfx.Addr() == pfx.Masked().Addr() || !pfx.Contains(pfx.Addr().Next()) {
		return fmt.Errorf("VPN: the address %q must be a private one such as %s, with a network size from /16 to /29", v.Address, vpnAddress)
	}
	if p := v.EffectivePort(); p < 1 || p > 65535 || slices.Contains([]int{53, 67, 68, 546}, p) {
		return fmt.Errorf("VPN: port %d cannot be used", p)
	}
	if a, err := netip.ParseAddr(v.Host); v.Host != "" && (err != nil || a.Zone() != "" || a.IsLinkLocalUnicast()) && (len(v.Host) > 253 || !reHostName.MatchString(v.Host)) {
		return fmt.Errorf("VPN: %q is neither a name such as vpn.example.com nor an IP address", v.Host)
	}
	six, has6 := v.Net6()
	if v.Address6 != "" && v.Address6 != VPNFromWAN && (!has6 || six.Bits() < 48 || six.Bits() > 112 || !six.Addr().IsGlobalUnicast() || six.Addr() == six.Masked().Addr()) {
		return fmt.Errorf("VPN: the IPv6 address %q must be one such as fd10:77::1/64, with a prefix from /48 to /112", v.Address6)
	}
	if a, err := netip.ParseAddr(v.Host6); v.Host6 != "" && (err != nil || !a.Is6() || a.Zone() != "" || a.IsLinkLocalUnicast()) && (len(v.Host6) > 253 || !reHostName.MatchString(v.Host6)) {
		return fmt.Errorf("VPN: %q is neither a name such as vpn.example.com nor an IPv6 address", v.Host6)
	}
	if v.MTU != 0 && (v.MTU < 1280 || v.MTU > 1440) {
		return fmt.Errorf("VPN: MTU %d must be between 1280 and 1440", v.MTU)
	}
	if v.Enabled {
		if err := c.vpnConflicts(pfx); err != nil {
			return err
		}
	}
	if err := c.validateSites(pfx); err != nil {
		return err
	}
	optional := map[*string]bool{} // a device with its own key has none here
	for i := range v.Peers {
		if v.Peers[i].PublicKey != "" {
			optional[&c.VPN.Peers[i].PrivateKey], optional[&c.VPN.Peers[i].SharedKey] = true, true
		}
	}
	for _, k := range v.secrets() {
		if *k == "" && optional[k] {
			continue
		}
		if !secret.Sealed(*k) && !wg.ValidKey(*k) && (v.Enabled || len(v.Peers)+len(v.Sites) > 0) {
			return errors.New("VPN: a key is missing or damaged")
		}
	}
	ids, names, ips := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, p := range v.Peers {
		if !reID.MatchString(p.ID) || ids[p.ID] {
			return fmt.Errorf("VPN: device ID %q is invalid or duplicated", p.ID)
		}
		if err := plainText("VPN device name", p.Name); err != nil {
			return err
		}
		n := strings.ToLower(strings.TrimSpace(p.Name))
		if n == "" {
			return errors.New("VPN: a device needs a name")
		}
		if names[n] {
			return fmt.Errorf("VPN: there are two devices named %q", p.Name)
		}
		if p.PublicKey != "" && !wg.ValidKey(p.PublicKey) {
			return fmt.Errorf("VPN: the public key of %s is not valid", p.Name)
		}
		if p.Family != "" && p.Family != "ipv4" && !p.Only6() || p.Only6() && v.Enabled && v.Address6 == "" {
			return fmt.Errorf("VPN: %s cannot use IPv6 only while the VPN has no IPv6", p.Name)
		}
		if p.Access != "home" && p.Access != "all" {
			return fmt.Errorf("VPN: invalid access %q", p.Access)
		}
		a, err := netip.ParseAddr(p.IP)
		if err != nil {
			return fmt.Errorf("VPN: there is no free address for %q, choose a larger network", p.Name)
		}
		if err := usableIP(pfx, a); err != nil {
			return err
		}
		if ips[p.IP] {
			return fmt.Errorf("VPN: two devices have the address %s", p.IP)
		}
		if p.IP6 != "" {
			a, err := netip.ParseAddr(p.IP6)
			if err != nil || !has6 || !six.Contains(a) {
				return fmt.Errorf("VPN: %s is not an address in the IPv6 network of the VPN", p.IP6)
			}
		}
		if a, ok := v.PeerIP6(p); ok {
			if a == six.Addr() || ips[a.String()] {
				return fmt.Errorf("VPN: the address %s is used twice", a)
			}
			ips[a.String()] = true
		}
		ids[p.ID], names[n], ips[p.IP] = true, true, true
	}
	return nil
}

// vpnConflicts finds networks and ports that are already in use.
func (c *Config) vpnConflicts(pfx netip.Prefix) error {
	six, has6 := c.VPN.Net6()
	for _, i := range c.Interfaces {
		if p, err := netip.ParsePrefix(i.IPv6.Address); has6 && err == nil && i.IPv6.Mode == "static" && p.Overlaps(six) {
			return fmt.Errorf("VPN: the network %s is already used by %s, choose another one", six.Masked(), i.Name)
		}
		if p, err := netip.ParsePrefix(i.Address); err == nil && i.Mode == "static" && p.Overlaps(pfx) {
			return fmt.Errorf("VPN: the network %s is already used by %s, choose another one", pfx.Masked(), i.Name)
		}
	}
	for _, f := range c.PortForwards {
		if i := c.Iface(f.Interface); !f.Enabled || f.Proto == "tcp" || i == nil || i.Type != "wan" {
			continue
		}
		a, b, isRange := strings.Cut(f.Port, "-")
		if !isRange {
			b = a
		}
		lo, _ := parsePort(a)
		hi, _ := parsePort(b)
		if p := c.VPN.EffectivePort(); lo <= p && p <= hi {
			return fmt.Errorf("VPN: UDP port %d is already forwarded by port NAT %q", p, f.Description)
		}
	}
	return nil
}
