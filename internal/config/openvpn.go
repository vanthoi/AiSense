package config

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/secret"
)

// OpenVPN lets people reach this network with OpenVPN. Its certificates are
// made here, so there is nothing to set up elsewhere.
type OpenVPN struct {
	Enabled bool   `json:"enabled,omitempty"`
	Proto   string `json:"proto,omitempty"`   // udp (default) | tcp
	Port    int    `json:"port,omitempty"`    // 0 is 1194
	Address string `json:"address,omitempty"` // of this machine inside the VPN, with the size of its network
	Host    string `json:"host,omitempty"`    // name or IPv4 address people connect to; empty is the address of WAN
	// Address6 is as for WireGuard: an own network, VPNFromWAN, or empty.
	Address6 string        `json:"address6,omitempty"`
	Host6    string        `json:"host6,omitempty"` // name or IPv6 address, for users who connect over IPv6
	CA       string        `json:"ca,omitempty"`
	CAKey    string        `json:"ca_key,omitempty"`
	Cert     string        `json:"cert,omitempty"` // of this machine
	Key      string        `json:"key,omitempty"`
	TLSKey   string        `json:"tls_key,omitempty"` // shared by all; unknown senders get no answer
	Users    []OpenVPNUser `json:"users,omitempty"`
	Cipher   string        `json:"cipher,omitempty"`  // of the data; "" lets both sides pick a modern one
	Digest   string        `json:"digest,omitempty"`  // "" is SHA256
	TLSMin   string        `json:"tls_min,omitempty"` // "" is 1.2 | 1.3
	Rekey    int           `json:"rekey,omitempty"`   // seconds between new keys; 0 is 3600
}

type OpenVPNUser struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Disabled bool   `json:"disabled,omitempty"`
	IP       string `json:"ip,omitempty"` // empty: the next free one
	Access   string `json:"access"`       // home: only the LANs | all: the Internet through here as well
	Admin    bool   `json:"admin,omitempty"`
	// Family is what goes through the VPN when it has IPv6, Via how the user
	// reaches it: as for a device of WireGuard.
	// AskPassword wants a password besides the file. Password is what was typed
	// in the page, kept only until PassHash is made of it.
	AskPassword bool   `json:"ask_password,omitempty"`
	Password    string `json:"password,omitempty"`
	PassHash    string `json:"pass_hash,omitempty"`
	Family      string `json:"family,omitempty"`
	Via         string `json:"via,omitempty"`
	Cert        string `json:"cert,omitempty"`
	Key         string `json:"key,omitempty"`
	// CN is the name in a certificate made elsewhere; empty for one made here.
	CN string `json:"cn,omitempty"`
}

// Net6 is the IPv6 network of the VPN, if it has one.
func (v OpenVPN) Net6() (netip.Prefix, bool) {
	p, err := netip.ParsePrefix(v.Address6)
	return p, err == nil && p.Addr().Is6() && !p.Addr().Is4In6()
}

// UserIP6 is the IPv6 address of a user: the number its IPv4 address has.
func (v OpenVPN) UserIP6(u OpenVPNUser) (netip.Addr, bool) {
	return VPN{Address: v.Address, Address6: v.Address6}.PeerIP6(Peer{IP: u.IP, Family: u.Family})
}

// CommonName is what the server knows this user by.
func (u OpenVPNUser) CommonName() string {
	if u.CN != "" {
		return u.CN
	}
	return u.ID
}

var (
	OpenVPNCiphers = []string{"AES-256-GCM", "AES-128-GCM", "CHACHA20-POLY1305", "AES-256-CBC"}
	OpenVPNDigests = []string{"SHA256", "SHA384", "SHA512", "SHA1"}
)

// Crypto are the settings both sides have to agree on.
func (v OpenVPN) Crypto() (ciphers, digest, tlsMin string) {
	ciphers, digest, tlsMin = "AES-256-GCM:AES-128-GCM:CHACHA20-POLY1305", "SHA256", "1.2"
	if v.Cipher != "" {
		ciphers = v.Cipher
	}
	if v.Digest != "" {
		digest = v.Digest
	}
	if v.TLSMin != "" {
		tlsMin = v.TLSMin
	}
	return
}

