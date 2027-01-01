package gateway

import (
	"crypto/rand"
	"encoding/binary"
	"net"
	"net/netip"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

const (
	window  = 30              // pings that count for loss and delay
	overdue = 2 * time.Second // a ping without an answer after this is lost
)

type ping struct {
	sent time.Time
	rtt  time.Duration // 0: no answer yet
	seq  uint16
}

// history is what is known about one monitored address.
type history struct {
	pings []ping // newest last
	last  time.Time
}

func (h *history) add(p ping) {
	h.pings = append(h.pings, p)
	if len(h.pings) > window {
		h.pings = h.pings[1:]
	}
}

func (h *history) answer(seq uint16, at time.Time) {
	for k := range h.pings {
		if p := &h.pings[k]; p.seq == seq && p.rtt == 0 {
			p.rtt = max(at.Sub(p.sent), time.Microsecond)
			h.last = at
		}
	}
}

// quality returns the share of lost pings in percent and the mean delay.
func (h *history) quality(now time.Time) (loss int, delay time.Duration) {
	lost, answered := 0, 0
	for _, p := range h.pings {
		if p.rtt > 0 {
			answered++
			delay += p.rtt
		} else if now.Sub(p.sent) > overdue {
			lost++
		}
	}
	if answered > 0 {
		delay /= time.Duration(answered)
	}
	if lost+answered > 0 {
		loss = 100 * lost / (lost + answered)
	}
	return loss, delay
}

// prober pings addresses through one device, whatever the routing tables
// prefer: a WAN that is out of use has to be watched as well.
type prober struct {
	fd    int
	index int // of the device; a new PPPoE connection has another one
	six   bool
	id    uint16
	mu    sync.Mutex
	seq   uint16
	to    map[netip.Addr]*history
	done  chan struct{}
}

func newProber(dev *net.Interface, six bool) (*prober, error) {
	fam, proto := unix.AF_INET, unix.IPPROTO_ICMP
	if six {
		fam, proto = unix.AF_INET6, unix.IPPROTO_ICMPV6
	}
	fd, err := unix.Socket(fam, unix.SOCK_RAW|unix.SOCK_CLOEXEC, proto)
	if err != nil {
		return nil, err
	}
	if six {
		f := &unix.ICMPv6Filter{}
		for k := range f.Data {
			f.Data[k] = ^uint32(0)
		}
		f.Data[129/32] &^= 1 << (129 % 32)
		err = unix.SetsockoptICMPv6Filter(fd, unix.IPPROTO_ICMPV6, unix.ICMPV6_FILTER, f)
	} else {
		err = unix.SetsockoptInt(fd, unix.SOL_RAW, 1, ^1) // ICMP_FILTER: echo replies only
	}
	if err == nil {
		err = unix.BindToDevice(fd, dev.Name)
	}
	if err == nil {
		err = unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Usec: 500000})
	}
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	b := make([]byte, 2)
	rand.Read(b)
	p := &prober{fd: fd, index: dev.Index, six: six, id: binary.BigEndian.Uint16(b), to: map[netip.Addr]*history{}, done: make(chan struct{})}
	go p.read()
	return p, nil
}

func (p *prober) close() { close(p.done) }

func (p *prober) read() {
	defer unix.Close(p.fd)
	b := make([]byte, 2048)
	for {
		n, from, err := unix.Recvfrom(p.fd, b, 0)
		now := time.Now()
		select {
		case <-p.done:
			return
		default:
		}
		if err != nil {
			if err != unix.EAGAIN && err != unix.EINTR {
				time.Sleep(100 * time.Millisecond) // the device may be gone; tick replaces us
			}
			continue
		}
		m := b[:n]
		var src netip.Addr
		switch a := from.(type) {
		case *unix.SockaddrInet4:
			src = netip.AddrFrom4(a.Addr)
			if n < 20 || n < int(m[0]&15)*4 {
				continue
			}
			m = m[int(m[0]&15)*4:]
		case *unix.SockaddrInet6:
			src = netip.AddrFrom16(a.Addr)
		}
		if len(m) < 8 || binary.BigEndian.Uint16(m[4:]) != p.id {
			continue
		}
		p.mu.Lock()
		if h := p.to[src]; h != nil {
			h.answer(binary.BigEndian.Uint16(m[6:]), now)
		}
		p.mu.Unlock()
	}
}

// send pings every target once and forgets others.
func (p *prober) send(targets []netip.Addr) {
	p.mu.Lock()
	defer p.mu.Unlock()
	keep := map[netip.Addr]*history{}
	for _, t := range targets {
		if keep[t] = p.to[t]; keep[t] == nil {
			keep[t] = &history{}
		}
	}
	p.to = keep
	p.seq++
	for t, h := range p.to {
		m := []byte{8, 0, 0, 0, byte(p.id >> 8), byte(p.id), byte(p.seq >> 8), byte(p.seq)}
		var to unix.Sockaddr
		if p.six {
			m[0] = 128 // the kernel adds the checksum
			to = &unix.SockaddrInet6{Addr: t.As16()}
		} else {
			sum := uint32(0)
			for k := 0; k < len(m); k += 2 {
				sum += uint32(m[k])<<8 | uint32(m[k+1])
			}
			sum = sum>>16 + sum&0xffff
			binary.BigEndian.PutUint16(m[2:], ^uint16(sum+sum>>16))
			to = &unix.SockaddrInet4{Addr: t.As4()}
		}
		h.add(ping{sent: time.Now(), seq: p.seq})
		unix.Sendto(p.fd, m, unix.MSG_DONTWAIT, to) // one that cannot be sent is a lost one
	}
}

// result is that of the best target: one that does not answer proves nothing.
func (p *prober) result(now time.Time) (last time.Time, loss int, delay time.Duration, best netip.Addr) {
	p.mu.Lock()
	defer p.mu.Unlock()
	first := true
	for a, h := range p.to {
		if h.last.After(last) {
			last = h.last
		}
		l, d := h.quality(now)
		if first || l < loss || l == loss && d < delay {
			loss, delay, best, first = l, d, a, false
		}
	}
	return last, loss, delay, best
}
