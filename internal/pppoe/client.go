package pppoe

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// ioctls from linux/ppp-ioctl.h.
const (
	pppiocgchan   = 0x80047437
	pppiocattchan = 0x40047438
	pppiocconnect = 0x4004743a
	pppiocnewunit = 0xc004743e
)

func ioctl(fd int, req uintptr, v *int32) error {
	if _, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), req, uintptr(unsafe.Pointer(v))); e != 0 {
		return e
	}
	return nil
}

// Run keeps the connection up until ctx ends.
func Run(ctx context.Context, cfg Config) {
	last, wait := "", cfg.Retry
	if wait <= 0 {
		wait = 5
	}
	waiting := cfg.Idle > 0
	for ctx.Err() == nil {
		if waiting {
			if err := await(ctx, cfg); err != nil && ctx.Err() == nil {
				cfg.warnf("PPPoE: %v. Connecting without waiting for traffic.", err)
			}
			waiting = false
		}
		run, end := ctx, func() {}
		if t := cfg.Reset.Next(time.Now()); !t.IsZero() {
			run, end = context.WithDeadline(ctx, t)
		}
		err := connect(run, cfg)
		planned := run.Err() != nil
		end()
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, errIdle) {
			cfg.logf("PPPoE: nothing was sent for %d seconds, hung up", cfg.Idle)
			waiting, last = true, ""
			continue
		}
		if planned {
			cfg.logf("PPPoE: connecting again, as scheduled")
			last = ""
			select { // the server needs a moment to free the account
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
			continue
		}
		if m := err.Error(); m != last { // an unreachable server must not flood the journal
			cfg.warnf("PPPoE: %s. Retrying every %d seconds.", m, wait)
			last = m
		}
		if errors.Is(err, errWasOnline) {
			last = ""
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Duration(wait) * time.Second):
		}
	}
}

var errWasOnline = errors.New("connection lost")

// poll waits up to 200 ms and returns the fds that are readable.
func poll(fds ...int) (map[int]bool, error) {
	p := make([]unix.PollFd, len(fds))
	for i, f := range fds {
		p[i] = unix.PollFd{Fd: int32(f), Events: unix.POLLIN}
	}
	if _, err := unix.Poll(p, 200); err != nil && err != unix.EINTR {
		return nil, err
	}
	out := map[int]bool{}
	for _, x := range p {
		if x.Revents&unix.POLLIN != 0 {
			out[int(x.Fd)] = true
		} else if x.Revents&(unix.POLLERR|unix.POLLHUP|unix.POLLNVAL) != 0 {
			return nil, errors.New("the network card or PPPoE session closed")
		}
	}
	return out, nil
}