const (
	OpenVPNDevice  = "ovpn0"
	openvpnPurpose = "openvpn"
	openvpnAddress = "10.78.0.1/24"
)

func (v OpenVPN) EffectivePort() int {
	if v.Port == 0 {
		return 1194
	}
	return v.Port
}

func (v OpenVPN) EffectiveProto() string {
	if v.Proto == "tcp" {
		return "tcp"
	}
	return "udp"
}

func (v *OpenVPN) User(id string) *OpenVPNUser {
	for i := range v.Users {
		if v.Users[i].ID == id {
			return &v.Users[i]
		}
	}
	return nil
}

func (v *OpenVPN) secrets() []*string {
	l := []*string{&v.CAKey, &v.Key, &v.TLSKey}
	for i := range v.Users {
		l = append(l, &v.Users[i].Key)
	}
	return l
}

// Locked reports whether a key could not be decrypted.
func (v OpenVPN) Locked() bool {
	return slices.ContainsFunc(v.secrets(), func(s *string) bool { return secret.Sealed(*s) })
}

func (v *OpenVPN) HideSecrets() {
	for _, s := range v.secrets() {
		*s = ""
	}
	for i := range v.Users {
		v.Users[i].Password, v.Users[i].PassHash = "", ""
	}
}

// KeepSecrets takes keys that HideSecrets removed from o.
func (v *OpenVPN) KeepSecrets(o *OpenVPN) {
	for i := range v.Users {
		u := &v.Users[i]
		if p := o.User(u.ID); p != nil && u.PassHash == "" {
			u.PassHash = p.PassHash
		}
		if !u.AskPassword {
			u.Password, u.PassHash = "", ""
		}
	}
	keep := func(s *string, old string) {
		if *s == "" {
			*s = old
		}
	}
	keep(&v.CAKey, o.CAKey)
	keep(&v.Key, o.Key)
	keep(&v.TLSKey, o.TLSKey)
	for i := range v.Users {
		if u := o.User(v.Users[i].ID); u != nil {
			keep(&v.Users[i].Key, u.Key)
		}
	}
}

// issue makes a key and a certificate, signed by the given authority, or by
// itself when there is none.
func issue(name string, use []x509.ExtKeyUsage, caCert, caKey string) (cert, key string, err error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return "", "", err
	}
	// From a day ago: the clock of a device may be behind.
	t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: name}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(10, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: use, BasicConstraintsValid: true}
	parent := t
	var signer crypto.Signer = k
	if caCert == "" {
		t.IsCA, t.KeyUsage = true, x509.KeyUsageCertSign|x509.KeyUsageCRLSign
	} else {
		c, _ := pem.Decode([]byte(caCert))
		p, _ := pem.Decode([]byte(caKey))
		if c == nil || p == nil {
			return "", "", fmt.Errorf("the certificate authority cannot be read")
		}
		if parent, err = x509.ParseCertificate(c.Bytes); err != nil {
			return "", "", err
		}
		if signer, err = parseSigner(p.Bytes); err != nil {
			return "", "", err
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, t, parent, &k.PublicKey, signer)
	if err != nil {
		return "", "", err
	}
	kb, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		return "", "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb})), nil
}

// parseSigner reads a private key in any of the usual forms.
func parseSigner(der []byte) (crypto.Signer, error) {
	if k, err := x509.ParseECPrivateKey(der); err == nil {
		return k, nil
	}
	if k, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(der)
	if s, ok := k.(crypto.Signer); err == nil && ok {
		return s, nil
	}
	return nil, fmt.Errorf("the key of the certificate authority cannot be read")
}

// tlsKey makes a key in OpenVPN's own format.
func tlsKey() string {
	b := make([]byte, 256)
	rand.Read(b)
	s := "-----BEGIN OpenVPN Static key V1-----\n"
	for i := 0; i < len(b); i += 16 {
		s += hex.EncodeToString(b[i:i+16]) + "\n"
	}
	return s + "-----END OpenVPN Static key V1-----\n"
}

