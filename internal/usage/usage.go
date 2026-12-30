// Package usage counts how much every device of the networks sends to and gets
// from the Internet, by day. The kernel does the counting, in a table of its
// own that survives a new set of rules; no packet is read by a program.
package usage

import (
	"context"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/trace"
)

const (
	Table    = "inet aisense_acct"
	keepDays = 400
	maxIPs   = 8
	// A network that makes up addresses cannot fill the disk: beyond this many
	// devices in one day the rest are counted together.
	maxDevices = 2000
	others     = "others"
)

var sets = []string{"up4", "down4", "up6", "down6"}

// Rules is the table that counts, "" when there is no WAN to count at.
func Rules(c *config.Config) string {
	var wans []string
	for _, i := range c.Interfaces {
		if i.Type == "wan" && !i.Disabled {
			wans = append(wans, fmt.Sprintf("%q", i.L3()))
		}
	}
	if len(wans) == 0 {
		return ""
	}
	slices.Sort(wans)
	w := "{ " + strings.Join(slices.Compact(wans), ", ") + " }"
	var b strings.Builder
	fmt.Fprintf(&b, "table %s\ndelete table %s\ntable %s {\n", Table, Table, Table)
	for _, s := range sets {
		kind := "ipv4_addr"
		if strings.HasSuffix(s, "6") {
			kind = "ipv6_addr"
		}
		fmt.Fprintf(&b, "\tset %s { type %s; size 65536; flags dynamic,timeout; timeout 1h; }\n", s, kind)
	}
	// After the filter rules: what they drop is not counted.
	fmt.Fprintf(&b, "\tchain forward {\n\t\ttype filter hook forward priority 10; policy accept;\n")
	for _, f := range []struct{ n, ip string }{{"4", "ip"}, {"6", "ip6"}} {
		fmt.Fprintf(&b, "\t\tiifname != %s oifname %s meta nfproto ipv%s update @up%s { %s saddr counter }\n", w, w, f.n, f.n, f.ip)
		fmt.Fprintf(&b, "\t\tiifname %s oifname != %s meta nfproto ipv%s update @down%s { %s daddr counter }\n", w, w, f.n, f.n, f.ip)
	}
	b.WriteString("\t}\n}\n")
	return b.String()
}

// Amount is what a device sent (Up) and got (Down), in bytes.
type Amount struct {
	Up   uint64 `json:"up"`
	Down uint64 `json:"down"`
}

func (a *Amount) add(b Amount) { a.Up += b.Up; a.Down += b.Down }

type Device struct {
	Name string
	IPs  []string // the newest last
}

type kept struct {
	Days    map[string]map[string]Amount // by date, then device
	Devices map[string]*Device           // by hardware address, else IP
}

// Who is behind an address: its hardware address and name, "" if not known.
type Who func(ctx context.Context) (mac map[string]string, names map[string]string)

type Store struct {
	mu   sync.Mutex
	path string
	kept
	last  map[string]uint64 // by set and address: the counter read before
	rules string            // the table that is loaded
	// Run runs nft.
	Run func(ctx context.Context, stdin string, args ...string) ([]byte, error)
}

func nft(ctx context.Context, stdin string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "nft", args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if e, ok := err.(*exec.ExitError); ok {
		err = fmt.Errorf("nft: %s", strings.TrimSpace(string(e.Stderr)))
	}
	return out, err
}

// Open reads what was kept in path; a file that cannot be read starts afresh.
func Open(path string) *Store {
	s := &Store{path: path, last: map[string]uint64{}, Run: nft}
	if f, err := os.Open(path); err == nil {
		defer f.Close()
		if gob.NewDecoder(f).Decode(&s.kept) != nil {
			s.kept = kept{}
		}
	}
	if s.Days == nil || s.Devices == nil {
		s.kept = kept{map[string]map[string]Amount{}, map[string]*Device{}}
	}
	return s
}

