package pfsense

// The VPNs both have: IPsec, OpenVPN and WireGuard. The keys and certificates
// come along, so that the other sides and the devices connect as before.

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/config"
)

// vpnDevice reports whether a device of pfSense is the end of a VPN. An
// interface assigned to it is no interface here.
func vpnDevice(dev string) bool {
	for _, p := range []string{"ovpns", "ovpnc", "tun_wg", "ipsec", "enc0"} {
		if strings.HasPrefix(dev, p) {
			return true
		}
	}
	return false
}

// passAny reports whether pfSense lets those of a VPN go anywhere.
func (im *importer) passAny(tabs ...string) bool {
	return slices.ContainsFunc(im.f.root.all("filter/rule"), func(r *node) bool {
		return r.get("type") == "pass" && !r.has("disabled") && slices.Contains(tabs, r.get("interface")) && r.one("destination").has("any")
	})
}

// tabsOf are the rule tabs of the interfaces on a device.
func (im *importer) tabsOf(dev string, tabs ...string) []string {
	for _, n := range im.f.interfaces() {
		if n.get("if") == dev {
			tabs = append(tabs, n.XMLName.Local)
		}
	}
	return tabs
}

var dhGroups = map[string]string{"2": "modp1024", "5": "modp1536", "14": "modp2048", "15": "modp3072", "16": "modp4096", "19": "ecp256", "20": "ecp384", "21": "ecp521", "31": "curve25519"}

// algorithm is the cipher of pfSense as AiSense names it, "" when it has none.
func algorithm(name, bits string) string {
	switch {
	case strings.HasSuffix(name, "gcm"):
		name += "16"
	case name == "aes":
		if bits == "" || bits == "auto" {
			bits = "256"
		}
		name += bits
	}
	if slices.Contains(config.IPsecEnc, name) {
		return name
	}
	return ""
}

// phase1Crypto takes the first proposal AiSense has too.
func phase1Crypto(p *node) (enc, hash, dh string, ok bool) {
	items := p.all("encryption/item")
	if len(items) == 0 {
		items = []*node{p} // older versions keep one proposal in the entry itself
	}
	for _, x := range items {
		a := x.one("encryption-algorithm")
		enc, hash, dh = algorithm(a.get("name"), a.get("keylen")), x.get("hash-algorithm"), dhGroups[x.get("dhgroup")]
		if enc != "" && dh != "" && slices.Contains(config.IPsecHash, hash) {
			return enc, hash, dh, true
		}
	}
	return "", "", "", false
}

// network is one side of a phase 2: a network, an address or that of an
// interface.
func (im *importer) network(n *node) string {
	switch kind := n.get("type"); kind {
	case "network", "address", "":
		a := n.get("address")
		if a == "" {
			return ""
		}
		if bits := n.get("netbits"); bits != "" && kind == "network" {
			a += "/" + bits
		} else {
			a += "/32"
		}
		if p, err := netip.ParsePrefix(a); err == nil {
			return p.Masked().String()
		}
	default:
		if i := im.c.Iface(im.at[kind]); i != nil {
			if p, err := netip.ParsePrefix(i.Address); err == nil {
				return p.Masked().String()
			}
		}
	}
	return ""
}

