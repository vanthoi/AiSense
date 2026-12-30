package diag

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"golang.org/x/sys/unix"
)

// Filter says which packets a capture keeps. Empty fields keep everything.
type Filter struct {
	Device  string `json:"device"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Proto   string `json:"proto"` // "" | tcp | udp | icmp | arp
	Seconds int    `json:"seconds"`
}

type Capture struct {
	Lines []string `json:"lines"`
	Count int      `json:"count"`
	Pcap  []byte   `json:"pcap"` // for Wireshark
}

const (
	maxPackets = 2000
	snaplen    = 1600
)

type packet struct {
	proto        string
	src, dst     netip.Addr
	sport, dport uint16
	note         string
}

// decode reads as far as a summary and the filter need. link is true when the
// frame starts with an Ethernet header.
func decode(b []byte, link bool) (p packet) {
	etype := uint16(0)
	if link {
		if len(b) < 14 {
			return p
		}
		etype, b = binary.BigEndian.Uint16(b[12:]), b[14:]
		for etype == 0x8100 && len(b) >= 4 {
			etype, b = binary.BigEndian.Uint16(b[2:]), b[4:]
		}
		if etype == 0x8864 && len(b) >= 8 { // PPPoE session
			b = b[8:]
			etype = 0
		}
	}
	if etype == 0x8863 || etype == 0x8864 {
		p.proto = "pppoe"
		return p
	}
	if etype == 0x0806 {
		p.proto = "arp"
		if len(b) >= 28 {
			p.src, p.dst = netip.AddrFrom4([4]byte(b[14:18])), netip.AddrFrom4([4]byte(b[24:28]))
			p.note = "who has " + p.dst.String()
			if b[7] == 2 {
				p.note = p.src.String() + " is at " + net.HardwareAddr(b[8:14]).String()
			}
		}
		return p
	}
	if len(b) < 20 {
		return p
	}
	var next byte
	switch b[0] >> 4 {
	case 4:
		n := int(b[0]&15) * 4
		if n < 20 || len(b) < n {
			return p
		}
		p.src, p.dst, next = netip.AddrFrom4([4]byte(b[12:16])), netip.AddrFrom4([4]byte(b[16:20])), b[9]
		if binary.BigEndian.Uint16(b[6:])&0x1fff != 0 {
			p.proto = "fragment"
			return p
		}
		b = b[n:]
	case 6:
		if len(b) < 40 {
			return p
		}
		p.src, p.dst, next = netip.AddrFrom16([16]byte(b[8:24])), netip.AddrFrom16([16]byte(b[24:40])), b[6]
		b = b[40:]
	default:
		return p
	}
	p.proto = protoNames[next]
	if p.proto == "" {
		p.proto = fmt.Sprintf("ip protocol %d", next)
	}
	switch {
	case (next == 6 || next == 17) && len(b) >= 4:
		p.sport, p.dport = binary.BigEndian.Uint16(b), binary.BigEndian.Uint16(b[2:])
		if next == 6 && len(b) >= 14 {
			for i, f := range []string{"FIN", "SYN", "RST", "PSH"} {
				if b[13]&(1<<i) != 0 {
					p.note += f + " "
				}
			}
		}
	case (next == 1 || next == 58) && len(b) >= 2:
		p.note = fmt.Sprintf("type %d code %d", b[0], b[1])
	}
	return p
}

func (f Filter) keeps(p packet, host netip.Addr) bool {
	if host.IsValid() && p.src != host && p.dst != host {
		return false
	}
	if f.Port != 0 && int(p.sport) != f.Port && int(p.dport) != f.Port {
		return false
	}
	switch f.Proto {
	case "":
		return true
	case "icmp":
		return p.proto == "icmp" || p.proto == "icmpv6"
	}
	return p.proto == f.Proto
}

func (p packet) line(at time.Time, length int) string {
	s := at.Format("15:04:05.000") + "  " + p.proto
	if p.src.IsValid() {
		s += "  " + address(p.src, p.sport) + " > " + address(p.dst, p.dport)
	}
	return fmt.Sprintf("%s  %d bytes  %s", s, length, p.note)
}

func htons(v uint16) uint16 { return v<<8 | v>>8 }

// Run captures on one card until the time is up or enough was seen.
func Run(ctx context.Context, f Filter) (Capture, error) {
	out := Capture{Lines: []string{}}
	var host netip.Addr
	if f.Host != "" {
		a, err := netip.ParseAddr(f.Host)
		if err != nil {
			return out, errors.New("filter by an IP address")
		}
		host = a
	}
	card, err := net.InterfaceByName(f.Device)
	if err != nil {
		return out, errors.New("choose an interface that exists")
	}
	link := len(card.HardwareAddr) == 6 // ppp and WireGuard carry bare IP
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW|unix.SOCK_CLOEXEC, int(htons(unix.ETH_P_ALL)))
	if err != nil {
		return out, err
	}
	defer unix.Close(fd)
	if err := unix.Bind(fd, &unix.SockaddrLinklayer{Protocol: htons(unix.ETH_P_ALL), Ifindex: card.Index}); err != nil {
		return out, err
	}
	unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Usec: 200000})
	// pcap file header: 101 is bare IP, 1 is Ethernet.
	kind := uint32(101)
	if link {
		kind = 1
	}
	for _, v := range []uint32{0xa1b2c3d4, 4<<16 | 2, 0, 0, snaplen, kind} {
		out.Pcap = binary.LittleEndian.AppendUint32(out.Pcap, v)
	}
	b := make([]byte, 1<<16)
	for end := time.Now().Add(time.Duration(min(max(f.Seconds, 1), 30)) * time.Second); time.Now().Before(end) && out.Count < maxPackets && ctx.Err() == nil; {
		n, _, err := unix.Recvfrom(fd, b, unix.MSG_TRUNC)
		if err != nil {
			if err == unix.EAGAIN || err == unix.EINTR {
				continue
			}
			return out, err
		}
		kept := min(n, snaplen)
		p := decode(b[:min(n, len(b))], link)
		if !f.keeps(p, host) {
			continue
		}
		now := time.Now()
		out.Count++
		if len(out.Lines) < 500 {
			out.Lines = append(out.Lines, p.line(now, n))
		}
		for _, v := range []uint32{uint32(now.Unix()), uint32(now.Nanosecond() / 1000), uint32(kept), uint32(n)} {
			out.Pcap = binary.LittleEndian.AppendUint32(out.Pcap, v)
		}
		out.Pcap = append(out.Pcap, b[:kept]...)
	}
	return out, nil
}
