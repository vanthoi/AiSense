package diag

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"aisense/internal/trace"
)

const acct = "/proc/sys/net/netfilter/nf_conntrack_acct"

type Neighbor struct {
	IP     string   `json:"dst"`
	Device string   `json:"dev"`
	MAC    string   `json:"lladdr"`
	State  []string `json:"state"`
}

type Route struct {
	To      string `json:"dst"`
	Gateway string `json:"gateway"`
	Device  string `json:"dev"`
	Table   string `json:"table"`
	Proto   string `json:"protocol"`
	Metric  int    `json:"metric"`
	Type    string `json:"type"`
}

func ipJSON(ctx context.Context, into any, args ...string) error {
	ctx, end := context.WithTimeout(ctx, 5*time.Second)
	defer end()
	b, err := exec.CommandContext(ctx, "ip", append([]string{"-j"}, args...)...).Output()
	if err != nil {
		return err
	}
	return json.Unmarshal(b, into)
}

// Neighbors are the ARP and NDP tables.
func Neighbors(ctx context.Context) ([]Neighbor, error) {
	var l []Neighbor
	err := ipJSON(ctx, &l, "neigh", "show")
	out := []Neighbor{}
	for _, n := range l {
		if n.MAC != "" {
			out = append(out, n)
		}
	}
	return out, err
}

// Unlearn drops what the tables hold about one hardware address, on every
// device. What is really there is learned again with its next packet.
func Unlearn(ctx context.Context, mac string) error {
	l, err := Neighbors(ctx)
	if err != nil {
		return err
	}
	for _, n := range l {
		if strings.EqualFold(n.MAC, mac) {
			if out, err := exec.CommandContext(ctx, "ip", "neigh", "del", n.IP, "dev", n.Device).CombinedOutput(); err != nil {
				return fmt.Errorf("ip neigh del: %s", strings.TrimSpace(string(out)))
			}
		}
	}
	return nil
}

// Routes are all tables but the kernel's own entries for its addresses.
func Routes(ctx context.Context) ([]Route, error) {
	out := []Route{}
	for _, family := range []string{"-4", "-6"} {
		var l []Route
		if err := ipJSON(ctx, &l, family, "route", "show", "table", "all"); err != nil {
			return out, err
		}
		for _, r := range l {
			if r.Table != "local" && r.Type != "multicast" && r.Type != "broadcast" && r.To != "fe80::/64" {
				out = append(out, r)
			}
		}
	}
	return out, nil
}

// State is one connection the firewall keeps track of.
type State struct {
	Proto string `json:"proto"`
	Src   string `json:"src"`
	Dst   string `json:"dst"`
	// NAT is the address the other side sees, or the one a forward leads to.
	NAT   string `json:"nat,omitempty"`
	State string `json:"state,omitempty"`
	Bytes uint64 `json:"bytes"`
}

type States struct {
	Total int     `json:"total"`
	List  []State `json:"list"` // the busiest ones
}

var tcpStates = []string{"", "SYN sent", "SYN received", "established", "FIN wait", "close wait", "last ACK", "time wait", "closed", "SYN sent"}

var protoNames = map[byte]string{1: "icmp", 6: "tcp", 17: "udp", 58: "icmpv6", 132: "sctp", 47: "gre", 50: "esp", 2: "igmp"}

// attrs splits netlink attributes.
func attrs(b []byte) map[uint16][]byte {
	m := map[uint16][]byte{}
	for len(b) >= 4 {
		n := int(binary.NativeEndian.Uint16(b))
		if n < 4 || n > len(b) {
			break
		}
		m[binary.NativeEndian.Uint16(b[2:])&0x3fff] = b[4:n]
		b = b[min((n+3)&^3, len(b)):]
	}
	return m
}

type tuple struct {
	src, dst     netip.Addr
	sport, dport uint16
	proto        byte
}

func parseTuple(b []byte) (t tuple) {
	a := attrs(b)
	ip, p := attrs(a[1]), attrs(a[2])
	for _, k := range []uint16{1, 3} {
		if x, ok := netip.AddrFromSlice(ip[k]); ok {
			t.src = x
		}
		if x, ok := netip.AddrFromSlice(ip[k+1]); ok {
			t.dst = x
		}
	}
	if len(p[1]) > 0 {
		t.proto = p[1][0]
	}
	if len(p[2]) == 2 && len(p[3]) == 2 {
		t.sport, t.dport = binary.BigEndian.Uint16(p[2]), binary.BigEndian.Uint16(p[3])
	}
	return t
}

func address(a netip.Addr, port uint16) string {
	if port == 0 {
		return a.String()
	}
	return netip.AddrPortFrom(a, port).String()
}

// parseState reads one entry, without its netfilter header.
func parseState(b []byte) (State, bool) {
	a := attrs(b)
	orig, reply := parseTuple(a[1]), parseTuple(a[2])
	if !orig.src.IsValid() || !orig.dst.IsValid() {
		return State{}, false
	}
	s := State{Proto: protoNames[orig.proto], Src: address(orig.src, orig.sport), Dst: address(orig.dst, orig.dport)}
	switch {
	case reply.dst != orig.src: // source NAT
		s.NAT = address(reply.dst, reply.dport)
	case reply.src != orig.dst: // destination NAT
		s.NAT = address(reply.src, reply.sport)
	}
	if t := attrs(attrs(a[4])[1])[1]; len(t) == 1 && int(t[0]) < len(tcpStates) {
		s.State = tcpStates[t[0]]
	}
	for _, k := range []uint16{9, 10} {
		if c := attrs(a[k])[2]; len(c) == 8 {
			s.Bytes += binary.BigEndian.Uint64(c)
		}
	}
	return s, true
}

// Connections reads the connection table. filter, if given, is an address that
// one side must have.
func Connections(filter string, limit int) (States, error) {
	out := States{List: []State{}}
	var only netip.Addr
	if filter != "" {
		a, err := netip.ParseAddr(filter)
		if err != nil {
			return out, errors.New("filter by an IP address")
		}
		only = a
	}
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_NETFILTER)
	if err != nil {
		return out, err
	}
	defer unix.Close(fd)
	unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 3})
	err = dump(fd, func(m []byte) {
		a := attrs(m[4:])
		s, ok := parseState(m[4:])
		if !ok || only.IsValid() && !has(a, only) {
			return
		}
		out.Total++
		if len(out.List) < 200000 {
			out.List = append(out.List, s)
		}
	})
	sort.SliceStable(out.List, func(i, j int) bool { return out.List[i].Bytes > out.List[j].Bytes })
	out.List = out.List[:min(len(out.List), limit)]
	return out, err
}

var errTable = errors.New("the kernel does not give out its connection table")

func has(a map[uint16][]byte, ip netip.Addr) bool {
	o, r := parseTuple(a[1]), parseTuple(a[2])
	return o.src == ip || o.dst == ip || r.src == ip || r.dst == ip
}

// Count turns on the byte counters of connections made from now on.
func Count() {
	if err := os.WriteFile(acct, []byte("1\n"), 0o644); err != nil {
		trace.Detail("connections are not counted: %v", err)
	}
}
