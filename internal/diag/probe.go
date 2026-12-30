// Package diag holds the tools for finding out why the network does not work:
// ping, traceroute, name lookups, the tables of the kernel and packet capture.
// They are part of the program, so none of them needs a package installed.
package diag

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// target resolves what a person typed to one address.
func target(ctx context.Context, host string) (netip.Addr, error) {
	if a, err := netip.ParseAddr(host); err == nil {
		return a.Unmap(), nil
	}
	if err := checkName(host); err != nil {
		return netip.Addr{}, err
	}
	l, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(l) == 0 {
		return netip.Addr{}, fmt.Errorf("the name %s cannot be resolved", host)
	}
	for _, a := range l { // IPv4 first: not every line has IPv6
		if a.Unmap().Is4() {
			return a.Unmap(), nil
		}
	}
	return l[0], nil
}

func checkName(s string) error {
	bad := strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_')
	})
	if s == "" || len(s) > 253 || bad >= 0 {
		return errors.New("enter a host name or an IP address")
	}
	return nil
}

type echo struct {
	fd        int
	v6        bool
	to        netip.Addr
	id        uint16
	reply     byte
	exceeded  byte
	unreached byte
}

func newEcho(to netip.Addr, dev string) (*echo, error) {
	e := &echo{to: to, id: uint16(rand.Uint32()), reply: 0, exceeded: 11, unreached: 3}
	fam, proto := unix.AF_INET, unix.IPPROTO_ICMP
	if to.Is6() {
		e.v6, e.reply, e.exceeded, e.unreached = true, 129, 3, 1
		fam, proto = unix.AF_INET6, unix.IPPROTO_ICMPV6
	}
	fd, err := unix.Socket(fam, unix.SOCK_RAW|unix.SOCK_CLOEXEC, proto)
	if err != nil {
		return nil, err
	}
	e.fd = fd
	if dev != "" {
		if err := unix.BindToDevice(fd, dev); err != nil {
			unix.Close(fd)
			return nil, fmt.Errorf("%s: %w", dev, err)
		}
	}
	return e, nil
}

func (e *echo) close() { unix.Close(e.fd) }

// send sends one echo request that may pass ttl routers.
func (e *echo) send(seq uint16, ttl int) error {
	b := make([]byte, 40)
	b[0] = 8
	level, opt := unix.IPPROTO_IP, unix.IP_TTL
	var sa unix.Sockaddr = &unix.SockaddrInet4{Addr: [4]byte{}}
	if e.v6 {
		b[0], level, opt = 128, unix.IPPROTO_IPV6, unix.IPV6_UNICAST_HOPS
		sa = &unix.SockaddrInet6{Addr: e.to.As16()}
	} else {
		sa = &unix.SockaddrInet4{Addr: e.to.As4()}
	}
	binary.BigEndian.PutUint16(b[4:], e.id)
	binary.BigEndian.PutUint16(b[6:], seq)
	if !e.v6 { // the kernel makes the ICMPv6 sum itself
		binary.BigEndian.PutUint16(b[2:], checksum(b))
	}
	if err := unix.SetsockoptInt(e.fd, level, opt, ttl); err != nil {
		return err
	}
	return unix.Sendto(e.fd, b, 0, sa)
}

func checksum(b []byte) uint16 {
	var s uint32
	for i := 0; i+1 < len(b); i += 2 {
		s += uint32(binary.BigEndian.Uint16(b[i:]))
	}
	for s>>16 != 0 {
		s = s&0xffff + s>>16
	}
	return ^uint16(s)
}

// match reads an ICMP message (without its IP header) and tells whether it
// answers request seq, and with which type.
func (e *echo) match(b []byte, seq uint16) (byte, bool) {
	if len(b) < 8 {
		return 0, false
	}
	kind := b[0]
	inner := b
	switch kind {
	case e.reply:
	case e.exceeded, e.unreached: // the header of our request comes back inside
		inner = b[8:]
		if e.v6 {
			if len(inner) < 48 {
				return 0, false
			}
			inner = inner[40:]
		} else {
			if len(inner) < 1 {
				return 0, false
			}
			n := int(inner[0]&15) * 4
			if len(inner) < n+8 {
				return 0, false
			}
			inner = inner[n:]
		}
	default:
		return 0, false
	}
	return kind, binary.BigEndian.Uint16(inner[4:]) == e.id && binary.BigEndian.Uint16(inner[6:]) == seq
}

