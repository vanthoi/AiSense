package sysinfo

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/pppoe"
	"aisense/internal/trace"
)

// Detail is everything known about one interface, for the status page.
type Detail struct {
	Port      *[2]uint64 `json:"port,omitempty"` // bytes in and out of a port with VLANs, all of it
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Device    string     `json:"device"`
	Mode      string     `json:"mode"`
	Up        bool       `json:"up"` // has a cable and an address
	Link      bool       `json:"link"`
	Problem   string     `json:"problem"`
	MAC       string     `json:"mac"`
	MTU       int        `json:"mtu"`
	Speed     int        `json:"speed"` // Mbit/s, 0 when unknown
	Duplex    string     `json:"duplex"`
	Addresses []string   `json:"addresses"`
	Gateway   string     `json:"gateway"`
	Gateway6  string     `json:"gateway6"`
	Mode6     string     `json:"mode6"`
	Lease     int64      `json:"lease"` // seconds left of a DHCP address, 0 when it does not expire
	Since     time.Time  `json:"since"` // start of the PPPoE connection
	In        Counters   `json:"in"`
	Out       Counters   `json:"out"`
	LinkLost  int        `json:"link_changes"` // cable state changes since boot
}

type Counters struct {
	Bytes   uint64 `json:"bytes"`
	Packets uint64 `json:"packets"`
	Errors  uint64 `json:"errors"`
	Dropped uint64 `json:"dropped"`
}

type addrJSON struct {
	Ifname   string `json:"ifname"`
	MTU      int    `json:"mtu"`
	AddrInfo []struct {
		Local   string `json:"local"`
		Peer    string `json:"address"`
		Bits    int    `json:"prefixlen"`
		Dynamic bool   `json:"dynamic"`
		Valid   int64  `json:"valid_life_time"`
	} `json:"addr_info"`
}

type routeJSON struct {
	Gateway string `json:"gateway"`
	Dev     string `json:"dev"`
}

func ipJSON(v any, args ...string) {
	b, err := exec.Command("ip", append([]string{"-j"}, args...)...).Output()
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		trace.Detail("ip %s: %v", strings.Join(args, " "), err)
	}
}

// Details reads the state of every interface in c.
func Details(c *config.Config) []Detail {
	var addrs []addrJSON
	var routes, routes6 []routeJSON
	ipJSON(&addrs, "addr", "show")
	ipJSON(&routes, "-4", "route", "show", "default")
	ipJSON(&routes6, "-6", "route", "show", "default")
	since := map[string]time.Time{}
	for _, w := range c.WANs() {
		if w.Mode == "pppoe" && !w.Disabled {
			since[w.ID] = connectedSince(w.L3())
		}
	}
	return details(c, "/sys/class/net", addrs, append(routes, routes6...), since)
}

