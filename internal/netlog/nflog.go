package netlog

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"aisense/internal/compile"
)

// The rules hand what they log to this program (nflog) instead of writing it to
// the kernel log, and so to the system journal, which wore the disk for it.

const (
	msgPacket   = unix.NFNL_SUBSYS_ULOG<<8 | 0
	msgConfig   = unix.NFNL_SUBSYS_ULOG<<8 | 1
	attrCmd     = 1
	attrMode    = 2
	attrTimeout = 4
	attrThresh  = 5
	attrIn      = 4
	attrOut     = 5
	attrPayload = 9
	attrPrefix  = 10
	cmdBind     = 1
	copyPacket  = 2
	copyBytes   = 128 // the headers
)

func attribute(typ uint16, v []byte) []byte {
	b := make([]byte, 4, 4+len(v)+3)
	binary.NativeEndian.PutUint16(b, uint16(4+len(v)))
	binary.NativeEndian.PutUint16(b[2:], typ)
	b = append(b, v...)
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

// configure sends one setting of the group and waits for the kernel's answer.
func configure(fd int, seq uint32, attrs ...[]byte) error {
	// struct nfgenmsg: family, version and the group in network byte order.
	body := []byte{unix.AF_UNSPEC, 0, 0, 0}
	binary.BigEndian.PutUint16(body[2:], compile.LogGroup)
	for _, a := range attrs {
		body = append(body, a...)
	}
	m := make([]byte, unix.NLMSG_HDRLEN, unix.NLMSG_HDRLEN+len(body))
	binary.NativeEndian.PutUint32(m, uint32(unix.NLMSG_HDRLEN+len(body)))
	binary.NativeEndian.PutUint16(m[4:], msgConfig)
	binary.NativeEndian.PutUint16(m[6:], unix.NLM_F_REQUEST|unix.NLM_F_ACK)
	binary.NativeEndian.PutUint32(m[8:], seq)
	if err := unix.Sendto(fd, append(m, body...), 0, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); err != nil {
		return err
	}
	buf := make([]byte, 64<<10)
	for {
		n, _, err := unix.Recvfrom(fd, buf, 0)
		if err != nil {
			return err
		}
		msgs, err := syscall.ParseNetlinkMessage(buf[:n])
		if err != nil {
			return err
		}
		for _, x := range msgs {
			if x.Header.Type == unix.NLMSG_ERROR && x.Header.Seq == seq && len(x.Data) >= 4 {
				if code := int32(binary.NativeEndian.Uint32(x.Data)); code != 0 {
					return syscall.Errno(-code)
				}
				return nil
			}
		}
	}
}

// listen hands every logged packet to got until ctx ends or reading fails.
func listen(ctx context.Context, got func(msg string)) error {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_NETFILTER)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err := unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); err != nil {
		return err
	}
	_ = unix.SetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_RCVBUFFORCE, 1<<20)
	// A second without anything lets the loop see that ctx ended.
	if err := unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 1}); err != nil {
		return err
	}
	mode := binary.BigEndian.AppendUint32(nil, copyBytes)
	settings := [][]byte{
		attribute(attrCmd, []byte{cmdBind}),
		attribute(attrMode, append(mode, copyPacket, 0)),
		// Packets are handed over together, at the latest after a second.
		attribute(attrTimeout, binary.BigEndian.AppendUint32(nil, 100)),
		attribute(attrThresh, binary.BigEndian.AppendUint32(nil, 64)),
	}
	for i, s := range settings {
		if err := configure(fd, uint32(i+1), s); err != nil {
			return fmt.Errorf("log group %d: %w", compile.LogGroup, err)
		}
	}
	names := map[uint32]string{}
	name := func(index uint32) string {
		if index == 0 {
			return ""
		}
		if i, err := net.InterfaceByIndex(int(index)); err == nil {
			names[index] = i.Name
		}
		return names[index] // the last known, for a link that is gone
	}
	buf := make([]byte, 256<<10)
	for ctx.Err() == nil {
		n, _, err := unix.Recvfrom(fd, buf, 0)
		// ENOBUFS: more came than could be read; some lines are lost.
		if err == unix.EAGAIN || err == unix.EINTR || err == unix.ENOBUFS {
			continue
		}
		if err != nil {
			return err
		}
		msgs, err := syscall.ParseNetlinkMessage(buf[:n])
		if err != nil {
			continue
		}
		for _, m := range msgs {
			if m.Header.Type == msgPacket {
				if line, ok := describe(m.Data, name); ok {
					got(line)
				}
			}
		}
	}
	return nil
}

