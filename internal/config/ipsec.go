package config

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/secret"
)

// IPsec joins this network with others (tunnels) and lets phones and computers
// in with the VPN client they already have (mobile).
type IPsec struct {
	Tunnels []IPsecTunnel `json:"tunnels,omitempty"`
	Mobile  IPsecMobile   `json:"mobile,omitzero"`
	// The certificate of this machine for mobile clients, made here.
	CA    string `json:"ca,omitempty"`
	CAKey string `json:"ca_key,omitempty"`
	Cert  string `json:"cert,omitempty"`
	Key   string `json:"key,omitempty"`
	// CertHost is the name the certificate was made for.
	CertHost string `json:"cert_host,omitempty"`
}

// IPsecTunnel is what pfSense calls a phase 1 with its phase 2.
type IPsecTunnel struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Disabled bool     `json:"disabled,omitempty"`
	Peer     string   `json:"peer,omitempty"`     // address or name of the other side; empty: it connects to us
	Version  string   `json:"version,omitempty"`  // "" is IKEv2 | ikev1
	LocalID  string   `json:"local_id,omitempty"` // empty: the address
	RemoteID string   `json:"remote_id,omitempty"`
	PSK      string   `json:"psk,omitempty"`   // encrypted on disk
	Local    []string `json:"local,omitempty"` // empty: all LANs
	Remote   []string `json:"remote"`
	Enc      string   `json:"enc,omitempty"` // of both phases
	Hash     string   `json:"hash,omitempty"`
	DH       string   `json:"dh,omitempty"`
	PFS      string   `json:"pfs,omitempty"`   // "" same as DH | off | a group
	Life1    int      `json:"life1,omitempty"` // seconds; 0 is 28800
	Life2    int      `json:"life2,omitempty"` // 0 is 3600
	Admin    bool     `json:"admin,omitempty"` // the other side may open the admin page
}

type IPsecMobile struct {
	Enabled bool   `json:"enabled,omitempty"`
	Host    string `json:"host,omitempty"`    // name or address clients connect to
	Network string `json:"network,omitempty"` // addresses handed to clients
	Access  string `json:"access,omitempty"`  // home | all
	// Network6 is as Address6 of WireGuard: an own network, VPNFromWAN, or empty.
	Network6 string      `json:"network6,omitempty"`
	Users    []IPsecUser `json:"users,omitempty"`
	Enc      string      `json:"enc,omitempty"` // "" offers what phones and computers use
	Hash     string      `json:"hash,omitempty"`
	DH       string      `json:"dh,omitempty"`
}

type IPsecUser struct {
	ID       string `json:"id"`
	Name     string `json:"name"` // what they type to log in
	Disabled bool   `json:"disabled,omitempty"`
	Password string `json:"password,omitempty"` // encrypted on disk
}

const (
	ipsecPurpose = "ipsec"
	ipsecNetwork = "10.79.0.0/24"
)

var (
	// What the clients built into Windows and Apple devices can be set to.
	MobileEnc  = []string{"aes256", "aes128", "aes256gcm16", "aes128gcm16"}
	MobileHash = []string{"sha256", "sha384"}
	MobileDH   = []string{"modp2048", "ecp256", "ecp384"}
	IPsecEnc   = []string{"aes256", "aes192", "aes128", "aes256gcm16", "aes128gcm16"}
	IPsecHash  = []string{"sha256", "sha384", "sha512", "sha1"}
	IPsecDH    = []string{"modp2048", "modp3072", "modp4096", "ecp256", "ecp384", "ecp521", "curve25519", "modp1536", "modp1024"}
)

