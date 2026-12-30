package wg

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"golang.org/x/sys/unix"
)

// A small generic netlink client: just what WireGuard needs.
type conn struct {
	fd     int
	family uint16
	seq    uint32
}

var order = binary.NativeEndian

func attr(typ uint16, v []byte) []byte {
	b := make([]byte, 4, 4+len(v)+3)
	order.PutUint16(b, uint16(4+len(v)))
	order.PutUint16(b[2:], typ)
	b = append(b, v...)
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

func nested(typ uint16, parts ...[]byte) []byte {
	var v []byte
	for _, p := range parts {
		v = append(v, p...)
	}
	return attr(typ|unix.NLA_F_NESTED, v)
}

func num16(v uint16) []byte { return order.AppendUint16(nil, v) }
func num32(v uint32) []byte { return order.AppendUint32(nil, v) }
func str(s string) []byte   { return append([]byte(s), 0) }

// each calls f for every attribute in b.
func each(b []byte, f func(typ uint16, v []byte)) {
	for len(b) >= 4 {
		n := int(order.Uint16(b))
		if n < 4 || n > len(b) {
			return
		}
		f(order.Uint16(b[2:])&^(unix.NLA_F_NESTED|unix.NLA_F_NET_BYTEORDER), b[4:n])
		b = b[min((n+3)&^3, len(b)):]
	}
}

func dial() (*conn, error) {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_GENERIC)
	if err != nil {
		return nil, err
	}
	c := &conn{fd: fd, family: unix.GENL_ID_CTRL}
	err = errors.Join(unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}),
		unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 5}))
	var id uint16
	if err == nil {
		err = c.do(0, unix.CTRL_CMD_GETFAMILY, attr(unix.CTRL_ATTR_FAMILY_NAME, str(unix.WG_GENL_NAME)), func(typ uint16, v []byte) {
			if typ == unix.CTRL_ATTR_FAMILY_ID && len(v) >= 2 {
				id = order.Uint16(v)
			}
		})
	}
	if err == nil && id == 0 {
		err = unix.ENOENT
	}
	if err != nil {
		c.close()
		return nil, fmt.Errorf("the kernel has no WireGuard: %w", err)
	}
	c.family = id
	return c, nil
}

func (c *conn) close() { unix.Close(c.fd) }

// do sends one request and passes the attributes of all answers to f.
func (c *conn) do(flags uint16, cmd byte, attrs []byte, f func(typ uint16, v []byte)) error {
	c.seq++
	m := make([]byte, 20, 20+len(attrs))
	order.PutUint32(m, uint32(20+len(attrs)))
	order.PutUint16(m[4:], c.family)
	order.PutUint16(m[6:], unix.NLM_F_REQUEST|unix.NLM_F_ACK|flags)
	order.PutUint32(m[8:], c.seq)
	m[16], m[17] = cmd, 1
	if err := unix.Sendto(c.fd, append(m, attrs...), 0, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); err != nil {
		return err
	}
	buf := make([]byte, 1<<17)
	for {
		n, _, err := unix.Recvfrom(c.fd, buf, 0)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		for b := buf[:n]; len(b) >= 16; {
			size := int(order.Uint32(b))
			if size < 16 || size > len(b) {
				return errors.New("unexpected answer from the kernel")
			}
			typ, seq, body := order.Uint16(b[4:]), order.Uint32(b[8:]), b[16:size]
			b = b[min((size+3)&^3, len(b)):]
			if seq != c.seq {
				continue
			}
			switch {
			case typ == unix.NLMSG_ERROR || typ == unix.NLMSG_DONE:
				if len(body) >= 4 {
					if e := int32(order.Uint32(body)); e < 0 {
						return unix.Errno(-e)
					}
				}
				return nil
			case f != nil && len(body) >= 4:
				each(body[4:], f)
			}
		}
	}
}

