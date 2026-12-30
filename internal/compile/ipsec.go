package compile

import (
	"encoding/base64"
	"fmt"
	"net/netip"
	"strings"

	"aisense/internal/config"
)

// What Windows, iPhone, Mac and Android offer, without the weak ones.
const (
	mobileIKE = "aes256-sha256-modp2048,aes256gcm16-prfsha384-ecp384,aes128gcm16-prfsha256-ecp256,aes256-sha256-ecp256"
	mobileESP = "aes256-sha256,aes256-sha256-modp2048,aes256gcm16,aes128gcm16,aes256gcm16-ecp384,aes128gcm16-ecp256"
)

func seconds(n, def int) int {
	if n == 0 {
		return def
	}
	return n
}

func b64(s string) string { return "0s" + base64.StdEncoding.EncodeToString([]byte(s)) }

func localNets(c *config.Config, t config.IPsecTunnel, res Resolver) []string {
	if len(t.Local) > 0 {
		return t.Local
	}
	var l []string
	for _, n := range lanNets(c, res, false) {
		l = append(l, n.String())
	}
	return l
}

// sharedWAN is the address a pair holds on a WAN, the one in whose network
// peer is when there are several.
func sharedWAN(c *config.Config, peer string) (found netip.Addr) {
	to, _ := netip.ParseAddr(peer)
	for _, w := range c.WANs() {
		if a, ok := c.Shared(w.ID); ok && !w.Disabled && (!found.IsValid() || a.Masked().Contains(to)) {
			found = a.Addr()
		}
	}
	return found
}

// IPsecConf is strongSwan's swanctl settings, or "" when there is nothing to
// run.
func IPsecConf(c *config.Config, res Resolver) string {
	c = WithNet6(acting(c), res)
	v := c.IPsec
	if !v.Active() || v.Locked() {
		return ""
	}
	var conns, secrets, pools strings.Builder
	p := func(b *strings.Builder, format string, x ...any) { fmt.Fprintf(b, format+"\n", x...) }
	for _, t := range v.Tunnels {
		local := localNets(c, t, res)
		if t.Disabled || len(local) == 0 {
			continue
		}
		ike, esp := t.Proposals()
		peer, version := t.Peer, 2
		if peer == "" {
			peer = "%any"
		}
		if t.Version == "ikev1" {
			version = 1
		}
		p(&conns, "  t-%s {\n    version = %d\n    remote_addrs = %s\n    proposals = %s", t.ID, version, peer, ike)
		// A pair calls from the address both hold: the other side knows that
		// one, and it stays when the other machine takes over.
		if a := sharedWAN(c, t.Peer); t.Peer != "" && a.IsValid() {
			p(&conns, "    local_addrs = %s", a)
		}
		// Re-authentication as IKEv1 needs it, a new key otherwise.
		if version == 1 {
			p(&conns, "    reauth_time = %ds\n    rekey_time = 0s", seconds(t.Life1, 28800))
		} else {
			p(&conns, "    rekey_time = %ds", seconds(t.Life1, 28800))
		}
		// Both sides call: without replace every restart leaves one more.
		p(&conns, "    unique = replace\n    dpd_delay = 15s\n    keyingtries = 0\n    local {\n      auth = psk")
		if t.LocalID != "" {
			p(&conns, "      id = %s", t.LocalID)
		}
		// The key is looked up by who the other side is, so that is always said.
		remote := t.RemoteID
		if remote == "" {
			remote = t.Peer
		}
		p(&conns, "    }\n    remote {\n      auth = psk\n      id = %s", remote)
		p(&conns, "    }\n    children {")
		// IKEv1 carries one network per child, so every pair gets its own.
		pairs := [][2]string{{strings.Join(local, ","), strings.Join(t.Remote, ",")}}
		if version == 1 {
			pairs = nil
			for _, l := range local {
				for _, r := range t.Remote {
					pairs = append(pairs, [2]string{l, r})
				}
			}
		}
		for n, x := range pairs {
			p(&conns, "      net%d {\n        local_ts = %s\n        remote_ts = %s\n        esp_proposals = %s\n        rekey_time = %ds", n, x[0], x[1], esp, seconds(t.Life2, 3600))
			if t.Peer != "" {
				p(&conns, "        start_action = trap|start\n        dpd_action = restart")
			} else {
				p(&conns, "        dpd_action = clear")
			}
			p(&conns, "      }")
		}
		p(&conns, "    }\n  }")
		p(&secrets, "  ike-%s {", t.ID)
		p(&secrets, "    id-remote = %s", remote)
		if t.LocalID != "" {
			p(&secrets, "    id-local = %s", t.LocalID)
		}
		p(&secrets, "    secret = %s\n  }", b64(t.PSK))
	}
	if m := v.Mobile; m.Enabled && v.Cert != "" {
		six, has6 := m.Net6()
		ts, pool := "0.0.0.0/0", "mobile"
		if has6 {
			ts, pool = "0.0.0.0/0,::/0", "mobile,mobile6"
		}
		if m.Access != "all" {
			var l []string
			for _, n := range lanNets(c, res, false) {
				l = append(l, n.String())
			}
			if has6 {
				for _, n := range lanNets(c, res, true) {
					l = append(l, n.String())
				}
			}
			ts = strings.Join(l, ",")
		}
		ikes, esps := mobileIKE, mobileESP
		if m.Enc != "" || m.Hash != "" || m.DH != "" { // only what was chosen
			x := config.IPsecTunnel{Enc: m.Enc, Hash: m.Hash, DH: m.DH}
			var with string
			ikes, with = x.Proposals()
			x.PFS = "off"
			_, without := x.Proposals()
			esps = without + "," + with // the first key is made without a new exchange
		}
		p(&conns, "  mobile {\n    version = 2\n    proposals = %s\n    send_cert = always\n    pools = %s\n    dpd_delay = 30s\n    fragmentation = yes\n    unique = replace", ikes, pool)
		p(&conns, "    local {\n      auth = pubkey\n      certs = aisense.pem\n      id = %s\n    }\n    remote {\n      auth = eap-mschapv2\n      eap_id = %%any\n    }", m.Host)
		p(&conns, "    children {\n      net {\n        local_ts = %s\n        esp_proposals = %s\n        dpd_action = clear\n      }\n    }\n  }", ts, esps)
		p(&pools, "  mobile {\n    addrs = %s", m.Network)
		for _, i := range c.Interfaces { // this firewall answers names
			if pf, err := netip.ParsePrefix(i.Address); err == nil && i.Type == "lan" && !i.Disabled {
				p(&pools, "    dns = %s", pf.Addr())
				break
			}
		}
		p(&pools, "  }")
		if has6 {
			// strongSwan hands out from a part of a network this large.
			p(&pools, "  mobile6 {\n    addrs = %s\n  }", netip.PrefixFrom(six.Masked().Addr(), 112))
		}
		for _, u := range m.Users {
			if !u.Disabled {
				p(&secrets, "  eap-%s {\n    id = %s\n    secret = %s\n  }", u.ID, u.Name, b64(u.Password))
			}
		}
	}
	if conns.Len() == 0 {
		return ""
	}
	out := "# Generated by AiSense. Do not edit: changes are overwritten.\nconnections {\n" + conns.String() + "}\nsecrets {\n" + secrets.String() + "}\n"
	if pools.Len() > 0 {
		out += "pools {\n" + pools.String() + "}\n"
	}
	return out
}