func connect(ctx context.Context, cfg Config) error {
	ifi, err := net.InterfaceByName(cfg.Device)
	if err != nil {
		return fmt.Errorf("card %s not found", cfg.Device)
	}
	const etherDisc = 0x6388 // 0x8863 in network byte order
	disc, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, etherDisc)
	if err != nil {
		return err
	}
	defer unix.Close(disc)
	if err := unix.Bind(disc, &unix.SockaddrLinklayer{Protocol: etherDisc, Ifindex: ifi.Index}); err != nil {
		return err
	}
	if closeLeftover(disc, cfg.Memory) {
		time.Sleep(time.Second) // the server needs a moment to free the account
	}
	cfg.detail("PPPoE: looking for a server on %s", cfg.Device)
	peer, sid, payload, err := discover(ctx, disc, ifi, cfg)
	if err != nil {
		return err
	}
	cfg.detail("PPPoE: session %d with %s, largest packet %d", sid, net.HardwareAddr(peer), payload)
	if cfg.ForceMTU {
		cfg.forced = cfg.MTU
	}
	if cfg.MTU > payload && !cfg.ForceMTU {
		cfg.logf("PPPoE: the server does not support MTU %d, using %d", cfg.MTU, payload)
	}
	cfg.MTU = min(cfg.MTU, payload)
	defer unix.Write(disc, buildDiscovery(peer, ifi.HardwareAddr, padt, sid, nil))

	sock, err := unix.Socket(unix.AF_PPPOX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("the kernel does not support PPPoE: %w", err)
	}
	defer unix.Close(sock)
	if err := unix.Connect(sock, &unix.SockaddrPPPoE{SID: sid, Remote: peer, Dev: cfg.Device}); err != nil {
		return fmt.Errorf("opening the PPPoE session: %w", err)
	}
	var channel int32
	if err := ioctl(sock, pppiocgchan, &channel); err != nil {
		return fmt.Errorf("PPPIOCGCHAN: %w", err)
	}
	ch, err := openPPP()
	if err != nil {
		return err
	}
	defer unix.Close(ch)
	if err := ioctl(ch, pppiocattchan, &channel); err != nil {
		return fmt.Errorf("PPPIOCATTCHAN: %w", err)
	}

	unit := -1
	defer func() {
		if unit >= 0 {
			unix.Close(unit) // the kernel removes the network device with it
		}
	}()
	var s *session
	send := func(c control) { unix.Write(ch, c.bytes()) } // lost packets are retransmitted
	createUnit := func() error {
		fd, err := openPPP()
		if err != nil {
			return err
		}
		unit = fd
		n := int32(-1)
		if err := ioctl(fd, pppiocnewunit, &n); err != nil {
			return fmt.Errorf("creating the PPP device: %w", err)
		}
		if err := ioctl(ch, pppiocconnect, &n); err != nil {
			return fmt.Errorf("PPPIOCCONNECT: %w", err)
		}
		return ip("link", "set", "ppp"+strconv.Itoa(int(n)), "name", cfg.Name)
	}
	up := func(local, remote netip.Addr) error {
		addr := []string{"addr", "add", local.String(), "dev", cfg.Name}
		if remote.IsValid() && !remote.IsUnspecified() {
			addr = []string{"addr", "add", local.String(), "peer", remote.String(), "dev", cfg.Name}
		}
		// "static" because systemd-networkd removes other routes when it reloads.
		route := cfg.route()
		for _, a := range [][]string{{"link", "set", cfg.Name, "mtu", strconv.Itoa(s.mtu()), "up"}, addr, route} {
			if err := ip(a...); err != nil {
				return err
			}
		}
		cfg.logf("PPPoE connected: IP %s, server %s, MTU %d", local, remote, s.mtu())
		leftover{peer, ifi.HardwareAddr, sid}.save(cfg.Memory)
		// DNS for this machine only; a failure does not affect LAN clients.
		if len(cfg.DNS) > 0 {
			if err := command("resolvectl", append([]string{"dns", cfg.Name}, cfg.DNS...)...); err != nil {
				cfg.warnf("%v", err)
			} else if err := command("resolvectl", "default-route", cfg.Name, "yes"); err != nil {
				cfg.warnf("%v", err)
			}
		}
		return nil
	}
	s = newSession(cfg, send, createUnit, up)
	if cfg.IPv6 {
		s.v6 = newIPv6CP(cfg, interfaceID(ifi.HardwareAddr), send, func(local netip.Addr) error {
			cfg.logf("PPPoE: IPv6 is ready, asking for addresses")
			return ip("-6", "addr", "replace", local.String()+"/64", "dev", cfg.Name)
		})
	}
	s.start(time.Now())
	buf := make([]byte, 2048)
	var online time.Time
	for {
		if ctx.Err() != nil {
			send(control{protoLCP, termReq, s.lcp.id + 1, nil})
			return ctx.Err()
		}
		if s.online && online.IsZero() {
			online = time.Now()
		}
		// The kernel has no useful answer before the first packet was sent.
		if cfg.Idle > 0 && s.online && min(silent(unit), time.Since(online)) >= time.Duration(cfg.Idle)*time.Second {
			send(control{protoLCP, termReq, s.lcp.id + 1, nil})
			return errIdle
		}
		err := pump(s, disc, ch, unit, peer, sid, buf)
		if err != nil {
			if s.online {
				return fmt.Errorf("%w: %w", errWasOnline, err)
			}
			return err
		}
	}
}