// describe writes one packet the way the kernel log does, which is what Parse
// and syslog servers read.
func describe(data []byte, name func(uint32) string) (string, bool) {
	if len(data) < 4 {
		return "", false
	}
	var prefix, in, out string
	var packet []byte
	for b := data[4:]; len(b) >= 4; {
		n := int(binary.NativeEndian.Uint16(b))
		if n < 4 || n > len(b) {
			break
		}
		v := b[4:n]
		switch binary.NativeEndian.Uint16(b[2:]) & 0x3fff {
		case attrPrefix:
			prefix = strings.TrimRight(string(v), "\x00")
		case attrIn:
			if len(v) == 4 {
				in = name(binary.BigEndian.Uint32(v))
			}
		case attrOut:
			if len(v) == 4 {
				out = name(binary.BigEndian.Uint32(v))
			}
		case attrPayload:
			packet = v
		}
		b = b[min((n+3)&^3, len(b)):]
	}
	head, ok := header(packet)
	if prefix == "" || !ok {
		return "", false
	}
	return fmt.Sprintf("%sIN=%s OUT=%s %s", prefix, in, out, head), true
}

var protocols = map[byte]string{1: "ICMP", 2: "IGMP", 6: "TCP", 17: "UDP", 47: "GRE", 50: "ESP", 58: "ICMPv6", 112: "VRRP", 132: "SCTP"}

// header describes the addresses and ports of an IPv4 or IPv6 packet.
func header(p []byte) (string, bool) {
	var src, dst netip.Addr
	var proto byte
	var rest []byte
	var length int
	switch {
	case len(p) >= 20 && p[0]>>4 == 4:
		src, dst, proto, length = netip.AddrFrom4([4]byte(p[12:16])), netip.AddrFrom4([4]byte(p[16:20])), p[9], int(binary.BigEndian.Uint16(p[2:]))
		// Only the first piece of a packet in pieces holds the ports.
		if h := int(p[0]&15) * 4; h >= 20 && len(p) >= h && binary.BigEndian.Uint16(p[6:])&0x1fff == 0 {
			rest = p[h:]
		}
	case len(p) >= 40 && p[0]>>4 == 6:
		src, dst, proto, length = netip.AddrFrom16([16]byte(p[8:24])), netip.AddrFrom16([16]byte(p[24:40])), p[6], 40+int(binary.BigEndian.Uint16(p[4:]))
		rest = p[40:]
		// Step over the extension headers in front of the protocol.
		for (proto == 0 || proto == 43 || proto == 60) && len(rest) >= 8 && len(rest) >= (int(rest[1])+1)*8 {
			proto, rest = rest[0], rest[(int(rest[1])+1)*8:]
		}
	default:
		return "", false
	}
	name, ok := protocols[proto]
	if !ok {
		name = fmt.Sprint(proto)
	}
	s := fmt.Sprintf("SRC=%s DST=%s LEN=%d PROTO=%s", src, dst, length, name)
	if (proto == 6 || proto == 17 || proto == 132) && len(rest) >= 4 {
		s += fmt.Sprintf(" SPT=%d DPT=%d", binary.BigEndian.Uint16(rest), binary.BigEndian.Uint16(rest[2:]))
	}
	if proto == 6 && len(rest) >= 14 {
		for _, f := range []struct {
			bit  byte
			name string
		}{{0x10, "ACK"}, {0x04, "RST"}, {0x02, "SYN"}, {0x01, "FIN"}} {
			if rest[13]&f.bit != 0 {
				s += " " + f.name
			}
		}
	}
	return s, true
}