// ipsecPairs are the networks of the two sides of everything in use.
func (g *gen) ipsecPairs(f func(local, remote string, admin bool)) {
	for _, t := range g.c.IPsec.Tunnels {
		if !t.Disabled {
			if l := localNets(g.c, t, g.res); len(l) > 0 {
				f(strings.Join(l, ", "), strings.Join(t.Remote, ", "), t.Admin)
			}
		}
	}
}

// ipsecInput lets the other side set up its tunnel, and use DNS through it. It
// comes before the blocking of private sources: what arrives through a tunnel
// shows up on WAN with the address it has at home.
func (g *gen) ipsecInput() {
	v := g.c.IPsec
	if !v.Active() {
		return
	}
	w := g.wans()
	if w == "" {
		return
	}
	g.p("\t\tiifname { %s } udp dport { 500, 4500 } counter accept comment \"ipsec\"", w)
	g.p("\t\tiifname { %s } meta l4proto esp accept comment \"ipsec\"", w)
	through := func(src string, admin bool) {
		g.p("\t\tmeta ipsec exists ip saddr { %s } icmp type echo-request accept", src)
		g.p("\t\tmeta ipsec exists ip saddr { %s } meta l4proto { tcp, udp } th dport 53 accept", src)
		if admin {
			g.p("\t\tmeta ipsec exists ip saddr { %s } tcp dport %s counter accept", src, adminPorts(g.c))
		}
	}
	g.ipsecPairs(func(_, remote string, admin bool) { through(remote, admin) })
	if v.Mobile.Enabled {
		through(v.Mobile.Network, false)
		if six, ok := v.Mobile.Net6(); ok {
			g.p("\t\tmeta ipsec exists ip6 saddr %s icmpv6 type echo-request accept", six.Masked())
			g.p("\t\tmeta ipsec exists ip6 saddr %s meta l4proto { tcp, udp } th dport 53 accept", six.Masked())
		}
	}
}

// ipsecForward lets the two sides of a tunnel reach each other, and never lets
// what belongs in a tunnel leave without it.
func (g *gen) ipsecForward() {
	v := g.c.IPsec
	g.ipsecPairs(func(local, remote string, _ bool) {
		g.p("\t\tmeta ipsec exists ip saddr { %s } ip daddr { %s } counter accept comment \"ipsec\"", remote, local)
		g.p("\t\trt ipsec missing ip saddr { %s } ip daddr { %s } counter drop comment \"ipsec down\"", local, remote)
		g.p("\t\trt ipsec exists ip saddr { %s } ip daddr { %s } counter accept comment \"ipsec\"", local, remote)
	})
	if m := v.Mobile; m.Enabled {
		var lans []string
		for _, i := range g.c.Interfaces {
			if i.Type == "lan" && !i.Disabled {
				lans = append(lans, fmt.Sprintf("%q", i.L3()))
			}
		}
		to := strings.Join(lans, ", ")
		if m.Access == "all" && g.wans() != "" {
			to = strings.TrimPrefix(to+", "+g.wans(), ", ")
		}
		if to != "" {
			g.p("\t\tmeta ipsec exists ip saddr %s oifname { %s } counter accept comment \"ipsec mobile\"", m.Network, to)
			if six, ok := m.Net6(); ok {
				g.p("\t\tmeta ipsec exists ip6 saddr %s oifname { %s } counter accept comment \"ipsec mobile\"", six.Masked(), to)
			}
		}
	}
}

// ipsecNAT keeps addresses as they are between the two sides of a tunnel.
func (g *gen) ipsecNAT() {
	g.ipsecPairs(func(local, remote string, _ bool) {
		g.p("\t\tip saddr { %s } ip daddr { %s } accept comment \"ipsec\"", local, remote)
	})
}
