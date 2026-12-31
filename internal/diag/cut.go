package diag

import (
	"encoding/binary"
	"net/netip"
	"slices"
	"syscall"

	"golang.org/x/sys/unix"
)

// Cut forgets the connections that began in one of the networks from and do not
// end at this machine (own), so that their next packet meets the rules again.
func Cut(from []netip.Prefix, own []netip.Addr) (int, error) {
	return CutMatching([]Match{{Src: End{Nets: from}}}, own)
}

// End is one end of a connection: in Nets (anywhere when empty) and not in Not.
type End struct{ Nets, Not []netip.Prefix }

// Match says which connections to forget. The source is who began it, the
// destination who really answers, after any address translation.
type Match struct {
	Src, Dst           End
	Family             string // "4", "6" or both
	Protos             []byte // any when empty
	SrcPorts, DstPorts [][2]uint16
}

func (e End) holds(a netip.Addr) bool {
	in := func(l []netip.Prefix) bool {
		return slices.ContainsFunc(l, func(p netip.Prefix) bool { return p.Contains(a) })
	}
	return (len(e.Nets) == 0 || in(e.Nets)) && !in(e.Not)
}

func inPorts(l [][2]uint16, p uint16) bool {
	return len(l) == 0 || slices.ContainsFunc(l, func(r [2]uint16) bool { return r[0] <= p && p <= r[1] })
}

// matches looks at both directions of one connection. What ends at this machine
// is left alone, so that nobody is cut off from its administration.
func (m Match) matches(orig, reply tuple, own []netip.Addr) bool {
	if slices.Contains(own, orig.dst) && reply.src == orig.dst {
		return false
	}
	to, port := reply.src, reply.sport
	if !to.IsValid() {
		to, port = orig.dst, orig.dport
	}
	return (m.Family != "4" || orig.src.Is4()) && (m.Family != "6" || orig.src.Is6()) &&
		(len(m.Protos) == 0 || slices.Contains(m.Protos, orig.proto)) &&
		m.Src.holds(orig.src) && m.Dst.holds(to) && inPorts(m.SrcPorts, orig.sport) && inPorts(m.DstPorts, port)
}

// CutMatching forgets the connections that one of the matches speaks of.
func CutMatching(matches []Match, own []netip.Addr) (int, error) {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_NETFILTER)
	if err != nil {
		return 0, err
	}
	defer unix.Close(fd)
	unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 3})
	var doomed [][]byte // requests
	err = dump(fd, func(m []byte) {
		a := attrs(m[4:])
		orig, reply := parseTuple(a[1]), parseTuple(a[2])
		if slices.ContainsFunc(matches, func(x Match) bool { return x.matches(orig, reply, own) }) {
			doomed = append(doomed, deletion(m[0], a[1], a[18])) // 18: the zone
		}
	})
	if err != nil {
		return 0, err
	}
	n := 0
	for _, req := range doomed {
		if unix.Sendto(fd, req, 0, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}) == nil {
			n++
		}
	}
	return n, nil
}

// deletion asks to remove the connection with this original tuple.
func deletion(family byte, tuple, zone []byte) []byte {
	req := make([]byte, 20)
	binary.NativeEndian.PutUint16(req[4:], 1<<8|2) // ctnetlink, delete
	binary.NativeEndian.PutUint16(req[6:], unix.NLM_F_REQUEST)
	req[16] = family
	add := func(kind uint16, b []byte) {
		if len(b) == 0 {
			return
		}
		h := make([]byte, 4)
		binary.NativeEndian.PutUint16(h, uint16(4+len(b)))
		binary.NativeEndian.PutUint16(h[2:], kind)
		req = append(append(req, h...), b...)
		for len(req)%4 != 0 {
			req = append(req, 0)
		}
	}
	add(1|0x8000, tuple)
	add(18, zone)
	binary.NativeEndian.PutUint32(req, uint32(len(req)))
	return req
}

// dump calls each for every connection; m starts with the netfilter header.
func dump(fd int, each func(m []byte)) error {
	req := make([]byte, 20) // nlmsghdr and nfgenmsg
	binary.NativeEndian.PutUint32(req, 20)
	binary.NativeEndian.PutUint16(req[4:], 1<<8|1) // ctnetlink, get
	binary.NativeEndian.PutUint16(req[6:], unix.NLM_F_REQUEST|unix.NLM_F_DUMP)
	if err := unix.Sendto(fd, req, 0, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); err != nil {
		return err
	}
	buf := make([]byte, 1<<16)
	for {
		n, _, err := unix.Recvfrom(fd, buf, 0)
		if err != nil {
			return err
		}
		msgs, err := syscall.ParseNetlinkMessage(buf[:n])
		if err != nil {
			return err
		}
		for _, m := range msgs {
			switch m.Header.Type {
			case unix.NLMSG_DONE:
				return nil
			case unix.NLMSG_ERROR:
				return errTable
			}
			if len(m.Data) >= 4 {
				each(m.Data)
			}
		}
	}
}
