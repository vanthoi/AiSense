package wg

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"aisense/internal/trace"
)

func sameNets(a, b []netip.Prefix) bool {
	if len(a) != len(b) {
		return false
	}
	for _, p := range b {
		if !slices.Contains(a, p) {
			return false
		}
	}
	return true
}

// routeProto marks the routes that belong to AiSense.
const routeProto = "77"

// routeMetric lets a network that is really attached here win.
const routeMetric = "2000"

// routes sends d.Routes through the device and removes old ones.
func routes(d *Device) error {
	out, err := exec.Command("ip", "-4", "-j", "route", "show", "dev", d.Name, "protocol", routeProto).Output()
	if err != nil {
		return fmt.Errorf("ip route show dev %s: %w", d.Name, err)
	}
	var have []struct{ Dst, Prefsrc string }
	if len(strings.TrimSpace(string(out))) > 0 {
		if err := json.Unmarshal(out, &have); err != nil {
			return err
		}
	}
	src := ""
	if d.Source.IsValid() {
		src = d.Source.String()
	}
	want := map[string]bool{}
	for _, r := range d.Routes {
		want[r.String()] = true
	}
	for _, h := range have {
		n := h.Dst
		if !strings.Contains(n, "/") {
			n += "/32"
		}
		if want[n] && h.Prefsrc == src {
			delete(want, n)
		} else if !want[n] {
			if err := ip("route", "del", n, "dev", d.Name, "protocol", routeProto); err != nil {
				return err
			}
		}
	}
	for _, r := range d.Routes {
		if !want[r.String()] {
			continue
		}
		a := []string{"route", "replace", r.String(), "dev", d.Name, "protocol", routeProto, "metric", routeMetric}
		if src != "" {
			a = append(a, "src", src)
		}
		if err := ip(a...); err != nil {
			return err
		}
	}
	return nil
}

// Where the peers were last looked for, by public key.
var asked = struct {
	sync.Mutex
	host map[string]string
}{host: map[string]string{}}

// lost is how long after the last handshake a peer that is used every 25
// seconds must be somewhere else: keys are renewed every 2 minutes.
const lost = 3 * time.Minute

// locate tells the kernel where the peers with a name are. A name is looked up
// again only while its peer does not answer, for example because its address
// changed; a working connection is left alone.
func (c *conn) locate(d *Device, have map[string]Status) error {
	type found struct {
		p Peer
		a netip.AddrPort
	}
	ch, n := make(chan found), 0
	asked.Lock()
	defer asked.Unlock()
	for _, p := range d.Peers {
		if p.Host == "" {
			delete(asked.host, p.PublicKey)
			continue
		}
		at := fmt.Sprintf("%s %d", p.Host, p.Port)
		st, known := have[p.PublicKey]
		was, again := asked.host[p.PublicKey]
		if known && time.Since(st.Handshake) < lost && (!again || was == at) {
			asked.host[p.PublicKey] = at
			continue
		}
		asked.host[p.PublicKey] = at
		n++
		go func() { ch <- found{p, resolve(p.Host, p.Port)} }()
	}
	var err error
	for range n {
		f := <-ch
		if !f.a.IsValid() {
			trace.Detail("VPN: the address of %s is not known now, trying again", f.p.Host)
			continue
		}
		if have[f.p.PublicKey].Endpoint == f.a.String() || err != nil {
			continue
		}
		pub, e := decode(f.p.PublicKey)
		if e == nil {
			e = c.do(0, unix.WG_CMD_SET_DEVICE, append(attr(unix.WGDEVICE_A_IFNAME, str(d.Name)),
				nested(unix.WGDEVICE_A_PEERS, nested(0, attr(unix.WGPEER_A_PUBLIC_KEY, pub), attr(unix.WGPEER_A_FLAGS, num32(unix.WGPEER_F_UPDATE_ONLY)), attr(unix.WGPEER_A_ENDPOINT, sockaddr(f.a))))...), nil)
		}
		if err = e; err == nil {
			trace.Detail("VPN: %s is at %s", f.p.Host, f.a)
		}
	}
	return err
}

func resolve(host string, port int) (r netip.AddrPort) {
	a, err := netip.ParseAddr(host)
	if err != nil {
		ctx, end := context.WithTimeout(context.Background(), 2*time.Second)
		defer end()
		l, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil || len(l) == 0 {
			return
		}
		a = l[0]
		for _, x := range l { // more lines have it
			if x.Unmap().Is4() {
				a = x
				break
			}
		}
	}
	return netip.AddrPortFrom(a.Unmap(), uint16(port))
}

func sockaddr(a netip.AddrPort) []byte {
	b := order.AppendUint16(nil, unix.AF_INET)
	if a.Addr().Is6() {
		b = order.AppendUint16(nil, unix.AF_INET6)
	}
	b = binary.BigEndian.AppendUint16(b, a.Port())
	if a.Addr().Is6() {
		b = append(b, 0, 0, 0, 0) // flow
		b = append(b, a.Addr().AsSlice()...)
		return append(b, 0, 0, 0, 0) // scope
	}
	b = append(b, a.Addr().AsSlice()...)
	return append(b, make([]byte, 8)...)
}
