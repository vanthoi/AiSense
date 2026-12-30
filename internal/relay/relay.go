package relay

import (
	"context"
	"log"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"aisense/internal/config"
	"aisense/internal/trace"
)

// link is one LAN with one address family.
type link struct {
	name, device string
	index        int
	own          netip.Addr // tells the server which network the request is from
	servers      []netip.Addr
	circuit      string // "" without circuit and agent ID
	agent        string
}

func (l link) equal(m link) bool {
	return l.name == m.name && l.device == m.device && l.index == m.index && l.own == m.own && l.circuit == m.circuit && l.agent == m.agent && slices.Equal(l.servers, m.servers)
}

func (l link) what() string {
	if l.own.Is6() {
		return "DHCPv6 relay"
	}
	return "DHCP relay"
}

// wanted lists what should run now. A LAN that follows the prefix of WAN has
// no address until there is one, and gets another when the provider changes it.
func wanted(c *config.Config, card func(string) (int, []netip.Addr)) map[string]link {
	m := map[string]link{}
	for _, x := range []struct {
		r  config.Relay
		v6 bool
	}{{c.Relay, false}, {c.Relay6, true}} {
		for _, i := range c.Interfaces {
			if !x.r.On(i.ID) || i.Disabled {
				continue
			}
			index, addrs := card(i.Device)
			k := slices.IndexFunc(addrs, func(a netip.Addr) bool {
				if !x.v6 || i.IPv6.Mode == "static" {
					s := i.Address
					if x.v6 {
						s = i.IPv6.Address
					}
					p, err := netip.ParsePrefix(s)
					return err == nil && p.Addr() == a
				}
				return a.Is6() && a.IsGlobalUnicast()
			})
			if k < 0 {
				continue
			}
			l := link{name: i.Name, device: i.Device, index: index, own: addrs[k]}
			for _, s := range x.r.Servers {
				if a, err := netip.ParseAddr(s); err == nil {
					l.servers = append(l.servers, a)
				}
			}
			if x.r.AgentID {
				l.circuit, l.agent = i.Device, c.Hostname
			}
			m[l.what()+i.ID] = l
		}
	}
	return m
}

func card(name string) (int, []netip.Addr) {
	ifi, err := net.InterfaceByName(name)
	if err != nil {
		return 0, nil
	}
	l, _ := ifi.Addrs()
	var out []netip.Addr
	for _, a := range l {
		if n, ok := a.(*net.IPNet); ok {
			if x, ok := netip.AddrFromSlice(n.IP); ok {
				out = append(out, x.Unmap())
			}
		}
	}
	return ifi.Index, out
}

// Loop follows the configuration in effect and the addresses of the cards
// until ctx ends.
func Loop(ctx context.Context, live func() *config.Config) {
	running, failed := map[string]*worker{}, map[string]string{}
	stop := func(k string) {
		running[k].close()
		delete(running, k)
	}
	defer func() {
		for k := range running {
			stop(k)
		}
	}()
	for t := time.NewTicker(2 * time.Second); ; {
		want := map[string]link{}
		if c := live(); c.Relay.Enabled || c.Relay6.Enabled {
			want = wanted(c, card)
		}
		for k, w := range running {
			if l, ok := want[k]; !ok || !l.equal(w.link) || w.dead() {
				stop(k)
			}
		}
		for k, l := range want {
			if running[k] != nil {
				running[k].silence()
				continue
			}
			w, err := start(l)
			if err != nil { // a new address may need a moment; tried again
				if failed[k] != err.Error() {
					failed[k] = err.Error()
					trace.Warnf("%s: %s cannot start yet: %v", l.what(), l.name, err)
				}
				continue
			}
			delete(failed, k)
			running[k] = w
			log.Printf("%s: requests from %s go to %s, as %s", l.what(), l.name, join(l.servers), l.own)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func join(l []netip.Addr) string {
	var s []string
	for _, a := range l {
		s = append(s, a.String())
	}
	return strings.Join(s, ", ")
}

type worker struct {
	link
	down, up *net.UDPConn // towards the machines, towards the servers

	mu     sync.Mutex
	asked  time.Time // first request since the last answer
	quiet  bool      // and that has been logged
	broken bool
}

// listen shares the port with dnsmasq, which may serve other LANs. The more
// exactly bound socket gets the packet, and broadcasts reach both.
func listen(network string, addr netip.AddrPort, device string) (*net.UDPConn, error) {
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) (err error) {
		if e := c.Control(func(f uintptr) {
			fd := int(f)
			for _, o := range []int{unix.SO_REUSEADDR, unix.SO_REUSEPORT, unix.SO_BROADCAST} {
				if err = unix.SetsockoptInt(fd, unix.SOL_SOCKET, o, 1); err != nil {
					return
				}
			}
			if device != "" {
				err = unix.BindToDevice(fd, device)
			}
		}); e != nil {
			return e
		}
		return err
	}}
	p, err := lc.ListenPacket(context.Background(), network, addr.String())
	if err != nil {
		return nil, err
	}
	return p.(*net.UDPConn), nil
}

func start(l link) (*worker, error) {
	network, port, all := "udp4", uint16(67), netip.IPv4Unspecified()
	if l.own.Is6() {
		network, port, all = "udp6", 547, netip.IPv6Unspecified()
	}
	w := &worker{link: l}
	var err error
	if w.down, err = listen(network, netip.AddrPortFrom(all, port), l.device); err != nil {
		return nil, err
	}
	if w.up, err = listen(network, netip.AddrPortFrom(l.own, port), ""); err != nil {
		w.down.Close()
		return nil, err
	}
	if l.own.Is6() {
		raw, e := w.down.SyscallConn()
		if e == nil {
			e = raw.Control(func(fd uintptr) {
				err = unix.SetsockoptIPv6Mreq(int(fd), unix.IPPROTO_IPV6, unix.IPV6_JOIN_GROUP,
					&unix.IPv6Mreq{Multiaddr: netip.MustParseAddr("ff02::1:2").As16(), Interface: uint32(l.index)})
			})
		}
		if e != nil {
			err = e
		}
		if err != nil {
			w.close()
			return nil, err
		}
	}
	go w.read(w.down, w.fromClient)
	go w.read(w.up, w.fromServer)
	return w, nil
}

func (w *worker) close() { w.down.Close(); w.up.Close() }

func (w *worker) dead() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.broken }

