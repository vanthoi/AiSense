package activity

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func packet(v6 bool, port uint16, name string) []byte {
	var p []byte
	if v6 {
		p = make([]byte, 40)
		p[0], p[6] = 0x60, 17
	} else {
		p = make([]byte, 20)
		p[0], p[9] = 0x45, 17
	}
	u := make([]byte, 8)
	binary.BigEndian.PutUint16(u[2:], port)
	d := []byte{0, 1, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, l := range strings.Split(name, ".") {
		d = append(append(d, byte(len(l))), l...)
	}
	return append(append(p, u...), append(d, 0, 0, 1, 0, 1)...)
}

func TestCount(t *testing.T) {
	if got := question(packet(false, 53, "rr3.googlevideo.com")); got != "rr3.googlevideo.com" {
		t.Fatal(got)
	}
	if got := question(packet(true, 53, "a.<b>.com")); got != "" {
		t.Fatal(got)
	}
	for in, want := range map[string]string{"rr3.googlevideo.com": "YouTube", "www.vnexpress.net": "vnexpress.net", "a.shop.com.vn": "shop.com.vn", "printer.lan": "", "nas": ""} {
		if got := Site(in); got != want {
			t.Error(in, got)
		}
	}
	file := filepath.Join(t.TempDir(), "a.json")
	s := Open(file)
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	s.add("m", "youtube.com", now) // off: not counted
	if len(s.Report(7, now, "")) != 0 {
		t.Fatal("counted while off")
	}
	if err := s.Set(true, 2, now); err != nil {
		t.Fatal(err)
	}
	s.add("m", "youtube.com", now.AddDate(0, 0, -5))
	s.add("m", "youtube.com", now)
	s.add("m", "i.ytimg.com", now.Add(time.Second)) // the same visit
	s.add("m", "vnexpress.net", now.Add(time.Second))
	s.add("m", "youtube.com", now.Add(2*time.Minute))
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	r := Open(file).Report(31, now, "")
	if len(r) != 1 || r[0].Sites[0].Name != "YouTube" || r[0].Sites[0].N != 2 {
		t.Errorf("%+v", r)
	}
}

// run is enough of the kernel's packet filter for the instructions used.
func run(p []byte) uint32 {
	var a, x uint32
	get := func(at, n int) (v uint32, ok bool) {
		if at+n > len(p) {
			return 0, false
		}
		for _, b := range p[at : at+n] {
			v = v<<8 | uint32(b)
		}
		return v, true
	}
	for i := 0; i < len(filter); i++ {
		f := filter[i]
		ok := true
		switch f.Code {
		case 0x30:
			a, ok = get(int(f.K), 1)
		case 0x28:
			a, ok = get(int(f.K), 2)
		case 0x48:
			a, ok = get(int(x+f.K), 2)
		case 0x54:
			a &= f.K
		case 0xb1:
			x = uint32(p[f.K]&0xf) * 4
		case 0x15, 0x45:
			if f.Code == 0x15 && a == f.K || f.Code == 0x45 && a&f.K != 0 {
				i += int(f.Jt)
			} else {
				i += int(f.Jf)
			}
		case 0x06:
			return f.K
		}
		if !ok {
			return 0
		}
	}
	return 0
}

func TestFilter(t *testing.T) {
	for _, v6 := range []bool{false, true} {
		for port, want := range map[uint16]bool{53: true, 443: false} {
			p := packet(v6, port, "example.com")
			if (run(p) > 0) != want {
				t.Error("to", v6, port)
			}
			head := 20
			if v6 {
				head = 40
			}
			p[head], p[head+1], p[head+2], p[head+3] = byte(port>>8), byte(port), 200, 0 // from it
			if (run(p) > 0) != want {
				t.Error("from", v6, port)
			}
		}
	}
}

func TestBytes(t *testing.T) {
	p := packet(false, 40000, "video.example.com")
	p[21] = 53
	p[28+2] |= 0x80
	p[28+7] = 1
	p = append(p, 0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 203, 0, 113, 9)
	copy(p[16:], []byte{192, 168, 1, 5})
	client, name, l := answer(p)
	if client.String() != "192.168.1.5" || name != "video.example.com" || len(l) != 1 || l[0].String() != "203.0.113.9" {
		t.Fatal(client, name, l)
	}
	s := Open(filepath.Join(t.TempDir(), "a.json"))
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	if err := s.Set(true, 7, now); err != nil {
		t.Fatal(err)
	}
	s.learn(client, name, l)
	s.last, s.minute, s.at = map[string]uint64{}, map[use]uint64{}, now
	read, err := elements([]byte(`{"nftables":[{"set":{"name":"down4","elem":[{"elem":{"val":{"concat":["192.168.1.5","203.0.113.9"]},"counter":{"bytes":900000}}}]}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	s.add4(read, map[netip.Addr]string{client: "m"}, now.Add(70*time.Second))
	s.add4(read, map[netip.Addr]string{client: "m"}, now.Add(80*time.Second)) // nothing new
	r := s.Report(1, now, "m")
	if len(r) != 1 || r[0].Down != 900000 || r[0].Sites[0].Name != "example.com" || r[0].Sites[0].Minutes != 1 ||
		len(r[0].Sites[0].Addresses) != 1 || r[0].Sites[0].Addresses[0] != (Host{"video.example.com", "203.0.113.9", 900000}) {
		t.Errorf("%+v", r)
	}
	if rules([]string{"lan0"}, nil) != "" || !strings.Contains(rules([]string{"lan0"}, []string{"wan0"}), "ip saddr . ip daddr counter") {
		t.Error("rules")
	}
}

func TestBlock(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "a.json"))
	b := Block{MAC: "AA:BB:CC:00:00:01", Site: "TikTok", Days: []int{0, 1, 2, 3, 4, 5, 6}, From: "08:00", To: "17:00"}
	if err := s.AddBlock(b); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Block{{MAC: "x", Site: "TikTok", Days: []int{1}, From: "08:00", To: "17:00"},
		{MAC: b.MAC, Site: "(other)", Days: []int{1}, From: "08:00", To: "17:00"},
		{MAC: b.MAC, Site: "TikTok", Days: []int{1}, From: "8h", To: "17:00"}} {
		if s.AddBlock(bad) == nil {
			t.Errorf("%+v was taken", bad)
		}
	}
	client, server := netip.MustParseAddr("192.168.1.5"), netip.MustParseAddr("203.0.113.7")
	s.learn(client, "www.tiktok.com", []netip.Addr{server})
	macs := map[netip.Addr]string{client: "aa:bb:cc:00:00:01"}
	day := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	const want = "aa:bb:cc:00:00:01 . 203.0.113.7"
	if r := s.blockRules(macs, day); !strings.Contains(r, want) {
		t.Errorf("in the hours:\n%s", r)
	}
	if r := s.blockRules(macs, day.Add(10*time.Hour)); strings.Contains(r, want) {
		t.Errorf("after the hours:\n%s", r)
	}
	s.learn(client, "example.com", []netip.Addr{server})
	if r := s.blockRules(macs, day); strings.Contains(r, want) {
		t.Errorf("an address that now belongs to another site stays closed:\n%s", r)
	}
	if err := s.RemoveBlock(s.Blocks()[0].ID); err != nil || s.blockRules(macs, day) != "" {
		t.Errorf("not lifted: %v", err)
	}
}

func TestBrandDomains(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "a.json"))
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	s.d.Seen[now.Format(time.DateOnly)] = map[string]map[string]Stat{"m": {"avast.com": {Down: 7}, "Avast": {Down: 2, Hosts: map[string]uint64{"x.avast.com 1.2.3.4": 2}}}}
	if r := s.Report(1, now, "m"); len(r[0].Sites) != 1 || len(r[0].Sites[0].Addresses) != 2 || r[0].Sites[0].Addresses[0] != (Host{Name: "avast.com", Bytes: 7}) {
		t.Errorf("%+v", r[0].Sites)
	}
	if got := busiest(map[string]uint64{" 10.0.0.1": 1, " 10.0.0.2": 9, " 10.0.0.3": 5}, 2); !slices.Equal(got, []string{"10.0.0.2", "10.0.0.3"}) {
		t.Errorf("%v", got)
	}
	for name, want := range map[string]string{"cdn-apple.com": "Apple", "sony.tv": "Sony", "a.sony.tv": "Sony", "a1.apple-dns.net": "Apple", "gvt3.com": "Google", "a1.tuyaus.com": "Tuya"} {
		if got := Site(name); got != want {
			t.Errorf("%s: %s", name, got)
		}
	}
	if renamed("cdn-apple.com") != "Apple" || renamed("YouTube") != "YouTube" || renamed("(other)") != "(other)" {
		t.Error("an old name is not brought up to date")
	}
}

func TestWarnings(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "a.json"))
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	for i := range 3 { // 400 MB a time, within the hour
		s.watch("m", 400_000_000, nil, now.Add(time.Duration(i)*time.Minute))
	}
	s.watch("m", 400_000_000, nil, now.Add(5*time.Minute))
	var ips []string
	for i := range 250 {
		ips = append(ips, fmt.Sprint(i))
	}
	s.watch("n", 0, ips, now)
	w := s.Warnings()
	if len(w) != 2 || w[1] != (Warning{now.Add(2 * time.Minute), "m", "upload", 1200}) || w[0].What != "addresses" {
		t.Errorf("%+v", w)
	}
	s2 := Open(filepath.Join(t.TempDir(), "b.json"))
	s2.watch("m", 900_000_000, nil, now)
	s2.watch("m", 900_000_000, nil, now.Add(2*time.Hour)) // the first is too old
	if err := s2.SetLimit(-1); err != nil || len(s2.Warnings()) != 0 {
		t.Errorf("%v %v", err, s2.Warnings())
	}
	s2.watch("z", 5_000_000_000, nil, now)
	if len(s2.Warnings()) != 0 {
		t.Error("warned while off")
	}
}

func TestBlockRunsOut(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "a.json"))
	day := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	b := Block{MAC: "aa:bb:cc:00:00:01", Site: "TikTok", Days: []int{0, 1, 2, 3, 4, 5, 6}, From: "00:00", To: "00:00", Until: day.Add(time.Hour).Unix()}
	if err := s.AddBlock(b); err != nil {
		t.Fatal(err)
	}
	got := s.Blocks()[0]
	if !got.active(day) || got.active(day.Add(time.Hour)) || !got.over(day.Add(2*time.Hour)) {
		t.Errorf("%+v", got)
	}
}

func TestResolvers(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "a.json"))
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	s.d.Seen[now.Format(time.DateOnly)] = map[string]map[string]Stat{"m": {Unknown: {Down: 100, Hosts: map[string]uint64{" 8.8.8.8": 60, " 203.0.113.5": 40}}}}
	r := s.Report(1, now, "m")
	if x := r[0].Sites[0]; x.Down != 40 || len(x.Addresses) != 1 || x.Addresses[0].IP != "203.0.113.5" {
		t.Errorf("%+v", x)
	}
	if !resolver("2606:4700:4700:0::1111") || resolver("203.0.113.5") {
		t.Error("resolver")
	}
}

// What people set goes into a backup and comes back on another machine.
func TestExportImport(t *testing.T) {
	a := Open(filepath.Join(t.TempDir(), "a.json"))
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	for _, err := range []error{a.Set(true, 14, now), a.SetLimit(500), a.SetName("aa:bb:cc:00:00:01", "Lan"), a.SetKind("aa:bb:cc:00:00:01", "phone"),
		a.AddBlock(Block{MAC: "aa:bb:cc:00:00:01", Site: "TikTok", Days: []int{1}, From: "08:00", To: "17:00"})} {
		if err != nil {
			t.Fatal(err)
		}
	}
	j, _ := json.Marshal(a.Export())
	var k Kept
	if err := json.Unmarshal(j, &k); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "b.json")
	if err := Open(path).Import(&k); err != nil {
		t.Fatal(err)
	}
	b := Open(path) // as after a restart
	on, days := b.Settings()
	if !on || days != 14 || b.Limit() != 500 || b.Names()["aa:bb:cc:00:00:01"] != "Lan" || b.Kind("aa:bb:cc:00:00:01") != "phone" || len(b.Blocks()) != 1 || b.Blocks()[0].Site != "TikTok" {
		t.Errorf("%+v", b.Export())
	}
}
