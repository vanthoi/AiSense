package diag

import (
	"errors"
	"net"

	"golang.org/x/sys/unix"
)

// magic is the packet a sleeping network card waits for: six times 0xff and its
// address sixteen times.
func magic(mac net.HardwareAddr) []byte {
	b := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	for range 16 {
		b = append(b, mac...)
	}
	return b
}

// Wake calls out on card dev for the machine with this address.
func Wake(dev, address string) error {
	mac, err := net.ParseMAC(address)
	if err != nil || len(mac) != 6 {
		return errors.New("enter a MAC address")
	}
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, unix.IPPROTO_UDP)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err := errors.Join(unix.SetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_BROADCAST, 1), unix.BindToDevice(fd, dev)); err != nil {
		return err
	}
	return unix.Sendto(fd, magic(mac), 0, &unix.SockaddrInet4{Port: 9, Addr: [4]byte{255, 255, 255, 255}})
}
