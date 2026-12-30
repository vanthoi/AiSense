package gateway

import (
	"context"
	"encoding/binary"
	"errors"

	"golang.org/x/sys/unix"

	"aisense/internal/compile"
)

// forget deletes the open connections with a mark, so that their next packet
// finds a new way instead of following the old one for minutes.
func forget(six bool, mark uint32) error {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_NETFILTER)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err := unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 5}); err != nil {
		return err
	}
	const (
		deleteConn = 1<<8 | 2 // NFNL_SUBSYS_CTNETLINK, IPCTNL_MSG_CT_DELETE
		attrMark   = 8        // CTA_MARK
		attrMask   = 21       // CTA_MARK_MASK
	)
	family := byte(unix.AF_INET)
	if six {
		family = unix.AF_INET6
	}
	o := binary.NativeEndian
	m := make([]byte, 16, 36)
	o.PutUint16(m[4:], deleteConn)
	o.PutUint16(m[6:], unix.NLM_F_REQUEST|unix.NLM_F_ACK)
	m = append(m, family, 1, 0, 0) // version 1: only this family
	for _, a := range [][2]uint32{{attrMark, mark}, {attrMask, compile.MarkMask}} {
		m = o.AppendUint16(m, 8)
		m = o.AppendUint16(m, uint16(a[0]))
		m = binary.BigEndian.AppendUint32(m, a[1])
	}
	o.PutUint32(m, uint32(len(m)))
	if err := unix.Sendto(fd, m, 0, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); err != nil {
		return err
	}
	b := make([]byte, 4096)
	n, _, err := unix.Recvfrom(fd, b, 0)
	if err != nil {
		return err
	}
	if n < 20 || o.Uint16(b[4:]) != unix.NLMSG_ERROR {
		return errors.New("unexpected answer from the kernel")
	}
	if e := int32(o.Uint32(b[16:])); e != 0 {
		return unix.Errno(-e)
	}
	return nil
}

// watch sends to changed whenever a device, address, route or rule changes.
func watch(ctx context.Context, changed chan<- struct{}) error {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_ROUTE)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	const groups = unix.RTMGRP_LINK | unix.RTMGRP_IPV4_IFADDR | unix.RTMGRP_IPV6_IFADDR | unix.RTMGRP_IPV4_ROUTE | unix.RTMGRP_IPV6_ROUTE | unix.RTMGRP_IPV4_RULE
	if err := errors.Join(unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK, Groups: groups}),
		unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 1})); err != nil {
		return err
	}
	b := make([]byte, 1<<16)
	for ctx.Err() == nil {
		_, _, err := unix.Recvfrom(fd, b, 0)
		if err == unix.EAGAIN || err == unix.EINTR {
			continue
		}
		if err != nil && err != unix.ENOBUFS { // that one means: too much changed at once
			return err
		}
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	return nil
}