// Complete makes missing certificates and hands out missing addresses. A VPN
// that is off and has nobody in it forgets everything: the way to start afresh.
func (v *OpenVPN) Complete() {
	if !v.Enabled && len(v.Users) == 0 {
		v.CA, v.CAKey, v.Cert, v.Key, v.TLSKey = "", "", "", "", ""
		return
	}
	if v.Address == "" {
		v.Address = openvpnAddress
	}
	// A key that cannot be decrypted is still there: nothing is replaced.
	if v.Locked() {
		return
	}
	var err error
	if v.CA == "" || v.CAKey == "" {
		if v.CA, v.CAKey, err = issue("AiSense VPN", nil, "", ""); err != nil {
			return
		}
		v.Cert, v.Key = "", ""
		for i := range v.Users {
			v.Users[i].Cert, v.Users[i].Key = "", ""
		}
	}
	if v.Cert == "" || v.Key == "" {
		v.Cert, v.Key, _ = issue("server", []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, v.CA, v.CAKey)
	}
	if v.TLSKey == "" {
		v.TLSKey = tlsKey()
	}
	pfx, perr := netip.ParsePrefix(v.Address)
	used := map[string]bool{}
	for i := range v.Users {
		u := &v.Users[i]
		if u.Cert == "" || u.Key == "" {
			u.Cert, u.Key, _ = issue(u.ID, []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, v.CA, v.CAKey)
		}
		if a, e := netip.ParseAddr(u.IP); perr == nil && e == nil && !pfx.Contains(a) {
			u.IP = ""
		}
		used[u.IP] = true
	}
	if perr != nil {
		return // Validate explains it
	}
	next := pfx.Masked().Addr()
	for i := range v.Users {
		if v.Users[i].IP != "" {
			continue
		}
		for next = next.Next(); usableIP(pfx, next) != nil || used[next.String()]; next = next.Next() {
			if !pfx.Contains(next) {
				return
			}
		}
		v.Users[i].IP = next.String()
	}
}