// read adds what the counters grew by since they were read last.
func (s *Store) read(ctx context.Context, now time.Time, who Who) error {
	out, err := s.Run(ctx, "", append([]string{"-j", "list", "table"}, strings.Fields(Table)...)...)
	if err != nil {
		return err
	}
	var doc struct {
		Nftables []struct {
			Set *struct {
				Name string
				Elem []struct {
					Elem struct {
						Val     any
						Counter struct{ Bytes uint64 }
					}
				}
			}
		}
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return err
	}
	grew := map[string]Amount{} // by address
	seen := map[string]uint64{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range doc.Nftables {
		if o.Set == nil {
			continue
		}
		for _, e := range o.Set.Elem {
			ip, _ := e.Elem.Val.(string)
			if _, err := netip.ParseAddr(ip); err != nil {
				continue
			}
			key, n := o.Set.Name+" "+ip, e.Elem.Counter.Bytes
			seen[key] = n
			if old := s.last[key]; n >= old {
				n -= old
			} // else it expired and started over
			if n == 0 {
				continue
			}
			a := grew[ip]
			if strings.HasPrefix(o.Set.Name, "up") {
				a.Up += n
			} else {
				a.Down += n
			}
			grew[ip] = a
		}
	}
	s.last = seen
	if len(grew) == 0 {
		return nil
	}
	macs, names := who(ctx)
	date := now.Format(time.DateOnly)
	day := s.Days[date]
	if day == nil {
		day = map[string]Amount{}
		s.Days[date] = day
		s.prune(now)
	}
	for ip, a := range grew {
		key := macs[ip]
		if key == "" {
			key = s.holder(ip)
		}
		if _, have := day[key]; !have && len(day) >= maxDevices {
			key = others
		}
		sum := day[key]
		sum.add(a)
		day[key] = sum
		if key == others {
			continue
		}
		d := s.Devices[key]
		if d == nil {
			d = &Device{}
			s.Devices[key] = d
		}
		if n := names[ip]; n != "" {
			d.Name = n
		} else if n := names[key]; n != "" {
			d.Name = n
		}
		if i := slices.Index(d.IPs, ip); i >= 0 {
			d.IPs = slices.Delete(d.IPs, i, i+1)
		}
		if d.IPs = append(d.IPs, ip); len(d.IPs) > maxIPs {
			d.IPs = d.IPs[len(d.IPs)-maxIPs:]
		}
	}
	return nil
}

// same maps what was counted under a bare address, because the hardware address
// was not known just then, to the device that has that address.
func (s *Store) same() map[string]string {
	m := map[string]string{}
	for _, key := range slices.Sorted(maps.Keys(s.Devices)) {
		if _, err := net.ParseMAC(key); err != nil {
			continue
		}
		for _, ip := range s.Devices[key].IPs {
			m[ip] = key
		}
	}
	return m
}

// holder is the device that used the address before, or the address itself.
// The neighbour table forgets a machine that was switched off a moment ago.
func (s *Store) holder(ip string) string {
	for key, d := range s.Devices {
		if len(d.IPs) > 0 && d.IPs[len(d.IPs)-1] == ip {
			return key
		}
	}
	return ip
}

func (s *Store) prune(now time.Time) {
	oldest := now.AddDate(0, 0, -keepDays).Format(time.DateOnly)
	used := map[string]bool{}
	for date, day := range s.Days {
		if date < oldest {
			delete(s.Days, date)
			continue
		}
		for k := range day {
			used[k] = true
		}
	}
	for k := range s.Devices {
		if !used[k] {
			delete(s.Devices, k)
		}
	}
}

// Row is one device over a period.
type Row struct {
	Key  string   `json:"key"`
	Name string   `json:"name"`
	IPs  []string `json:"ips"`
	// V4 and V6 are the addresses in use now, filled in by who shows the row.
	V4 string `json:"v4,omitempty"`
	V6 string `json:"v6,omitempty"`
	Amount
}

// Total lists the devices between two dates, both included, the busiest first.
func (s *Store) Total(from, to string) []Row {
	s.mu.Lock()
	defer s.mu.Unlock()
	sum := map[string]Amount{}
	same := s.same()
	for date, day := range s.Days {
		if date >= from && date <= to {
			for k, a := range day {
				if m := same[k]; m != "" {
					k = m
				}
				x := sum[k]
				x.add(a)
				sum[k] = x
			}
		}
	}
	out := []Row{}
	for k, a := range sum {
		r := Row{Key: k, IPs: []string{}, Amount: a}
		if d := s.Devices[k]; d != nil {
			r.Name, r.IPs = d.Name, slices.Clone(d.IPs)
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Row) int {
		if x, y := a.Up+a.Down, b.Up+b.Down; x != y {
			if x > y {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Key, b.Key)
	})
	return out
}

// Period is what one device did in a day ("2026-01-31") or month ("2026-01").
type Period struct {
	Date string `json:"date"`
	Amount
}

// History gives the last 31 days and 12 months of a device, "" for all of them
// together, the oldest first.
func (s *Store) History(key string, now time.Time) (days, months []Period) {
	s.mu.Lock()
	defer s.mu.Unlock()
	same := s.same()
	of := func(date string) (a Amount) {
		for k, x := range s.Days[date] {
			if m := same[k]; m != "" {
				k = m
			}
			if key == "" || k == key {
				a.add(x)
			}
		}
		return a
	}
	for n := 30; n >= 0; n-- {
		d := now.AddDate(0, 0, -n).Format(time.DateOnly)
		days = append(days, Period{d, of(d)})
	}
	first := time.Date(now.Year(), now.Month(), 1, 12, 0, 0, 0, now.Location())
	for n := 11; n >= 0; n-- {
		p := Period{Date: first.AddDate(0, -n, 0).Format("2006-01")}
		for date := range s.Days {
			if strings.HasPrefix(date, p.Date) {
				p.add(of(date))
			}
		}
		months = append(months, p)
	}
	return days, months
}

// Names are what the devices were last called, by hardware address: a machine
// does not say its name every time it asks for an address.
func (s *Store) Names() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := map[string]string{}
	for key, d := range s.Devices {
		if d.Name != "" {
			m[key] = d.Name
		}
	}
	return m
}

// Clear forgets everything that was counted.
func (s *Store) Clear() {
	s.mu.Lock()
	s.kept = kept{map[string]map[string]Amount{}, map[string]*Device{}}
	s.mu.Unlock()
	s.save()
}

func (s *Store) save() {
	s.mu.Lock()
	defer s.mu.Unlock()
	tmp := s.path + ".new"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err == nil {
		err = gob.NewEncoder(f).Encode(s.kept)
		if e := f.Close(); err == nil {
			err = e
		}
		if err == nil {
			err = os.Rename(tmp, s.path)
		}
	}
	if err != nil {
		trace.Detail("the traffic of the devices is not saved: %v", err)
	}
}

// Step loads the table if it is missing or the WANs changed, and counts.
func (s *Store) Step(ctx context.Context, c *config.Config, now time.Time, who Who) {
	want := Rules(c)
	err := s.read(ctx, now, who)
	if want == s.rules && (want == "" || err == nil) {
		return
	}
	s.last = map[string]uint64{}
	load := want
	if load == "" {
		load = "table " + Table + "\ndelete table " + Table + "\n"
	}
	if _, err := s.Run(ctx, load, "-f", "-"); err != nil {
		trace.Detail("the traffic of the devices is not counted: %v", err)
		return
	}
	s.rules = want
}

// Loop counts every minute until ctx ends.
func (s *Store) Loop(ctx context.Context, live func() *config.Config, now func() time.Time, who Who) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	s.Step(ctx, live(), now(), who)
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			last, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			s.read(last, now(), who)
			s.save()
			return
		case <-t.C:
		}
		s.Step(ctx, live(), now(), who)
		if n%5 == 0 {
			s.save()
		}
	}
}