func or(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// Proposals are the IKE and ESP proposals in strongSwan's words.
func (t IPsecTunnel) Proposals() (ike, esp string) {
	enc, hash, dh := or(t.Enc, "aes256"), or(t.Hash, "sha256"), or(t.DH, "modp2048")
	if strings.Contains(enc, "gcm") { // authenticates by itself
		ike, esp = enc+"-prf"+hash+"-"+dh, enc
	} else {
		ike, esp = enc+"-"+hash+"-"+dh, enc+"-"+hash
	}
	if t.PFS != "off" {
		esp += "-" + or(t.PFS, dh)
	}
	return ike, esp
}

// Active reports whether IPsec has to run.
func (v IPsec) Active() bool {
	return v.Mobile.Enabled || slices.ContainsFunc(v.Tunnels, func(t IPsecTunnel) bool { return !t.Disabled })
}

func (v *IPsec) Tunnel(id string) *IPsecTunnel {
	for i := range v.Tunnels {
		if v.Tunnels[i].ID == id {
			return &v.Tunnels[i]
		}
	}
	return nil
}

func (v *IPsec) User(id string) *IPsecUser {
	for i := range v.Mobile.Users {
		if v.Mobile.Users[i].ID == id {
			return &v.Mobile.Users[i]
		}
	}
	return nil
}

func (v *IPsec) secrets() []*string {
	l := []*string{&v.CAKey, &v.Key}
	for i := range v.Tunnels {
		l = append(l, &v.Tunnels[i].PSK)
	}
	for i := range v.Mobile.Users {
		l = append(l, &v.Mobile.Users[i].Password)
	}
	return l
}

func (v IPsec) Locked() bool {
	return slices.ContainsFunc(v.secrets(), func(s *string) bool { return secret.Sealed(*s) })
}

func (v *IPsec) HideSecrets() {
	for _, s := range v.secrets() {
		*s = ""
	}
}

// KeepSecrets takes what HideSecrets removed, or what was left blank, from o.
func (v *IPsec) KeepSecrets(o *IPsec) {
	keep := func(s *string, old string) {
		if *s == "" {
			*s = old
		}
	}
	keep(&v.CAKey, o.CAKey)
	keep(&v.Key, o.Key)
	for i := range v.Tunnels {
		if t := o.Tunnel(v.Tunnels[i].ID); t != nil {
			keep(&v.Tunnels[i].PSK, t.PSK)
		}
	}
	for i := range v.Mobile.Users {
		if u := o.User(v.Mobile.Users[i].ID); u != nil {
			keep(&v.Mobile.Users[i].Password, u.Password)
		}
	}
}

// rsaCert makes a key and certificate. RSA, because the VPN clients built into
// phones and Windows all accept it.
func rsaCert(name, caCert, caKey string) (cert, key string, err error) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return "", "", err
	}
	t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: name}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), BasicConstraintsValid: true}
	parent, signer := t, k
	if caCert == "" {
		t.IsCA, t.KeyUsage = true, x509.KeyUsageCertSign|x509.KeyUsageCRLSign
	} else {
		// Apple asks for at most 825 days for a server certificate.
		t.NotAfter = time.Now().AddDate(0, 0, 820)
		t.KeyUsage = x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
		t.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
		if ip := net.ParseIP(name); ip != nil {
			t.IPAddresses = []net.IP{ip}
		} else {
			t.DNSNames = []string{name}
		}
		c, _ := pem.Decode([]byte(caCert))
		p, _ := pem.Decode([]byte(caKey))
		if c == nil || p == nil {
			return "", "", fmt.Errorf("the certificate authority cannot be read")
		}
		if parent, err = x509.ParseCertificate(c.Bytes); err != nil {
			return "", "", err
		}
		if signer, err = x509.ParsePKCS1PrivateKey(p.Bytes); err != nil {
			return "", "", err
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, t, parent, &k.PublicKey, signer)
	if err != nil {
		return "", "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})), nil
}

// Net6 is the IPv6 network handed to phones and computers, if there is one.
func (m IPsecMobile) Net6() (netip.Prefix, bool) {
	p, err := netip.ParsePrefix(m.Network6)
	return p, err == nil && p.Addr().Is6() && !p.Addr().Is4In6()
}

// ServerCert returns the certificate to serve host with: the one given while it
// still fits, a new one from the authority otherwise.
func (v IPsec) ServerCert(host, cert, key string) (string, string, error) {
	ca, _ := pem.Decode([]byte(v.CA))
	b, _ := pem.Decode([]byte(cert))
	if ca != nil && b != nil && key != "" {
		a, errA := x509.ParseCertificate(ca.Bytes)
		c, errC := x509.ParseCertificate(b.Bytes)
		if errA == nil && errC == nil && c.CheckSignatureFrom(a) == nil && c.VerifyHostname(host) == nil && time.Until(c.NotAfter) > 60*24*time.Hour {
			return cert, key, nil
		}
	}
	return rsaCert(host, v.CA, v.CAKey)
}

// Complete fills in defaults and makes the certificate of the mobile server. A
// certificate near its end is made again, under the same authority.
func (v *IPsec) Complete() {
	m := &v.Mobile
	if !m.Enabled {
		return
	}
	if m.Network == "" {
		m.Network = ipsecNetwork
	}
	if m.Access == "" {
		m.Access = "home"
	}
	if v.Locked() || m.Host == "" && !m.Enabled {
		return
	}
	var err error
	if v.CA == "" || v.CAKey == "" {
		if v.CA, v.CAKey, err = rsaCert("AiSense IPsec CA", "", ""); err != nil {
			return
		}
		v.Cert = ""
	}
	// With no address entered the certificate is made when the server starts,
	// for the address it has then.
	if m.Host == "" {
		v.Cert, v.Key, v.CertHost = "", "", ""
		return
	}
	old := false
	if b, _ := pem.Decode([]byte(v.Cert)); b != nil {
		if c, err := x509.ParseCertificate(b.Bytes); err == nil {
			old = time.Until(c.NotAfter) < 60*24*time.Hour
		}
	}
	if v.Cert == "" || v.Key == "" || v.CertHost != m.Host || old {
		if v.Cert, v.Key, err = rsaCert(m.Host, v.CA, v.CAKey); err == nil {
			v.CertHost = m.Host
		}
	}
}

func (c *Config) validateIPsec() error {
	v := c.IPsec
	if len(v.Tunnels) > 50 || len(v.Mobile.Users) > 500 {
		return fmt.Errorf("IPsec: too many tunnels or users")
	}
	var lans []netip.Prefix
	for _, i := range c.Interfaces {
		if p, err := netip.ParsePrefix(i.Address); err == nil && i.Type == "lan" {
			lans = append(lans, p.Masked())
		}
	}
	id := func(s string) bool { return len(s) <= 200 && !strings.ContainsAny(s, " \t\r\n\"'{}=#,") }
	ids := map[string]bool{}
	for _, t := range v.Tunnels {
		if !reIfaceID.MatchString(t.ID) || ids[t.ID] {
			return fmt.Errorf("IPsec: bad or repeated ID of a tunnel")
		}
		ids[t.ID] = true
		if strings.TrimSpace(t.Name) == "" || len(t.Name) > 64 {
			return fmt.Errorf("IPsec: every tunnel needs a name")
		}
		if t.Peer != "" && Domain(t.Peer) == "" && !isIP(t.Peer) {
			return fmt.Errorf("IPsec of %s: %q is not a host name or an IP address", t.Name, t.Peer)
		}
		if t.RemoteID == "" && !isIP(t.Peer) {
			return fmt.Errorf("IPsec of %s: enter the identifier of the other side, since its address is not known", t.Name)
		}
		if !id(t.LocalID) || !id(t.RemoteID) {
			return fmt.Errorf("IPsec of %s: an identifier has no spaces or quotes", t.Name)
		}
		if t.Version != "" && t.Version != "ikev1" {
			return fmt.Errorf("IPsec of %s: unknown key exchange version", t.Name)
		}
		if !secret.Sealed(t.PSK) && (len(t.PSK) < 8 || len(t.PSK) > 256) {
			return fmt.Errorf("IPsec of %s: the pre-shared key needs at least 8 characters", t.Name)
		}
		if (t.Enc != "" && !slices.Contains(IPsecEnc, t.Enc)) || (t.Hash != "" && !slices.Contains(IPsecHash, t.Hash)) ||
			(t.DH != "" && !slices.Contains(IPsecDH, t.DH)) || (t.PFS != "" && t.PFS != "off" && !slices.Contains(IPsecDH, t.PFS)) {
			return fmt.Errorf("IPsec of %s: unknown encryption setting", t.Name)
		}
		for _, life := range []int{t.Life1, t.Life2} {
			if life != 0 && (life < 300 || life > 604800) {
				return fmt.Errorf("IPsec of %s: a lifetime is between 300 and 604800 seconds", t.Name)
			}
		}
		if len(t.Remote) == 0 {
			return fmt.Errorf("IPsec of %s: enter the networks of the other side", t.Name)
		}
		for _, n := range append(slices.Clone(t.Local), t.Remote...) {
			p, err := netip.ParsePrefix(n)
			if err != nil || !p.Addr().Is4() || p != p.Masked() || p.Bits() < 8 {
				return fmt.Errorf("IPsec of %s: %q is not an IPv4 network such as 10.0.0.0/24", t.Name, n)
			}
		}
		for _, n := range t.Remote {
			r, _ := netip.ParsePrefix(n)
			for _, l := range lans {
				if !t.Disabled && r.Overlaps(l) {
					return fmt.Errorf("IPsec of %s: %s is also a network here; the two sides need different ones", t.Name, n)
				}
			}
		}
	}
	m := v.Mobile
	if !m.Enabled {
		return nil
	}
	if m.Host != "" && Domain(m.Host) == "" && !isIP(m.Host) {
		return fmt.Errorf("IPsec: enter the name or public address clients connect to; the certificate is made for it")
	}
	if p, err := netip.ParsePrefix(m.Network); err != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() || p != p.Masked() || p.Bits() < 16 || p.Bits() > 29 {
		return fmt.Errorf("IPsec: enter a private network for the clients, like %s", ipsecNetwork)
	} else {
		for _, l := range lans {
			if p.Overlaps(l) {
				return fmt.Errorf("IPsec: the network %s is already used by %s", p, "LAN")
			}
		}
	}
	if six, ok := m.Net6(); m.Network6 != "" && m.Network6 != VPNFromWAN {
		if !ok || !six.Addr().IsPrivate() || six.Bits() < 64 || six.Bits() > 112 {
			return fmt.Errorf("IPsec: enter a private IPv6 address with its network, like fd10:79::1/64")
		}
		if w, ok := c.VPN.Net6(); ok && c.VPN.Enabled && w.Overlaps(six) {
			return fmt.Errorf("IPsec: the network %s is already used by %s", six.Masked(), "WireGuard")
		}
		if o, ok := c.OpenVPN.Net6(); ok && c.OpenVPN.Enabled && o.Overlaps(six) {
			return fmt.Errorf("IPsec: the network %s is already used by %s", six.Masked(), "OpenVPN")
		}
	}
	if (m.Enc != "" && !slices.Contains(MobileEnc, m.Enc)) || (m.Hash != "" && !slices.Contains(MobileHash, m.Hash)) || (m.DH != "" && !slices.Contains(MobileDH, m.DH)) {
		return fmt.Errorf("IPsec: unknown encryption setting for phones and computers")
	}
	if m.Access != "home" && m.Access != "all" {
		return fmt.Errorf("IPsec: choose what may be reached")
	}
	seen := map[string]bool{}
	for _, u := range m.Users {
		if !reIfaceID.MatchString(u.ID) || ids[u.ID] {
			return fmt.Errorf("IPsec: bad or repeated ID of a user")
		}
		ids[u.ID] = true
		if u.Name == "" || !id(u.Name) || seen[u.Name] {
			return fmt.Errorf("IPsec: every user needs a user name of its own, without spaces and quotes")
		}
		seen[u.Name] = true
		if !secret.Sealed(u.Password) && (len(u.Password) < 8 || len(u.Password) > 128) {
			return fmt.Errorf("IPsec of %s: the password needs at least 8 characters", u.Name)
		}
	}
	return nil
}