// wait returns who answered request seq, or ok false when nobody did in time.
func (e *echo) wait(ctx context.Context, seq uint16, timeout time.Duration) (from netip.Addr, kind byte, ok bool) {
	b := make([]byte, 1500)
	for end := time.Now().Add(timeout); ctx.Err() == nil; {
		left := time.Until(end)
		if left <= 0 {
			break
		}
		fds := []unix.PollFd{{Fd: int32(e.fd), Events: unix.POLLIN}}
		if n, err := unix.Poll(fds, max(1, int(left.Milliseconds()))); n <= 0 {
			if err == unix.EINTR {
				continue
			}
			break
		}
		n, sa, err := unix.Recvfrom(e.fd, b, 0)
		if err != nil {
			break
		}
		msg := b[:n]
		switch a := sa.(type) {
		case *unix.SockaddrInet4:
			from = netip.AddrFrom4(a.Addr)
			if n < 20 || n < int(msg[0]&15)*4 {
				continue
			}
			msg = msg[int(msg[0]&15)*4:]
		case *unix.SockaddrInet6:
			from = netip.AddrFrom16(a.Addr)
		}
		if kind, ok := e.match(msg, seq); ok {
			return from, kind, true
		}
	}
	return netip.Addr{}, 0, false
}

func ms(d time.Duration) string {
	return strconv.FormatFloat(float64(d.Microseconds())/1000, 'f', 1, 64) + " ms"
}

// Ping sends count echo requests to host, through card dev if it is given.
func Ping(ctx context.Context, host, dev string, count int) ([]string, error) {
	to, err := target(ctx, host)
	if err != nil {
		return nil, err
	}
	e, err := newEcho(to, dev)
	if err != nil {
		return nil, err
	}
	defer e.close()
	out := []string{"PING " + host + " (" + to.String() + ")"}
	count = min(max(count, 1), 10)
	got := 0
	for seq := range count {
		start := time.Now()
		if err := e.send(uint16(seq+1), 64); err != nil {
			return append(out, "cannot send: "+err.Error()), nil
		}
		from, kind, ok := e.wait(ctx, uint16(seq+1), time.Second)
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("%d: no answer", seq+1))
		case kind != e.reply:
			out = append(out, fmt.Sprintf("%d: %s says it cannot be reached", seq+1, from))
		default:
			got++
			out = append(out, fmt.Sprintf("%d: answer from %s in %s", seq+1, from, ms(time.Since(start))))
			time.Sleep(200 * time.Millisecond)
		}
	}
	return append(out, fmt.Sprintf("%d sent, %d answered, %d%% lost", count, got, (count-got)*100/count)), nil
}

// Traceroute lists the routers on the way to host.
func Traceroute(ctx context.Context, host, dev string) ([]string, error) {
	to, err := target(ctx, host)
	if err != nil {
		return nil, err
	}
	e, err := newEcho(to, dev)
	if err != nil {
		return nil, err
	}
	defer e.close()
	out := []string{"Way to " + host + " (" + to.String() + ")"}
	silent := 0
	for ttl := 1; ttl <= 30 && ctx.Err() == nil; ttl++ {
		start := time.Now()
		if err := e.send(uint16(ttl), ttl); err != nil {
			return append(out, "cannot send: "+err.Error()), nil
		}
		from, kind, ok := e.wait(ctx, uint16(ttl), time.Second)
		if !ok {
			out = append(out, fmt.Sprintf("%2d  *", ttl))
			if silent++; silent == 6 {
				return append(out, "no further answers"), nil
			}
			continue
		}
		silent = 0
		out = append(out, fmt.Sprintf("%2d  %s  %s", ttl, from, ms(time.Since(start))))
		if kind != e.exceeded {
			break
		}
	}
	return out, nil
}

// Lookup asks the given server, or the one this machine uses, about a name.
func Lookup(ctx context.Context, name, server string) ([]string, error) {
	r := &net.Resolver{}
	if server != "" {
		a, err := netip.ParseAddr(server)
		if err != nil {
			return nil, errors.New("the server must be an IP address")
		}
		r = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, netip.AddrPortFrom(a, 53).String())
		}}
	}
	start := time.Now()
	if a, err := netip.ParseAddr(name); err == nil {
		l, err := r.LookupAddr(ctx, a.String())
		if err != nil {
			return []string{err.Error()}, nil
		}
		return append(l, "answered in "+ms(time.Since(start))), nil
	}
	if err := checkName(name); err != nil {
		return nil, err
	}
	l, err := r.LookupNetIP(ctx, "ip", name)
	if err != nil {
		return []string{err.Error()}, nil
	}
	var out []string
	for _, a := range l {
		out = append(out, a.Unmap().String())
	}
	return append(out, "answered in "+ms(time.Since(start))), nil
}

// Port tries to open a TCP connection.
func Port(ctx context.Context, host string, port int) ([]string, error) {
	if port < 1 || port > 65535 {
		return nil, errors.New("enter a port from 1 to 65535")
	}
	to, err := target(ctx, host)
	if err != nil {
		return nil, err
	}
	at := netip.AddrPortFrom(to, uint16(port)).String()
	ctx, end := context.WithTimeout(ctx, 5*time.Second)
	defer end()
	start := time.Now()
	c, err := (&net.Dialer{}).DialContext(ctx, "tcp", at)
	if err != nil {
		return []string{at + ": closed or not reachable", err.Error()}, nil
	}
	c.Close()
	return []string{at + ": open, connected in " + ms(time.Since(start))}, nil
}