func pump(s *session, disc, ch, unit int, peer []byte, sid uint16, buf []byte) error {
	fds := []int{disc, ch}
	if unit >= 0 {
		fds = append(fds, unit)
	}
	ready, err := poll(fds...)
	if err != nil {
		return err
	}
	if ready[disc] {
		if n, err := unix.Read(disc, buf); err == nil {
			if d, err := parseDiscovery(buf[:n]); err == nil && d.code == padt && d.sid == sid && bytes.Equal(d.src, peer) {
				return errors.New("the server closed the session (PADT)")
			}
		}
	}
	for _, fd := range fds[1:] {
		if !ready[fd] {
			continue
		}
		n, err := unix.Read(fd, buf)
		if err == unix.EAGAIN || err == unix.EINTR {
			continue
		}
		if err != nil {
			return fmt.Errorf("reading the PPP session: %w", err)
		}
		if n == 0 {
			return errors.New("the PPP session closed")
		}
		if err := s.recv(buf[:n], time.Now()); err != nil {
			return err
		}
	}
	return s.tick(time.Now())
}

func openPPP() (int, error) {
	fd, err := unix.Open("/dev/ppp", unix.O_RDWR|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return -1, fmt.Errorf("opening /dev/ppp: %w", err)
	}
	return fd, nil
}

const stdMTU = 1492 // a 1500-byte frame without the PPPoE and PPP headers

func discover(ctx context.Context, fd int, ifi *net.Interface, cfg Config) (peer []byte, sid uint16, payload int, err error) {
	service, mtu := cfg.Service, cfg.MTU
	uniq := make([]byte, 8)
	rand.Read(uniq)
	base := []tag{{tagService, []byte(service)}, {tagHostUniq, uniq}}
	if mtu > stdMTU {
		base = append(base, tag{tagMaxPayload, u16(mtu)})
	}
	broadcast := []byte{255, 255, 255, 255, 255, 255}
	dst, code, tags := broadcast, byte(padi), base
	buf := make([]byte, 2048)
	for try := 0; try < 5; try++ {
		if _, err := unix.Write(fd, buildDiscovery(dst, ifi.HardwareAddr, code, 0, tags)); err != nil {
			return nil, 0, 0, fmt.Errorf("sending the PPPoE search packet: %w", err)
		}
		for t := time.Now().Add(2 * time.Second); time.Now().Before(t); {
			if ctx.Err() != nil {
				return nil, 0, 0, ctx.Err()
			}
			ready, err := poll(fd)
			if err != nil {
				return nil, 0, 0, err
			}
			if !ready[fd] {
				continue
			}
			n, err := unix.Read(fd, buf)
			if err != nil {
				continue
			}
			d, err := parseDiscovery(buf[:n])
			if err != nil {
				continue
			}
			if u, ok := d.get(tagHostUniq); !ok || !bytes.Equal(u, uniq) {
				continue
			}
			for _, e := range []uint16{tagServiceErr, tagSystemErr, tagGenericErr} {
				if m, bad := d.get(e); bad {
					return nil, 0, 0, fmt.Errorf("the PPPoE server refused%s", reason(m))
				}
			}
			if code == padi && d.code == pado {
				ac, _ := d.get(tagAC)
				cfg.logf("PPPoE: found server %s%s", net.HardwareAddr(d.src), reason(ac))
				dst, code, tags, try = d.src, padr, base, 0
				for _, k := range []uint16{tagCookie, tagRelay} {
					if v, ok := d.get(k); ok {
						tags = append(tags[:len(tags):len(tags)], tag{k, v})
					}
				}
				break
			}
			if code == padr && d.code == pads && d.sid != 0 && bytes.Equal(d.src, dst) {
				// More than 1492 needs the server's agreement and a card that can carry it.
				payload = stdMTU
				if v, ok := d.get(tagMaxPayload); ok && len(v) == 2 {
					payload = max(stdMTU, min(mtu, int(be.Uint16(v)), ifi.MTU-8))
				}
				return dst, d.sid, payload, nil
			}
		}
	}
	if code == padi && service != "" {
		return nil, 0, 0, fmt.Errorf("no PPPoE server with service name %q on the WAN network. Try leaving the service name empty", service)
	}
	if code == padi {
		return nil, 0, 0, errors.New("no PPPoE server found on the WAN network")
	}
	return nil, 0, 0, errors.New("the PPPoE server did not open a session")
}

func ip(args ...string) error { return command("ip", args...) }

func command(name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, name, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, bytes.TrimSpace(out))
	}
	return nil
}
