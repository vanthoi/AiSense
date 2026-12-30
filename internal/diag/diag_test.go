package diag

import (
	"encoding/binary"
	"net/netip"
	"testing"
)

func attr(kind uint16, data ...[]byte) []byte {
	var d []byte
	for _, x := range data {
		d = append(d, x...)
	}
	b := make([]byte, 4, 4+len(d)+3)
	binary.NativeEndian.PutUint16(b, uint16(4+len(d)))
	binary.NativeEndian.PutUint16(b[2:], kind)
	b = append(b, d...)
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

func TestParseState(t *testing.T) {
	ip := func(s string) []byte { return netip.MustParseAddr(s).AsSlice() }
	port := func(p uint16) []byte { return binary.BigEndian.AppendUint16(nil, p) }
	tup := func(kind uint16, s, d string, sp, dp uint16) []byte {
		return attr(kind|0x8000, attr(1|0x8000, attr(1, ip(s)), attr(2, ip(d))), attr(2|0x8000, attr(1, []byte{6}), attr(2, port(sp)), attr(3, port(dp))))
	}
	b := append(tup(1, "192.168.1.5", "9.9.9.9", 40000, 443), tup(2, "9.9.9.9", "192.168.0.33", 443, 40000)...)
	b = append(b, attr(4, attr(1, attr(1, []byte{3})))...)
	b = append(b, attr(9, attr(2, binary.BigEndian.AppendUint64(nil, 1500)))...)
	s, ok := parseState(b)
	want := State{Proto: "tcp", Src: "192.168.1.5:40000", Dst: "9.9.9.9:443", NAT: "192.168.0.33:40000", State: "established", Bytes: 1500}
	if !ok || s != want {
		t.Error(ok, s)
	}
}

func TestDecode(t *testing.T) {
	f := make([]byte, 14+20+20)
	f[12] = 0x08
	f[14], f[14+9] = 0x45, 6
	copy(f[14+12:], []byte{192, 168, 1, 5, 9, 9, 9, 9})
	binary.BigEndian.PutUint16(f[34:], 40000)
	binary.BigEndian.PutUint16(f[36:], 443)
	f[34+13] = 2
	p := decode(f, true)
	if p.proto != "tcp" || p.dport != 443 || p.note != "SYN " || p.src.String() != "192.168.1.5" {
		t.Error(p)
	}
	host := netip.MustParseAddr("9.9.9.9")
	if !(Filter{Port: 443, Proto: "tcp"}).keeps(p, host) || (Filter{Port: 80}).keeps(p, host) || (Filter{Proto: "udp"}).keeps(p, netip.Addr{}) {
		t.Error("filter")
	}
	for n := range len(f) { // cut short anywhere, it must not fail
		decode(f[:n], true)
		decode(f[:n], false)
	}
}

func TestEchoMatch(t *testing.T) {
	e := &echo{id: 7, reply: 0, exceeded: 11, unreached: 3}
	req := []byte{8, 0, 0, 0, 0, 7, 0, 3}
	inner := append([]byte{0x45}, make([]byte, 19)...)
	over := append([]byte{11, 0, 0, 0, 0, 0, 0, 0}, append(inner, req...)...)
	if k, ok := e.match(over, 3); !ok || k != 11 {
		t.Error("time exceeded not matched")
	}
	if _, ok := e.match(over, 4); ok {
		t.Error("another request matched")
	}
	for n := range len(over) {
		e.match(over[:n], 3)
	}
	for _, bad := range []string{"", "a b", "x;y", "-" + string(make([]byte, 300))} {
		if checkName(bad) == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestMagic(t *testing.T) {
	b := magic([]byte{1, 2, 3, 4, 5, 6})
	if len(b) != 102 || b[5] != 0xff || b[6] != 1 || b[101] != 6 {
		t.Error(b)
	}
}

func TestParseStat(t *testing.T) {
	p, ok := parseStat("42 (a (b) c) S 1 1 1 0 -1 0 0 0 0 0 250 50 0 0 20 0 1 0 100 1000 3 0", 4096)
	if !ok || p.PID != 42 || p.Name != "a (b) c" || p.Memory != 3*4096 || p.CPU != 3 {
		t.Error(p, ok)
	}
}

func TestRates(t *testing.T) {
	ip := netip.MustParseAddr
	lan := netip.MustParsePrefix("192.168.1.0/24")
	before := map[string]flow{"a": {ip("192.168.1.5"), ip("9.9.9.9"), 100, 1000}}
	now := map[string]flow{
		"a": {ip("192.168.1.5"), ip("9.9.9.9"), 300, 5000},
		"b": {ip("8.8.4.4"), ip("192.168.1.6"), 40, 60}, // came in by a port forward
	}
	got := rates(before, now, 2, lan.Contains)
	want := []Host{{"192.168.1.5", 2000, 100}, {"192.168.1.6", 20, 30}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Error(got)
	}
}