func (w *worker) read(c *net.UDPConn, handle func([]byte, netip.AddrPort)) {
	buf := make([]byte, 65535)
	for {
		n, from, err := c.ReadFromUDPAddrPort(buf)
		if err != nil {
			// Such as an unreachable server; only a closed socket is final.
			if e, ok := err.(net.Error); ok && e.Timeout() || strings.Contains(err.Error(), "refused") {
				continue
			}
			w.mu.Lock()
			w.broken = true
			w.mu.Unlock()
			return
		}
		handle(buf[:n], from)
	}
}

func (w *worker) fromClient(b []byte, from netip.AddrPort) {
	port := uint16(67)
	if w.own.Is4() {
		b = request4(b, w.own, w.circuit, w.agent)
	} else {
		port = 547
		peer := from.Addr().WithZone("")
		b = request6(b, w.own, peer, macOf(peer, w.index), w.circuit)
	}
	if b == nil {
		return
	}
	w.mu.Lock()
	if w.asked.IsZero() {
		w.asked = time.Now()
	}
	w.mu.Unlock()
	for _, s := range w.servers {
		w.up.WriteToUDPAddrPort(b, netip.AddrPortFrom(s, port)) // the client asks again when it is lost
	}
}

func (w *worker) fromServer(b []byte, from netip.AddrPort) {
	if !slices.Contains(w.servers, from.Addr().Unmap()) {
		return
	}
	if w.own.Is4() {
		if b = reply4(b, w.own, w.circuit != ""); b == nil {
			return
		}
		w.answered()
		// The machine has no address yet, and all of them accept a broadcast.
		w.down.WriteToUDPAddrPort(b, netip.AddrPortFrom(netip.AddrFrom4([4]byte{255, 255, 255, 255}), 68))
		return
	}
	msg, peer, port, ok := reply6(b, w.own)
	if !ok {
		return
	}
	w.answered()
	if peer.IsLinkLocalUnicast() {
		peer = peer.WithZone(w.device)
	}
	w.down.WriteToUDPAddrPort(msg, netip.AddrPortFrom(peer, uint16(port)))
}

func (w *worker) answered() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.quiet {
		log.Printf("%s: the server answers %s again", w.what(), w.name)
	}
	w.asked, w.quiet = time.Time{}, false
}

// silence notes once that machines ask and nobody answers.
func (w *worker) silence() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.quiet && !w.asked.IsZero() && time.Since(w.asked) > 10*time.Second {
		w.quiet = true
		trace.Warnf("%s: no answer from %s for the machines in %s. Check that the server runs, has a range for this network and a route back to %s", w.what(), join(w.servers), w.name, w.own)
	}
}

// macOf finds the MAC address behind a link-local address: in the neighbour
// table, or in the address itself when it was made from it.
func macOf(a netip.Addr, index int) []byte {
	if !a.IsLinkLocalUnicast() {
		return nil
	}
	b := a.As16()
	if b[11] == 0xff && b[12] == 0xfe {
		return []byte{b[8] ^ 2, b[9], b[10], b[13], b[14], b[15]}
	}
	rib, err := syscall.NetlinkRIB(syscall.RTM_GETNEIGH, syscall.AF_INET6)
	if err != nil {
		return nil
	}
	l, err := syscall.ParseNetlinkMessage(rib)
	if err != nil {
		return nil
	}
	for _, m := range l {
		if m.Header.Type == syscall.RTM_NEWNEIGH {
			if mac := neighbour(m.Data, b[:], index); mac != nil {
				return mac
			}
		}
	}
	return nil
}
