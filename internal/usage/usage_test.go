package usage

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
)

func TestCounting(t *testing.T) {
	c := &config.Config{Interfaces: []config.Interface{{ID: "wan", Type: "wan", Device: "wan0"}, {ID: "lan", Type: "lan", Device: "lan0"}}}
	path := filepath.Join(t.TempDir(), "u.gob")
	s := Open(path)
	var up, down uint64
	loaded := false
	s.Run = func(_ context.Context, stdin string, args ...string) ([]byte, error) {
		if args[0] == "-f" {
			loaded, up, down = true, 0, 0
			return nil, nil
		}
		if !loaded {
			return nil, fmt.Errorf("no such table")
		}
		set := func(name, ip string, n uint64) string {
			return fmt.Sprintf(`{"set":{"name":%q,"elem":[{"elem":{"val":%q,"counter":{"packets":1,"bytes":%d}}}]}}`, name, ip, n)
		}
		return []byte(`{"nftables":[` + set("up4", "192.168.1.50", up) + "," + set("down6", "2001:db8::5", down) + `]}`), nil
	}
	who := func(context.Context) (map[string]string, map[string]string) {
		return map[string]string{"192.168.1.50": "aa:bb", "2001:db8::5": "aa:bb"}, map[string]string{"aa:bb": "phone"}
	}
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	step := func() { s.Step(context.Background(), c, now, who) }
	step() // loads the table
	up, down = 100, 1000
	step()
	up, down = 150, 1000
	step()
	up, down = 20, 1000 // the element expired and started over
	step()
	rows := s.Total("2026-03-01", "2026-03-01")
	if len(rows) != 1 || rows[0].Up != 170 || rows[0].Down != 1000 || rows[0].Name != "phone" || len(rows[0].IPs) != 2 {
		t.Fatalf("one device with both addresses: %+v", rows)
	}
	loaded = false // the table was flushed: it is loaded again
	step()
	up = 5
	step()
	s.save()
	s = Open(path)
	days, months := s.History("aa:bb", now)
	if len(days) != 31 || days[30].Up != 175 || len(months) != 12 || months[11].Date != "2026-03" || months[11].Down != 1000 {
		t.Fatalf("%+v %+v", days[30], months[11])
	}
	s.prune(now.AddDate(2, 0, 0))
	if len(s.Days) != 0 || len(s.Devices) != 0 {
		t.Error("old days are kept")
	}
}

func TestRules(t *testing.T) {
	if Rules(&config.Config{}) != "" {
		t.Error("no WAN, no table")
	}
	r := Rules(&config.Config{Interfaces: []config.Interface{{ID: "wan", Type: "wan", Device: "wan0"}}})
	if !strings.Contains(r, `oifname { "wan0" } meta nfproto ipv6 update @up6 { ip6 saddr counter }`) {
		t.Error(r)
	}
}