func details(c *config.Config, sys string, addrs []addrJSON, routes []routeJSON, since map[string]time.Time) []Detail {
	out, own := []Detail{}, OwnTraffic()
	for _, i := range c.Interfaces {
		dir := sys + "/" + i.Device + "/"
		text := func(f string) string { b, _ := os.ReadFile(dir + f); return strings.TrimSpace(string(b)) }
		num := func(f string) uint64 { n, _ := strconv.ParseUint(text(f), 10, 64); return n }
		d := Detail{ID: i.ID, Name: i.Name, Device: i.Device, Mode: i.Mode, Mode6: i.IPv6.Mode, Addresses: []string{}}
		if _, err := os.Stat(dir); err != nil {
			d.Problem = "network card not found"
			out = append(out, d)
			continue
		}
		d.Link, d.MAC, d.Duplex = text("carrier") == "1", text("address"), text("duplex")
		d.Speed, _ = strconv.Atoi(text("speed"))
		d.Speed = max(d.Speed, 0)
		if d.Duplex == "unknown" {
			d.Duplex = ""
		}
		d.LinkLost = int(num("carrier_changes"))
		d.In = Counters{num("statistics/rx_bytes"), num("statistics/rx_packets"), num("statistics/rx_errors"), num("statistics/rx_dropped")}
		d.Out = Counters{num("statistics/tx_bytes"), num("statistics/tx_packets"), num("statistics/tx_errors"), num("statistics/tx_dropped")}
		if o, ok := own[i.Device]; ok {
			d.Port = &[2]uint64{d.In.Bytes, d.Out.Bytes}
			d.In.Bytes, d.In.Packets, d.Out.Bytes, d.Out.Packets = o.RxBytes, o.RxPackets, o.TxBytes, o.TxPackets
		}
		usable := false
		for _, a := range addrs {
			if a.Ifname == i.Device && d.MTU == 0 || a.Ifname == i.L3() {
				d.MTU = a.MTU
			}
			if a.Ifname != i.L3() {
				continue
			}
			for _, x := range a.AddrInfo {
				if x.Local == pppoe.WaitAddr.String() {
					continue
				}
				d.Addresses = append(d.Addresses, x.Local+"/"+strconv.Itoa(x.Bits))
				if ip, err := netip.ParseAddr(x.Local); err == nil && !ip.IsLinkLocalUnicast() {
					usable = true
				}
				if x.Dynamic && x.Valid < 1<<32-1 && d.Lease == 0 {
					d.Lease = x.Valid
				}
				if i.Mode == "pppoe" && x.Peer != "" {
					d.Gateway = x.Peer
				}
			}
		}
		for _, r := range routes {
			if r.Dev == i.L3() && strings.Contains(r.Gateway, ":") {
				d.Gateway6 = r.Gateway
			} else if r.Dev == i.L3() && r.Gateway != "" {
				d.Gateway = r.Gateway
			}
		}
		d.Up = d.Link && usable
		switch {
		case i.Disabled:
			d.Up, d.Problem = false, "Turned off"
		case !d.Link:
			d.Problem = "No cable"
		case !usable && i.Mode == "pppoe":
			d.Problem = "PPPoE is not connected"
			if i.PPPoE.OnDemand {
				d.Problem = waiting
			}
		case !usable:
			d.Problem = "No address yet"
		case i.Mode == "pppoe":
			d.Since = since[i.ID]
		}
		out = append(out, d)
	}
	return out
}