func (im *importer) ipsec() {
	all := im.f.root.all("ipsec/phase1")
	done, mine := 0, map[string]bool{} // mine: brought in by this file, never replaced by it
	for k, p1 := range all {
		name := p1.get("descr")
		if name == "" {
			name = p1.get("remote-gateway")
		}
		var phase2 []*node
		for _, p2 := range im.f.root.all("ipsec/phase2") {
			if p2.get("ikeid") == p1.get("ikeid") && !p2.has("disabled") {
				phase2 = append(phase2, p2)
			}
		}
		if p1.has("mobile") {
			if im.ipsecMobile(p1, phase2, name) {
				done++
			}
			continue
		}
		if p1.get("authentication_method") != "pre_shared_key" {
			im.skip("IPsec", name, errors.New("it signs in with certificates; AiSense uses a pre-shared key between sites"))
			continue
		}
		enc, hash, dh, ok := phase1Crypto(p1)
		if !ok {
			im.skip("IPsec", name, errors.New("AiSense has none of its encryption settings"))
			continue
		}
		// One of the same name from an earlier import is replaced and keeps its ID.
		at := slices.IndexFunc(im.c.IPsec.Tunnels, func(x config.IPsecTunnel) bool { return x.Name == name && !mine[x.ID] })
		id := ""
		if at >= 0 {
			id = im.c.IPsec.Tunnels[at].ID
		} else {
			id = nextID("ipsec", k+1, func(s string) bool {
				return slices.ContainsFunc(im.c.IPsec.Tunnels, func(t config.IPsecTunnel) bool { return t.ID == s })
			})
		}
		t := config.IPsecTunnel{ID: id, Name: name, Disabled: p1.has("disabled"), Peer: p1.get("remote-gateway"), PSK: p1.get("pre-shared-key"), Enc: enc, Hash: hash, DH: dh}
		if t.Peer == "0.0.0.0" {
			t.Peer = ""
		}
		if p1.get("iketype") == "ikev1" {
			t.Version = "ikev1"
		}
		if v := p1.get("myid_type"); v != "myaddress" && v != "" {
			t.LocalID = p1.get("myid_data")
		}
		if v := p1.get("peerid_type"); v != "peeraddress" && v != "any" && v != "" {
			t.RemoteID = p1.get("peerid_data")
		}
		t.Life1, _ = strconv.Atoi(p1.get("lifetime"))
		var why error
		for _, p2 := range phase2 {
			local, remote := im.network(p2.one("localid")), im.network(p2.one("remoteid"))
			if !strings.HasPrefix(p2.get("mode"), "tunnel") || local == "" || remote == "" {
				why = errors.New("only tunnels between IPv4 networks can be imported")
				continue
			}
			if !slices.Contains(t.Local, local) {
				t.Local = append(t.Local, local)
			}
			if !slices.Contains(t.Remote, remote) {
				t.Remote = append(t.Remote, remote)
			}
			if t.PFS == "" {
				if g := p2.get("pfsgroup"); g == "0" || g == "" {
					t.PFS = "off"
				} else {
					t.PFS = dhGroups[g]
				}
				t.Life2, _ = strconv.Atoi(p2.get("lifetime"))
			}
		}
		if len(t.Remote) == 0 {
			if why == nil {
				why = errors.New("it has no phase 2 that is switched on")
			}
			im.skip("IPsec", name, why)
			continue
		}
		if im.add("IPsec", name, func(c *config.Config) {
			if at >= 0 {
				c.IPsec.Tunnels[at] = t
			} else {
				c.IPsec.Tunnels = append(c.IPsec.Tunnels, t)
			}
		}) {
			mine[t.ID] = true
			done++
		}
	}
	if len(all) > 0 {
		im.count("IPsec", done, len(all))
	}
}

func (im *importer) ipsecMobile(p1 *node, phase2 []*node, name string) bool {
	if !strings.HasPrefix(p1.get("authentication_method"), "eap-mschapv2") {
		im.skip("IPsec", name, errors.New("phones and computers sign in to AiSense with a user name and password (EAP-MSCHAPv2) only"))
		return false
	}
	m := config.IPsecMobile{Enabled: !p1.has("disabled"), Access: "home", Host: p1.get("myid_data")}
	if p1.get("myid_type") == "myaddress" || m.Host == "" {
		m.Host = ""
		for _, i := range im.c.Interfaces {
			if p, err := netip.ParsePrefix(i.Address); err == nil && i.Type == "wan" && m.Host == "" {
				m.Host = p.Addr().String()
			}
		}
	}
	client := im.f.root.one("ipsec/client")
	if a, bits := client.get("pool_address"), client.get("pool_netbits"); a != "" {
		if p, err := netip.ParsePrefix(a + "/" + bits); err == nil {
			m.Network = p.Masked().String()
		}
	}
	for _, p2 := range phase2 {
		if l := p2.one("localid"); l.get("type") == "network" && l.get("netbits") == "0" {
			m.Access = "all"
		}
	}
	for _, k := range im.f.root.all("ipsec/mobilekey") {
		if k.get("type") != "EAP" {
			continue
		}
		u := config.IPsecUser{ID: fmt.Sprintf("ipu%d", len(m.Users)+1), Name: k.get("ident"), Password: k.get("pre-shared-key")}
		if len(u.Password) < 8 {
			im.skip("IPsec user", u.Name, errors.New("its password is shorter than 8 characters"))
			continue
		}
		m.Users = append(m.Users, u)
	}
	if !im.add("IPsec", name, func(c *config.Config) {
		c.IPsec.Mobile = m
		c.IPsec.Complete()
	}) {
		return false
	}
	im.note(true, "Phones and computers on IPsec need the certificate of AiSense: install it on each of them from the IPsec page.")
	return true
}