func (c *conn) peers(name string) (map[string]Status, error) {
	out := map[string]Status{}
	err := c.do(unix.NLM_F_DUMP, unix.WG_CMD_GET_DEVICE, attr(unix.WGDEVICE_A_IFNAME, str(name)), func(typ uint16, v []byte) {
		if typ != unix.WGDEVICE_A_PEERS {
			return
		}
		each(v, func(_ uint16, v []byte) {
			key, s := "", Status{}
			each(v, func(typ uint16, v []byte) {
				switch typ {
				case unix.WGPEER_A_PUBLIC_KEY:
					key = base64.StdEncoding.EncodeToString(v)
				case unix.WGPEER_A_ENDPOINT:
					s.Endpoint = endpoint(v)
				case unix.WGPEER_A_LAST_HANDSHAKE_TIME:
					if len(v) >= 16 && order.Uint64(v) != 0 {
						s.Handshake = time.Unix(int64(order.Uint64(v)), int64(order.Uint64(v[8:])))
					}
				case unix.WGPEER_A_RX_BYTES:
					s.Received = order.Uint64(v)
				case unix.WGPEER_A_TX_BYTES:
					s.Sent = order.Uint64(v)
				case unix.WGPEER_A_ALLOWEDIPS:
					each(v, func(_ uint16, v []byte) {
						var a netip.Addr
						bits := 0
						each(v, func(typ uint16, v []byte) {
							switch typ {
							case unix.WGALLOWEDIP_A_IPADDR:
								a, _ = netip.AddrFromSlice(v)
							case unix.WGALLOWEDIP_A_CIDR_MASK:
								bits = int(v[0])
							}
						})
						s.ips = append(s.ips, netip.PrefixFrom(a, bits))
					})
				}
			})
			// A long list of addresses continues in the next message.
			if o, ok := out[key]; ok {
				o.ips = append(o.ips, s.ips...)
				s = o
			}
			out[key] = s
		})
	})
	return out, err
}

func endpoint(v []byte) string {
	if len(v) < 16 {
		return ""
	}
	port := binary.BigEndian.Uint16(v[2:])
	switch order.Uint16(v) {
	case unix.AF_INET:
		return netip.AddrPortFrom(netip.AddrFrom4([4]byte(v[4:8])), port).String()
	case unix.AF_INET6:
		if len(v) >= 24 {
			return netip.AddrPortFrom(netip.AddrFrom16([16]byte(v[8:24])).Unmap(), port).String()
		}
	}
	return ""
}

// configure sets the key, the port and the peers, one message per peer so that
// none gets too long.
func (c *conn) configure(d *Device, have map[string]Status) error {
	name := attr(unix.WGDEVICE_A_IFNAME, str(d.Name))
	key, err := decode(d.PrivateKey)
	if err != nil {
		return err
	}
	set := func(parts ...[]byte) error {
		m := append([]byte{}, name...)
		for _, p := range parts {
			m = append(m, p...)
		}
		return c.do(0, unix.WG_CMD_SET_DEVICE, m, nil)
	}
	if err := set(attr(unix.WGDEVICE_A_PRIVATE_KEY, key), attr(unix.WGDEVICE_A_LISTEN_PORT, num16(uint16(d.Port)))); err != nil {
		return fmt.Errorf("WireGuard on port %d: %w", d.Port, err)
	}
	peer := func(parts ...[]byte) error {
		return set(nested(unix.WGDEVICE_A_PEERS, nested(0, parts...)))
	}
	want := map[string]bool{}
	for _, p := range d.Peers {
		want[p.PublicKey] = true
	}
	for k := range have {
		if b, err := decode(k); err == nil && !want[k] {
			if err := peer(attr(unix.WGPEER_A_PUBLIC_KEY, b), attr(unix.WGPEER_A_FLAGS, num32(unix.WGPEER_F_REMOVE_ME))); err != nil {
				return err
			}
		}
	}
	for _, p := range d.Peers {
		pub, e1 := decode(p.PublicKey)
		shared, e2 := make([]byte, keySize), error(nil) // zero: none
		if p.SharedKey != "" {
			shared, e2 = decode(p.SharedKey)
		}
		if err := errors.Join(e1, e2); err != nil {
			return err
		}
		parts := [][]byte{attr(unix.WGPEER_A_PUBLIC_KEY, pub), attr(unix.WGPEER_A_PRESHARED_KEY, shared)}
		if p.Host != "" { // keeps the way through the routers in between open
			parts = append(parts, attr(unix.WGPEER_A_PERSISTENT_KEEPALIVE_INTERVAL, num16(25)))
		} else {
			parts = append(parts, attr(unix.WGPEER_A_PERSISTENT_KEEPALIVE_INTERVAL, num16(0)))
		}
		if !sameNets(have[p.PublicKey].ips, p.Nets) {
			var l [][]byte
			for _, n := range p.Nets {
				fam := uint16(unix.AF_INET)
				if n.Addr().Is6() {
					fam = unix.AF_INET6
				}
				l = append(l, nested(0, attr(unix.WGALLOWEDIP_A_FAMILY, num16(fam)), attr(unix.WGALLOWEDIP_A_IPADDR, n.Addr().AsSlice()), attr(unix.WGALLOWEDIP_A_CIDR_MASK, []byte{byte(n.Bits())})))
			}
			parts = append(parts, attr(unix.WGPEER_A_FLAGS, num32(unix.WGPEER_F_REPLACE_ALLOWEDIPS)), nested(unix.WGPEER_A_ALLOWEDIPS, l...))
		}
		if err := peer(parts...); err != nil {
			return err
		}
	}
	return nil
}
