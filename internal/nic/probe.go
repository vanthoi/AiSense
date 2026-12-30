package nic

import (
	"encoding/binary"
	"net"
	"net/netip"
	"time"

	"golang.org/x/sys/unix"
)

// Holder asks the network of a device whether someone there has this IPv4
// address, and returns the hardware address that answers, or "". It asks as
// RFC 5227 does, with no sender address, so nothing learns a wrong one. A
// device that cannot be asked (absent, down, no right) answers nothing.
func Holder(dev string, ip netip.Addr) string {
	ifi, err := net.InterfaceByName(dev)
	if err != nil || len(ifi.HardwareAddr) != 6 || !ip.Is4() {
		return ""
	}
	proto := binary.NativeEndian.Uint16(binary.BigEndian.AppendUint16(nil, unix.ETH_P_ARP))
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, int(proto))
	if err != nil {
		return ""
	}
	defer unix.Close(fd)
	if unix.Bind(fd, &unix.SockaddrLinklayer{Protocol: proto, Ifindex: ifi.Index}) != nil ||
		unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Usec: 100_000}) != nil {
		return ""
	}
	all := &unix.SockaddrLinklayer{Protocol: proto, Ifindex: ifi.Index, Halen: 6, Addr: [8]byte{255, 255, 255, 255, 255, 255}}
	ask := arpProbe(ifi.HardwareAddr, ip)
	buf := make([]byte, 128)
	for range 3 {
		if unix.Sendto(fd, ask, 0, all) != nil {
			return ""
		}
		for end := time.Now().Add(400 * time.Millisecond); time.Now().Before(end); {
			n, _, err := unix.Recvfrom(fd, buf, 0)
			if err != nil {
				continue
			}
			if mac := arpSender(buf[:n], ip); mac != nil && mac.String() != ifi.HardwareAddr.String() {
				return mac.String()
			}
		}
	}
	return ""
}

// arpProbe is the question "who has ip", for Ethernet and IPv4.
func arpProbe(own net.HardwareAddr, ip netip.Addr) []byte {
	b := []byte{0, 1, 8, 0, 6, 4, 0, 1}
	b = append(b, own...)
	b = append(b, 0, 0, 0, 0) // no sender address
	b = append(b, 0, 0, 0, 0, 0, 0)
	a := ip.As4()
	return append(b, a[:]...)
}

// arpSender returns the hardware address of an ARP message sent from ip.
func arpSender(b []byte, ip netip.Addr) net.HardwareAddr {
	if len(b) < 28 || binary.BigEndian.Uint16(b[2:]) != 0x0800 || b[4] != 6 || b[5] != 4 || netip.AddrFrom4([4]byte(b[14:18])) != ip {
		return nil
	}
	return net.HardwareAddr(append([]byte(nil), b[8:14]...))
}