// decoded is a certificate or key as pfSense keeps it.
func decoded(n *node, path string) string { return strings.TrimSpace(text64(n.get(path))) }

func (im *importer) byRef(kind, ref string) *node {
	for _, n := range im.f.root.all(kind) {
		if n.get("refid") == ref {
			return n
		}
	}
	return nil
}

func commonName(cert string) string {
	b, _ := pem.Decode([]byte(cert))
	if b == nil {
		return ""
	}
	c, err := x509.ParseCertificate(b.Bytes)
	if err != nil {
		return ""
	}
	return c.Subject.CommonName
}

// cipher is the one cipher of the data, "" when several are allowed: both
// sides then agree on one.
func cipher(n *node) string {
	l := list(n.get("data_ciphers"))
	if len(l) == 1 && slices.Contains(config.OpenVPNCiphers, l[0]) {
		return l[0]
	}
	return ""
}

func digest(n *node) string {
	if d := strings.ToUpper(n.get("digest")); slices.Contains(config.OpenVPNDigests, d) && d != "SHA256" {
		return d
	}
	return ""
}

func (im *importer) openvpnServers() {
	all := im.f.root.all("openvpn/openvpn-server")
	done, taken := 0, false
	for _, s := range all {
		name := s.get("description")
		if name == "" {
			name = "ovpns" + s.get("vpnid")
		}
		mode := s.get("mode")
		if mode != "server_tls" && mode != "server_tls_user" {
			im.skip("OpenVPN", name, errors.New("AiSense lets each device in with its own certificate; this server does not work that way"))
			continue
		}
		if taken {
			im.skip("OpenVPN", name, errors.New("AiSense has one OpenVPN server"))
			continue
		}
		ca, own := im.byRef("ca", s.get("caref")), im.byRef("cert", s.get("certref"))
		tunnel, err := netip.ParsePrefix(s.get("tunnel_network"))
		if ca == nil || own == nil || decoded(ca, "prv") == "" || err != nil {
			im.skip("OpenVPN", name, errors.New("its certificate authority (with key), certificate or tunnel network is missing"))
			continue
		}
		v := config.OpenVPN{Enabled: !s.has("disable"), Port: 0, Address: netip.PrefixFrom(tunnel.Masked().Addr().Next(), tunnel.Bits()).String(),
			CA: decoded(ca, "crt"), CAKey: decoded(ca, "prv"), Cert: decoded(own, "crt"), Key: decoded(own, "prv"), Cipher: cipher(s), Digest: digest(s),
			TLSKey: decoded(s, "tls")}
		if p, err := strconv.Atoi(s.get("local_port")); err == nil && p != 1194 {
			v.Port = p
		}
		if strings.HasPrefix(strings.ToLower(s.get("protocol")), "tcp") {
			v.Proto = "tcp"
		}
		revoked := map[string]bool{}
		for _, crl := range im.f.root.all("crl") {
			for _, c := range crl.all("cert") {
				revoked[c.get("refid")] = true
			}
		}
		access := "home"
		if s.get("gwredir") != "" || im.passAny(im.tabsOf("ovpns"+s.get("vpnid"), "openvpn")...) {
			access = "all"
		}
		for _, x := range im.f.root.all("cert") {
			if x.get("caref") != s.get("caref") || x.get("refid") == s.get("certref") || x.get("type") == "server" || revoked[x.get("refid")] {
				continue
			}
			crt, key := decoded(x, "crt"), decoded(x, "prv")
			cn := commonName(crt)
			if cn == "" || key == "" {
				im.skip("OpenVPN user", x.get("descr"), errors.New("its certificate or key is not in the file"))
				continue
			}
			label := x.get("descr")
			if label == "" {
				label = cn
			}
			v.Users = append(v.Users, config.OpenVPNUser{ID: fmt.Sprintf("ovpn%d", len(v.Users)+1), Name: label, CN: cn, Access: access, Cert: crt, Key: key})
		}
		tls := s.get("tls_type")
		if !im.add("OpenVPN", name, func(c *config.Config) {
			c.OpenVPN = v
			c.OpenVPN.Complete()
		}) {
			continue
		}
		taken = true
		done++
		im.count("OpenVPN users", len(v.Users), len(v.Users))
		switch {
		case v.TLSKey == "":
			im.note(true, "The OpenVPN server of pfSense had no TLS key; AiSense always has one, so give every device its file again.")
		case tls != "crypt":
			im.note(true, "pfSense only signed with the TLS key, AiSense also encrypts with it: give every device its file again.")
		}
		if mode == "server_tls_user" {
			im.note(true, "pfSense also asked for a password; AiSense lets a device in with its certificate alone.")
		}
	}
	if len(all) > 0 {
		im.count("OpenVPN", done, len(all))
	}
}