func connectedSince(dev string) time.Time {
	ctx, end := context.WithTimeout(context.Background(), 5*time.Second)
	defer end()
	b, _ := exec.CommandContext(ctx, "journalctl", "-u", "aisense-pppoe", "-b", "-o", "json", "-n", "1", "-g", `^(\[`+dev+`\] )?PPPoE connected`, "--no-pager", "--output-fields=MESSAGE").Output()
	var e struct {
		Time string `json:"__REALTIME_TIMESTAMP"`
	}
	if json.Unmarshal(b, &e) != nil {
		return time.Time{}
	}
	us, err := strconv.ParseInt(e.Time, 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.UnixMicro(us)
}

// Probe is the result of one connection test.
type Probe struct {
	Kind   string  `json:"kind"` // gateway | dns | ipv6
	Target string  `json:"target"`
	OK     bool    `json:"ok"`
	Millis float64 `json:"ms"`
	TLS    bool    `json:"tls,omitempty"` // asked over an encrypted connection

	name string
}

// Internet tests the way out step by step: the provider's gateway, then a name
// lookup at each configured DNS server.
func Internet(ctx context.Context, c *config.Config) []Probe {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	list := []Probe{}
	for _, d := range Details(c) {
		if c.Iface(d.ID).Type == "wan" && d.Up && d.Gateway != "" {
			list = append(list, Probe{Kind: "gateway", Target: d.Gateway})
		}
	}
	if slices.ContainsFunc(c.WANs(), func(w config.Interface) bool { return w.IPv6.Mode != "" && !w.Disabled }) {
		list = append(list, Probe{Kind: "ipv6", Target: "2606:4700:4700::1111"})
	}
	for _, s := range c.DNS.Servers() {
		list = append(list, Probe{Kind: "dns", Target: s.IP, TLS: c.DNS.Encrypt, name: s.Name})
	}
	var wg sync.WaitGroup
	for i := range list {
		wg.Go(func() {
			p, start := &list[i], time.Now()
			var err error
			if p.Kind == "gateway" {
				err = ping(ctx, p.Target)
			} else if p.Kind == "ipv6" {
				var n net.Conn
				if n, err = (&net.Dialer{}).DialContext(ctx, "tcp6", net.JoinHostPort(p.Target, "443")); err == nil {
					n.Close()
				}
			} else {
				err = lookup(ctx, p)
			}
			p.OK, p.Millis = err == nil, float64(time.Since(start).Microseconds())/1000
		})
	}
	wg.Wait()
	return list
}

// DNSProbes asks every DNS server that is set, encrypted or in the clear.
func DNSProbes(ctx context.Context, c *config.Config, encrypted bool) []Probe {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var list []Probe
	for _, s := range c.DNS.Servers() {
		list = append(list, Probe{Kind: "dns", Target: s.IP, TLS: encrypted, name: s.Name})
	}
	var wg sync.WaitGroup
	for i := range list {
		wg.Go(func() { list[i].OK = lookup(ctx, &list[i]) == nil })
	}
	wg.Wait()
	return list
}

// Encryptable says whether DNS, asked in the clear now, would be answered over
// an encrypted connection by every server that is set. Only then does the web
// page suggest turning encryption on: with it on there is no way back to plain.
func Encryptable(ctx context.Context, c *config.Config) bool {
	l := c.DNS.Servers()
	if c.DNS.Encrypt || c.DNS.Recursive || len(l) == 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	ok := make([]bool, len(l))
	var wg sync.WaitGroup
	for i, s := range l {
		if s.Name == "" {
			return false
		}
		wg.Go(func() { ok[i] = lookup(ctx, &Probe{Target: s.IP, TLS: true, name: s.Name}) == nil })
	}
	wg.Wait()
	return !slices.Contains(ok, false)
}

var tlsPort, tlsRoots = "853", (*x509.CertPool)(nil) // tests use their own

func lookup(ctx context.Context, p *Probe) error {
	r := net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		if p.TLS {
			d := tls.Dialer{Config: &tls.Config{ServerName: p.name, RootCAs: tlsRoots, MinVersion: tls.VersionTLS12}}
			return d.DialContext(ctx, "tcp", net.JoinHostPort(p.Target, tlsPort))
		}
		return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort(p.Target, "53"))
	}}
	_, err := r.LookupNetIP(ctx, "ip4", "example.com.")
	return err
}

// ping sends ICMP echo requests; Ubuntu Server does not always have the ping program.
func ping(ctx context.Context, host string) error {
	c, err := net.Dial("ip4:icmp", host)
	if err != nil {
		return err
	}
	defer c.Close()
	id := uint16(os.Getpid())
	b := make([]byte, 1500)
	for seq := uint16(1); seq <= 3 && ctx.Err() == nil; seq++ {
		if _, err := c.Write(echo(id, seq)); err != nil {
			return err
		}
		c.SetReadDeadline(time.Now().Add(900 * time.Millisecond))
		for {
			// ReadFrom takes off the IP header; Read would leave it in front.
			n, _, err := c.(*net.IPConn).ReadFrom(b)
			if err != nil {
				break
			}
			if n >= 8 && b[0] == 0 && binary.BigEndian.Uint16(b[4:]) == id {
				return nil
			}
		}
	}
	return errors.New("no answer")
}

func echo(id, seq uint16) []byte {
	m := []byte{8, 0, 0, 0, byte(id >> 8), byte(id), byte(seq >> 8), byte(seq)}
	sum := uint32(0)
	for i := 0; i < len(m); i += 2 {
		sum += uint32(m[i])<<8 | uint32(m[i+1])
	}
	sum = sum>>16 + sum&0xffff
	sum += sum >> 16
	binary.BigEndian.PutUint16(m[2:], ^uint16(sum))
	return m
}
