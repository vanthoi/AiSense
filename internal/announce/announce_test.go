package announce

import (
	"encoding/binary"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func record(owner string, kind int, data []byte) []byte {
	q := question(owner)
	b := append([]byte{}, q[12:len(q)-4]...)
	b = binary.BigEndian.AppendUint16(b, uint16(kind))
	b = append(b, 0, 1, 0, 0, 0, 120)
	b = binary.BigEndian.AppendUint16(b, uint16(len(data)))
	return append(b, data...)
}

func answer(records ...[]byte) []byte {
	b := []byte{0, 0, 0x84, 0, 0, 0, 0, byte(len(records)), 0, 0, 0, 0}
	for _, r := range records {
		b = append(b, r...)
	}
	return b
}

func TestNames(t *testing.T) {
	target := func(name string) []byte { q := question(name); return q[12 : len(q)-4] }
	txt := func(s ...string) (b []byte) {
		for _, x := range s {
			b = append(append(b, byte(len(x))), x...)
		}
		return
	}
	for _, c := range []struct {
		msg  []byte
		want string
	}{
		{answer(record("_airplay._tcp.local", typePTR, target("TV K\u00fcche._airplay._tcp.local"))), "TV K\u00fcche"},
		{answer(record("_googlecast._tcp.local", typePTR, target("BRAVIA-1a2b._googlecast._tcp.local")), record("BRAVIA-1a2b._googlecast._tcp.local", typeTXT, txt("md=BRAVIA 4K", "fn=Caf\u00e9"))), "Caf\u00e9"},
		{answer(record("BRAVIA-1a2b._googlecast._tcp.local", typeTXT, txt("md=BRAVIA 4K"))), "BRAVIA 4K"},
		{answer(record("1.0.0.127.in-addr.arpa", typePTR, target("Android-3.local"))), "Android-3"},
		{answer(record("1.0.0.127.in-addr.arpa", typePTR, target("Android-3.local")), record("_airplay._tcp.local", typePTR, target("Living room._airplay._tcp.local"))), "Living room"},
		{answer(record("_airplay._tcp.local", typePTR, target("bad\x07name._airplay._tcp.local"))), ""},
	} {
		s, err := net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			b := make([]byte, 512)
			if _, from, err := s.ReadFrom(b); err == nil {
				s.WriteTo(c.msg, from)
			}
		}()
		if got := ask(s.LocalAddr().String()); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
		s.Close()
	}
	// Damaged answers, a name pointing at itself among them, must not hang.
	full := answer(record("_airplay._tcp.local", typePTR, target("x._airplay._tcp.local")))
	for n := range full {
		read(full[:n], map[int]string{})
	}
	read([]byte{0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0xc0, 12, 0, 12, 0, 1}, map[int]string{})

	// Only machines that sent no name are asked, and what is learnt is kept.
	dir := t.TempDir()
	leases := filepath.Join(dir, "leases")
	os.WriteFile(leases, []byte("0 aa:bb:cc:00:00:01 127.0.0.1 has-a-name *\n"), 0600)
	s := Open(filepath.Join(dir, "names"), leases)
	s.round(t.Context(), time.Now())
	if len(s.next) != 0 {
		t.Error("asked a machine that has a name")
	}
}

func TestImport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "names")
	s := Open(path, "")
	s.names["aa:bb:cc:00:00:01"] = "newer"
	s.Import(map[string]string{"aa:bb:cc:00:00:01": "older", "aa:bb:cc:00:00:02": "Living room", "aa:bb:cc:00:00:03": "bad\x07"})
	got := Open(path, "").Names()
	if len(got) != 2 || got["aa:bb:cc:00:00:01"] != "newer" || got["aa:bb:cc:00:00:02"] != "Living room" {
		t.Error(got)
	}
}