func (im *importer) openvpnClients() {
	all := im.f.root.all("openvpn/openvpn-client")
	done, mine := 0, map[string]bool{}
	for k, s := range all {
		name := s.get("description")
		if name == "" {
			name = s.get("server_addr")
		}
		ca := im.byRef("ca", s.get("caref"))
		if ca == nil || !strings.HasSuffix(s.get("mode"), "tls") {
			im.skip("OpenVPN", name, errors.New("only connections with certificates can be imported"))
			continue
		}
		proto := "udp"
		if strings.HasPrefix(strings.ToLower(s.get("protocol")), "tcp") {
			proto = "tcp"
		}
		var b strings.Builder
		fmt.Fprintf(&b, "proto %s\nremote %s %s\nremote-cert-tls server\n", proto, s.get("server_addr"), s.get("server_port"))
		if l := list(s.get("data_ciphers")); len(l) > 0 {
			fmt.Fprintf(&b, "data-ciphers %s\n", strings.Join(l, ":"))
		}
		d := s.get("digest")
		if d == "" {
			d = "SHA256" // what pfSense uses; OpenVPN by itself would use SHA1
		}
		fmt.Fprintf(&b, "auth %s\n", d)
		inline := func(tag, body string) {
			if body != "" {
				fmt.Fprintf(&b, "<%s>\n%s\n</%s>\n", tag, body, tag)
			}
		}
		inline("ca", decoded(ca, "crt"))
		if own := im.byRef("cert", s.get("certref")); own != nil {
			inline("cert", decoded(own, "crt"))
			inline("key", decoded(own, "prv"))
		}
		if s.get("tls_type") == "crypt" {
			inline("tls-crypt", decoded(s, "tls"))
		} else if decoded(s, "tls") != "" {
			if d := s.get("keydir"); d == "0" || d == "1" {
				fmt.Fprintf(&b, "key-direction %s\n", d)
			} else {
				b.WriteString("key-direction 1\n")
			}
			inline("tls-auth", decoded(s, "tls"))
		}
		at := slices.IndexFunc(im.c.OpenVPNClients, func(o config.OpenVPNClient) bool { return o.Name == name && !mine[o.ID] })
		id := ""
		if at >= 0 {
			id = im.c.OpenVPNClients[at].ID // the same connection keeps its device
		} else {
			id = nextID("ovc", k+1, func(id string) bool {
				return slices.ContainsFunc(im.c.OpenVPNClients, func(c config.OpenVPNClient) bool { return c.ID == id })
			})
		}
		x := config.OpenVPNClient{ID: id, Name: name, Disabled: s.has("disable"), Profile: b.String(), User: s.get("auth_user"), Password: s.get("auth_pass")}
		if im.add("OpenVPN", name, func(c *config.Config) {
			if at >= 0 {
				c.OpenVPNClients[at] = x
			} else {
				c.OpenVPNClients = append(c.OpenVPNClients, x)
			}
		}) {
			mine[x.ID] = true
			done++
		}
	}
	if len(all) > 0 {
		im.count("OpenVPN connections", done, len(all))
	}
}

// entries of a package list, however this version of it names them.
func entries(n *node, path string) []*node {
	return append(n.all(path+"/item"), n.all(path+"/config")...)
}