func (c *Config) validateOpenVPN() error {
	// Certificates and keys are written into the settings file of OpenVPN between
	// tags. One that closes its tag would go on as settings, run by root; an
	// imported file or a backup can carry such a thing.
	pems := []string{c.OpenVPN.CA, c.OpenVPN.CAKey, c.OpenVPN.Cert, c.OpenVPN.Key, c.OpenVPN.TLSKey}
	for _, u := range c.OpenVPN.Users {
		pems = append(pems, u.Cert, u.Key)
	}
	for _, x := range pems {
		if strings.Contains(x, "<") {
			return errors.New("OpenVPN: a certificate or key holds text that does not belong in one")
		}
	}
	v := c.OpenVPN
	if !v.Enabled && len(v.Users) == 0 {
		return nil
	}
	if !slices.Contains([]string{"", "udp", "tcp"}, v.Proto) || v.Port < 0 || v.Port > 65535 {
		return fmt.Errorf("OpenVPN: the protocol or the port is not usable")
	}
	if (v.Cipher != "" && !slices.Contains(OpenVPNCiphers, v.Cipher)) || (v.Digest != "" && !slices.Contains(OpenVPNDigests, v.Digest)) ||
		(v.TLSMin != "" && v.TLSMin != "1.2" && v.TLSMin != "1.3") || (v.Rekey != 0 && (v.Rekey < 300 || v.Rekey > 86400)) {
		return fmt.Errorf("OpenVPN: unknown encryption setting, or a key lifetime outside 300 to 86400 seconds")
	}
	if v.Host != "" && Domain(v.Host) == "" && !isIP(v.Host) {
		return fmt.Errorf("OpenVPN: %q is not a host name or an IP address", v.Host)
	}
	p, err := netip.ParsePrefix(v.Address)
	if err != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() || p.Bits() < 16 || p.Bits() > 29 || p.Addr() == p.Masked().Addr() || !p.Contains(p.Addr().Next()) {
		return fmt.Errorf("OpenVPN: enter a private address with its network, like %s", openvpnAddress)
	}
	for _, i := range c.Interfaces {
		if q, err := netip.ParsePrefix(i.Address); err == nil && q.Overlaps(p) {
			return fmt.Errorf("OpenVPN: the network %s is already used by %s", p.Masked(), i.Name)
		}
	}
	if q, err := netip.ParsePrefix(c.VPN.Address); err == nil && c.VPN.Enabled && q.Overlaps(p) {
		return fmt.Errorf("OpenVPN: the network %s is already used by %s", p.Masked(), "WireGuard")
	}
	if six, ok := v.Net6(); v.Address6 != "" && v.Address6 != VPNFromWAN {
		if !ok || !six.Addr().IsPrivate() || six.Bits() < 64 || six.Bits() > 112 || six.Addr() == six.Masked().Addr() {
			return fmt.Errorf("OpenVPN: enter a private IPv6 address with its network, like fd10:78::1/64")
		}
		if w, ok := c.VPN.Net6(); ok && c.VPN.Enabled && w.Overlaps(six) {
			return fmt.Errorf("OpenVPN: the network %s is already used by %s", six.Masked(), "WireGuard")
		}
		for _, i := range c.Interfaces {
			if q, err := netip.ParsePrefix(i.IPv6.Address); err == nil && i.IPv6.Mode == "static" && q.Overlaps(six) {
				return fmt.Errorf("OpenVPN: the network %s is already used by %s", six.Masked(), i.Name)
			}
		}
	}
	if v.Host6 != "" && Domain(v.Host6) == "" && !isIP(v.Host6) {
		return fmt.Errorf("OpenVPN: %q is not a host name or an IP address", v.Host6)
	}
	for _, u := range v.Users {
		if v.Enabled && !u.Disabled && u.AskPassword && u.PassHash == "" {
			return fmt.Errorf("OpenVPN of %s: enter a password of at least 10 characters", u.Name)
		}
		if !slices.Contains([]string{"", "ipv4", "ipv6", "ipv6only"}, u.Family) || (u.Via != "" && u.Via != "ipv6") {
			return fmt.Errorf("OpenVPN of %s: unknown choice of IPv4 or IPv6", u.Name)
		}
		if v.Enabled && !u.Disabled && (u.Family == "ipv6" || u.Family == "ipv6only") && v.Address6 == "" {
			return fmt.Errorf("OpenVPN of %s: IPv6 is not turned on for the VPN", u.Name)
		}
	}
	seen := map[string]bool{p.Addr().String(): true}
	ids := map[string]bool{}
	for _, u := range v.Users {
		if !reIfaceID.MatchString(u.ID) || u.ID == "server" || ids[u.ID] {
			return fmt.Errorf("OpenVPN: bad or repeated ID of a user")
		}
		ids[u.ID] = true
		// The name of the settings file of this user.
		if cn := u.CommonName(); len(cn) > 64 || cn == "server" || strings.HasPrefix(cn, ".") || strings.ContainsAny(cn, "/\\\r\n\x00") || seen["cn "+cn] {
			return fmt.Errorf("OpenVPN of %s: its certificate name cannot be used, or another user has it", u.Name)
		}
		seen["cn "+u.CommonName()] = true
		if strings.TrimSpace(u.Name) == "" || len(u.Name) > 64 || strings.ContainsAny(u.Name, "\r\n\"\\/") {
			return fmt.Errorf("OpenVPN: every user needs a name without quotes and slashes")
		}
		if u.Access != "home" && u.Access != "all" {
			return fmt.Errorf("OpenVPN of %s: choose what may be reached", u.Name)
		}
		a, err := netip.ParseAddr(u.IP)
		if err != nil || !p.Contains(a) || usableIP(p, a) != nil || seen[u.IP] {
			return fmt.Errorf("OpenVPN of %s: the address is not free in the VPN network", u.Name)
		}
		seen[u.IP] = true
	}
	return nil
}