func (im *importer) wireguard() {
	pkg := im.f.root.one("installedpackages/wireguard")
	tunnels, peers := entries(pkg, "tunnels"), entries(pkg, "peers")
	if len(tunnels) == 0 {
		return
	}
	of := func(t *node) (out []*node) {
		for _, p := range peers {
			if p.get("tun") == t.get("name") {
				out = append(out, p)
			}
		}
		return out
	}
	// The one most hang on is the one kept: there is one WireGuard here.
	main := tunnels[0]
	for _, t := range tunnels[1:] {
		if len(of(t)) > len(of(main)) {
			main = t
		}
	}
	name := main.get("name")
	for _, t := range tunnels {
		if t != main {
			im.skip("WireGuard", t.get("name"), errors.New("AiSense has one WireGuard interface; add its peers to the other one"))
		}
	}
	address, address6 := "", ""
	take := func(ip, mask string) {
		switch x, err := netip.ParsePrefix(ip + "/" + mask); {
		case err != nil:
		case x.Addr().Is4() && address == "":
			address = x.String()
		case x.Addr().Is6() && !x.Addr().IsLinkLocalUnicast() && address6 == "":
			address6 = x.String()
		}
	}
	for _, a := range main.all("addresses/row") {
		take(a.get("address"), a.get("mask"))
	}
	for _, n := range im.f.interfaces() {
		if n.get("if") == name {
			take(n.get("ipaddr"), n.get("subnet"))
			take(n.get("ipaddrv6"), n.get("subnetv6"))
		}
	}
	own, err := netip.ParsePrefix(address)
	if err != nil {
		im.skip("WireGuard", name, errors.New("the tunnel has no IPv4 address"))
		return
	}
	v := config.VPN{Enabled: main.get("enabled") != "no", Address: address, Address6: address6, PrivateKey: main.get("privatekey")}
	if p, err := strconv.Atoi(main.get("listenport")); err == nil && p != 51820 {
		v.Port = p
	}
	access := "home"
	if im.passAny(im.tabsOf(name, "WireGuard")...) {
		access = "all"
	}
	done, all := 0, of(main)
	if !im.add("WireGuard", name, func(c *config.Config) {
		c.VPN = v
		c.VPN.Complete()
	}) {
		return
	}
	for k, p := range all {
		label := p.get("descr")
		if label == "" {
			label = fmt.Sprintf("peer %d", k+1)
		}
		var nets []string
		var device, device6 netip.Addr
		for _, r := range p.all("allowedips/row") {
			x, err := netip.ParsePrefix(r.get("address") + "/" + r.get("mask"))
			switch {
			case err != nil:
			case !x.Addr().Is4():
				if six, ok := v.Net6(); ok && x.Bits() == 128 && six.Masked().Contains(x.Addr()) {
					device6 = x.Addr()
				}
			case own.Masked().Contains(x.Addr()) && x.Bits() >= own.Bits():
				if x.Bits() == 32 {
					device = x.Addr()
				}
			default:
				nets = append(nets, x.Masked().String())
			}
		}
		disabled, key, shared := p.get("enabled") == "no", p.get("publickey"), p.get("presharedkey")
		var change func(c *config.Config)
		switch {
		case len(nets) > 0:
			port, _ := strconv.Atoi(p.get("port"))
			s := config.Site{ID: fmt.Sprintf("site%d", k+1), Name: label, Disabled: disabled, PublicKey: key, Shared: shared != "", SharedKey: shared, Host: p.get("endpoint"), Port: port, Networks: nets}
			change = func(c *config.Config) { c.VPN.Sites = append(c.VPN.Sites, s) }
		case device.IsValid():
			d := config.Peer{ID: fmt.Sprintf("wg%d", k+1), Name: label, Disabled: disabled, IP: device.String(), Access: access, PublicKey: key, SharedKey: shared}
			if device6.IsValid() {
				d.IP6 = device6.String()
			}
			change = func(c *config.Config) { c.VPN.Peers = append(c.VPN.Peers, d) }
		default:
			im.skip("WireGuard", label, errors.New("it has no address in the tunnel and no networks behind it"))
			continue
		}
		if im.add("WireGuard", label, change) {
			done++
		}
	}
	im.count("WireGuard peers", done, len(all))
	if len(im.c.VPN.Sites) > 0 {
		im.note(true, "The other sites may not open connections into your networks yet: choose what they may reach under WireGuard.")
	}
}
