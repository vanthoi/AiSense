// Package activity measures which sites and apps each device of the local
// networks uses. It listens to their DNS to learn which address belongs to which
// name, and has the kernel count the bytes between the two. Nothing is written
// line by line: only sums per device, site and day are kept. It is off until the
// administrator turns it on.
package activity

import (
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"aisense/internal/engine"
	"aisense/internal/trace"
)

const (
	maxSites   = 200  // of one device in one day; the rest count as Other
	maxDevices = 1000 // in one day
	// Other stands for the sites past the limit.
	Other     = "(other)"
	saveEvery = 10 * time.Minute
	// One visit asks for a name several times over; they count as one.
	same = time.Minute
)

type data struct {
	Enabled bool `json:"enabled"`
	Days    int  `json:"keep_days"`
	// by date, then hardware address, then site
	Seen   map[string]map[string]map[string]Stat `json:"seen"`
	Blocks []Block                               `json:"blocks,omitempty"`
	// Kinds is what a person said a device is, by hardware address.
	Kinds map[string]string `json:"kinds,omitempty"`
	// Names is what a person calls a device: whose it is.
	Names map[string]string `json:"names,omitempty"`
	// UploadMB in an hour warns; 0 is the usual, below 0 no warnings.
	UploadMB int       `json:"warn_upload_mb,omitempty"`
	Warnings []Warning `json:"warnings,omitempty"`
}

// Store counts and keeps.
type Store struct {
	mu     sync.Mutex
	path   string
	d      data
	recent map[string]time.Time // by address and name
	dirty  bool
	hosts  int // addresses kept, over all days
	kick   chan struct{}
	hour   map[string]*lately
	traffic
}

// Open reads what was kept in path; a file that cannot be read starts afresh.
func Open(path string) *Store {
	s := &Store{path: path, recent: map[string]time.Time{}, kick: make(chan struct{}, 1)}
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &s.d)
	}
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			trace.Warnf("sites and apps: reading what was counted: %v", err)
		}
		s.d = data{}
	}
	if s.d.Days < 1 {
		s.d.Days = 7
	}
	if s.d.Seen == nil {
		s.d.Seen = map[string]map[string]map[string]Stat{}
	}
	s.recount()
	return s
}

// Settings tells whether it counts and how many days are kept.
func (s *Store) Settings() (bool, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Enabled, s.d.Days
}

// Set turns counting on or off.
func (s *Store) Set(enabled bool, days int, now time.Time) error {
	if days < 1 || days > 31 {
		return errors.New("keep between 1 and 31 days")
	}
	s.mu.Lock()
	s.d.Enabled, s.d.Days = enabled, days
	s.prune(now)
	s.dirty = true
	s.mu.Unlock()
	return s.save()
}

// Kind is what a person said the device is, "" if nothing was said.
func (s *Store) Kind(mac string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Kinds[mac]
}

// Names are the names people gave, by hardware address.
func (s *Store) Names() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.d.Names)
}

// SetName calls a device by a name; "" takes it back.
func (s *Store) SetName(mac, name string) error {
	name = strings.TrimSpace(name)
	if len([]rune(name)) > 60 {
		return errors.New("this name is too long")
	}
	s.mu.Lock()
	if name == "" {
		delete(s.d.Names, mac)
	} else {
		if s.d.Names == nil {
			s.d.Names = map[string]string{}
		}
		if _, ok := s.d.Names[mac]; !ok && len(s.d.Names) >= 5000 {
			s.mu.Unlock()
			return errors.New("there are too many devices")
		}
		s.d.Names[mac] = name
	}
	s.dirty = true
	s.mu.Unlock()
	return s.save()
}

// SetKind keeps what a device is; "" takes it back.
func (s *Store) SetKind(mac, kind string) error {
	s.mu.Lock()
	if kind == "" {
		delete(s.d.Kinds, mac)
	} else {
		if s.d.Kinds == nil {
			s.d.Kinds = map[string]string{}
		}
		if _, ok := s.d.Kinds[mac]; !ok && len(s.d.Kinds) >= 5000 {
			s.mu.Unlock()
			return errors.New("there are too many devices")
		}
		s.d.Kinds[mac] = kind
	}
	s.dirty = true
	s.mu.Unlock()
	return s.save()
}

// Clear forgets everything that was counted.
func (s *Store) Clear() error {
	s.mu.Lock()
	s.d.Seen = map[string]map[string]map[string]Stat{}
	s.recent = map[string]time.Time{}
	s.hosts = 0
	s.d.Warnings, s.hour = nil, nil
	s.dirty = true
	s.mu.Unlock()
	return s.save()
}

func (s *Store) prune(now time.Time) {
	first := now.AddDate(0, 0, 1-s.d.Days).Format(time.DateOnly)
	maps.DeleteFunc(s.d.Seen, func(date string, _ map[string]map[string]Stat) bool { return date < first })
	s.recount()
}

func (s *Store) save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty {
		return nil
	}
	b, err := json.Marshal(s.d)
	if err == nil {
		err = engine.WriteFile(s.path, b, 0o600)
	}
	s.dirty = err != nil
	return err
}

// add counts one question of the device mac for name.
func (s *Store) add(mac, name string, now time.Time) {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	site := Site(name)
	if site == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.d.Enabled {
		return
	}
	key := mac + " " + site
	if t, ok := s.recent[key]; ok && now.Sub(t) < same {
		return
	}
	if len(s.recent) > 20000 {
		clear(s.recent)
	}
	s.recent[key] = now
	s.change(mac, site, now, func(x *Stat) { x.N++ })
}

// change finds the sum of a device and site for today. The caller holds the lock.
func (s *Store) change(mac, site string, now time.Time, f func(*Stat)) {
	date := now.Format(time.DateOnly)
	day := s.d.Seen[date]
	if day == nil {
		s.prune(now)
		day = map[string]map[string]Stat{}
		s.d.Seen[date] = day
	}
	sites := day[mac]
	if sites == nil {
		if len(day) >= maxDevices {
			return
		}
		sites = map[string]Stat{}
		day[mac] = sites
	}
	if _, ok := sites[site]; !ok && len(sites) >= maxSites {
		site = Other
	}
	x := sites[site]
	f(&x)
	if x.First == 0 {
		x.First = now.Unix()
	}
	x.Last = now.Unix()
	sites[site] = x
	s.dirty = true
}

// Stat is what one device did with one site or app in a day.
type Stat struct {
	Down    uint64 `json:"down,omitempty"`
	Up      uint64 `json:"up,omitempty"`
	Minutes int    `json:"minutes,omitempty"` // in which it was really used
	N       int    `json:"visits,omitempty"`  // times the name was looked up
	// Hosts are the bytes by name and address, "name address".
	Hosts map[string]uint64 `json:"hosts,omitempty"`
	First int64             `json:"first,omitempty"` // seconds since 1970
	Last  int64             `json:"last,omitempty"`
	Hours map[int]uint64    `json:"hours,omitempty"` // bytes by hour of the day
}

// Count is a site or app with what was done with it.
type Count struct {
	Name string `json:"name"`
	Stat
	Addresses []Host `json:"addresses,omitempty"`
}

// Host is one address a device talked to, and the name it was looked up by.
type Host struct {
	Name  string `json:"name,omitempty"`
	IP    string `json:"ip"`
	Bytes uint64 `json:"bytes"`
}

const (
	// The addresses are kept for looking closer: a few for each site, and not
	// without end in all, so that the file stays small in a large network.
	maxHosts    = 15
	maxAllHosts = 100_000
)

// note adds the bytes of one address to a sum, while there is room.
func (s *Store) note(x *Stat, key string, n uint64) {
	if _, ok := x.Hosts[key]; !ok {
		if len(x.Hosts) >= maxHosts || s.hosts >= maxAllHosts {
			return
		}
		s.hosts++
	}
	if x.Hosts == nil {
		x.Hosts = map[string]uint64{}
	}
	x.Hosts[key] += n
}

// recount sets how many addresses are kept, after days were dropped.
func (s *Store) recount() {
	s.hosts = 0
	for _, day := range s.d.Seen {
		for _, sites := range day {
			for _, x := range sites {
				s.hosts += len(x.Hosts)
			}
		}
	}
}

// Device is what one device used, the most data first.
type Device struct {
	Key   string  `json:"key"`
	Down  uint64  `json:"down"`
	Up    uint64  `json:"up"`
	Sites []Count `json:"sites"`
	Hours []Hour  `json:"hours,omitempty"` // only for the device asked for
	// Unnamed are the busiest addresses no name was seen for.
	Unnamed []string `json:"unnamed,omitempty"`
	all     []Count  // every site, before the list is cut
}

// Hour is what a device moved in one hour of the day, over the days asked for.
type Hour struct {
	Hour  int    `json:"hour"`
	Bytes uint64 `json:"bytes"`
	Sites []Part `json:"sites"`
}

// Part is the share of one site in an hour.
type Part struct {
	Name  string `json:"name"`
	Bytes uint64 `json:"bytes"`
}

// hours turns the sums of the sites round: by hour, the largest share first.
func hours(sites []Count) (out []Hour) {
	for h := range 24 {
		x := Hour{Hour: h}
		for _, s := range sites {
			if n := s.Stat.Hours[h]; n > 0 {
				x.Bytes += n
				x.Sites = append(x.Sites, Part{s.Name, n})
			}
		}
		if x.Bytes == 0 {
			continue
		}
		slices.SortFunc(x.Sites, func(a, b Part) int { return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), strings.Compare(a.Name, b.Name)) })
		x.Sites = x.Sites[:min(len(x.Sites), 8)]
		out = append(out, x)
	}
	return out
}

// busiest gives the addresses that moved the most.
func busiest(hosts map[string]uint64, most int) (out []string) {
	keys := slices.SortedFunc(maps.Keys(hosts), func(a, b string) int { return cmp.Or(cmp.Compare(hosts[b], hosts[a]), strings.Compare(a, b)) })
	for _, k := range keys[:min(len(keys), most)] {
		_, ip, _ := strings.Cut(k, " ")
		out = append(out, ip)
	}
	return out
}

// renamed is the app of a domain that was counted before it was known as one.
func renamed(site string) string {
	if app := Site(site); app != "" && strings.Contains(site, ".") {
		return app
	}
	return site
}

// Report sums the last days, today included. The addresses come only for the
// device named by full, or for the first one when it is none of them: all of
// them would be far too much for a large network.
func (s *Store) Report(days int, now time.Time, full string) []Device {
	first := now.AddDate(0, 0, 1-days).Format(time.DateOnly)
	sum := map[string]map[string]Stat{}
	s.mu.Lock()
	for date, day := range s.d.Seen {
		if date < first {
			continue
		}
		for mac, sites := range day {
			if sum[mac] == nil {
				sum[mac] = map[string]Stat{}
			}
			for site, x := range sites {
				// The domain still says where it went, when no address
				// was kept with it.
				if to := renamed(site); to != site {
					if len(x.Hosts) == 0 {
						x.Hosts = map[string]uint64{site + " ": x.Down + x.Up}
					}
					site = to
				}
				y := sum[mac][site]
				y.Down, y.Up, y.Minutes, y.N = y.Down+x.Down, y.Up+x.Up, y.Minutes+x.Minutes, y.N+x.N
				for k, n := range x.Hosts {
					// Counted before name servers were left out.
					if _, ip, _ := strings.Cut(k, " "); resolver(ip) {
						x.Down -= min(n, x.Down)
						y.Down -= min(n, y.Down)
						continue
					}
					if y.Hosts == nil {
						y.Hosts = map[string]uint64{}
					}
					y.Hosts[k] += n
				}
				if x.First != 0 && (y.First == 0 || x.First < y.First) {
					y.First = x.First
				}
				y.Last = max(y.Last, x.Last)
				for h, n := range x.Hours {
					if y.Hours == nil {
						y.Hours = map[int]uint64{}
					}
					y.Hours[h] += n
				}
				sum[mac][site] = y
			}
		}
	}
	s.mu.Unlock()
	out := []Device{}
	for mac, sites := range sum {
		d := Device{Key: mac}
		for site, x := range sites {
			d.Sites = append(d.Sites, Count{Name: site, Stat: x})
			d.Down, d.Up = d.Down+x.Down, d.Up+x.Up
		}
		slices.SortFunc(d.Sites, func(a, b Count) int {
			return cmp.Or(cmp.Compare(b.Down+b.Up, a.Down+a.Up), cmp.Compare(b.N, a.N), strings.Compare(a.Name, b.Name))
		})
		d.all = d.Sites
		d.Sites = slices.Clone(d.Sites[:min(len(d.Sites), 30)])
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b Device) int {
		return cmp.Or(cmp.Compare(b.Down+b.Up, a.Down+a.Up), strings.Compare(a.Key, b.Key))
	})
	if !slices.ContainsFunc(out, func(d Device) bool { return d.Key == full }) && len(out) > 0 {
		full = out[0].Key
	}
	for n := range out {
		d := &out[n]
		if d.Key == full {
			d.Hours = hours(d.all)
		}
		d.all = nil
		for _, x := range d.Sites {
			if x.Name == Unknown {
				d.Unnamed = busiest(x.Stat.Hosts, 3)
			}
		}
		for i := range d.Sites {
			x := &d.Sites[i]
			if d.Key == full {
				for key, n := range x.Hosts {
					name, ip, _ := strings.Cut(key, " ")
					x.Addresses = append(x.Addresses, Host{name, ip, n})
				}
				slices.SortFunc(x.Addresses, func(a, b Host) int { return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), strings.Compare(a.IP, b.IP)) })
				x.Addresses = x.Addresses[:min(len(x.Addresses), maxHosts)]
			}
			x.Hosts, x.Stat.Hours = nil, nil // how they are kept, not how they are told
		}
	}
	return out
}

// Size is what the sums take on disk, in bytes, once written.
func (s *Store) Size() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.Marshal(s.d)
	if err != nil {
		return 0
	}
	return int64(len(b))
}

// Run listens on the ports of the local networks while counting is on, until
// ctx ends.
func (s *Store) Run(ctx context.Context, ports, wans func() []string, now func() time.Time) {
	open := map[string]context.CancelFunc{}
	failed := map[string]bool{}
	var mu sync.Mutex // guards open, which a listener that fails leaves
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	saved := time.Now()
	for {
		var want, counting []string
		on, _ := s.Settings()
		// Blocking needs the look-ups too, whether or not anything is counted.
		if on || len(s.Blocks()) > 0 {
			want = ports()
		}
		if on {
			counting = want
		}
		if err := s.count(ctx, counting, wans(), now()); err != nil && ctx.Err() == nil {
			trace.Warnf("sites and apps: counting the bytes: %v", err)
		}
		mu.Lock()
		for name, stop := range open {
			if !slices.Contains(want, name) {
				stop()
				delete(open, name)
			}
		}
		for _, name := range want {
			if open[name] != nil {
				continue
			}
			// One socket for the look-ups, one for the names said when a
			// connection opens.
			fd, err := listen(name, filter)
			hi := -1
			if err == nil {
				if hi, err = listen(name, helloFilter); err != nil {
					unix.Close(fd)
				}
			}
			if err != nil {
				if !failed[name] {
					trace.Warnf("sites and apps: listening on %s: %v", name, err)
				}
				failed[name] = true
				continue
			}
			delete(failed, name)
			c, stop := context.WithCancel(ctx)
			open[name] = stop
			for _, sock := range []int{fd, hi} {
				go func() {
					if err := s.read(c, sock, now); err != nil {
						trace.Warnf("sites and apps: reading on %s: %v", name, err)
						stop() // both, and opened again at the next turn
						mu.Lock()
						delete(open, name)
						mu.Unlock()
					}
				}()
			}
		}
		mu.Unlock()
		if err := s.enforce(ctx, now()); err != nil && ctx.Err() == nil {
			trace.Warnf("sites and apps: blocking: %v", err)
		}
	wait:
		select {
		case <-s.kick:
			if err := s.enforce(ctx, now()); err != nil && ctx.Err() == nil {
				trace.Warnf("sites and apps: blocking: %v", err)
			}
			goto wait
		case <-ctx.Done():
			if err := s.save(); err != nil {
				trace.Warnf("sites and apps: keeping what was counted: %v", err)
			}
			return
		case <-tick.C:
		}
		if time.Since(saved) >= saveEvery {
			saved = time.Now()
			if err := s.save(); err != nil {
				trace.Warnf("sites and apps: keeping what was counted: %v", err)
			}
		}
	}
}

// filter lets through UDP from or to port 53 only, so that nothing else is
// copied out of the kernel. A packet starts at its IP header.
var filter = []unix.SockFilter{
	{Code: 0x30, K: 0},                // 0: the first byte
	{Code: 0x54, K: 0xf0},             // its version
	{Code: 0x15, K: 0x40, Jf: 9},      // IPv4?
	{Code: 0x30, K: 9},                // protocol
	{Code: 0x15, K: 17, Jf: 14},       // UDP
	{Code: 0x28, K: 6},                // fragment
	{Code: 0x45, K: 0x1fff, Jt: 12},   // not the first piece
	{Code: 0xb1, K: 0},                // length of the header
	{Code: 0x48, K: 0},                // source port
	{Code: 0x15, K: 53, Jt: 10},       //
	{Code: 0x48, K: 2},                // destination port
	{Code: 0x15, K: 53, Jt: 8, Jf: 7}, //
	{Code: 0x15, K: 0x60, Jf: 6},      // 12: IPv6?
	{Code: 0x30, K: 6},                // next header
	{Code: 0x15, K: 17, Jf: 4},        // UDP
	{Code: 0x28, K: 40},               // source port
	{Code: 0x15, K: 53, Jt: 3},        //
	{Code: 0x28, K: 42},               // destination port
	{Code: 0x15, K: 53, Jt: 1},        //
	{Code: 0x06, K: 0},                // 19: drop
	{Code: 0x06, K: 0xffff},           // 20: take
}

func htons(v uint16) uint16 { return v<<8 | v>>8 }

func listen(name string, filter []unix.SockFilter) (int, error) {
	i, err := net.InterfaceByName(name)
	if err != nil {
		return -1, err
	}
	// Without a protocol nothing arrives before the filter is in place.
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	err = unix.SetsockoptSockFprog(fd, unix.SOL_SOCKET, unix.SO_ATTACH_FILTER, &unix.SockFprog{Len: uint16(len(filter)), Filter: &filter[0]})
	if err == nil {
		err = unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 1})
	}
	if err == nil {
		err = unix.Bind(fd, &unix.SockaddrLinklayer{Protocol: htons(unix.ETH_P_ALL), Ifindex: i.Index})
	}
	if err != nil {
		unix.Close(fd)
		return -1, err
	}
	return fd, nil
}

func (s *Store) read(ctx context.Context, fd int, now func() time.Time) error {
	defer unix.Close(fd)
	b := make([]byte, 16384) // a hello may come joined into one
	for ctx.Err() == nil {
		n, from, err := unix.Recvfrom(fd, b, 0)
		if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return err
		}
		if client, server, name, ok := hello(b[:n]); ok {
			ll, ok := from.(*unix.SockaddrLinklayer)
			if !ok || ll.Pkttype == unix.PACKET_OUTGOING || ll.Halen != 6 {
				continue
			}
			s.learn(client, name, []netip.Addr{server})
			s.add(net.HardwareAddr(ll.Addr[:6]).String(), name, now())
			continue
		}
		if client, name, addresses := answer(b[:n]); client.IsValid() {
			s.learn(client, name, addresses)
			continue
		}
		ll, ok := from.(*unix.SockaddrLinklayer)
		if !ok || ll.Pkttype == unix.PACKET_OUTGOING || ll.Halen != 6 {
			continue
		}
		if name := question(b[:n]); name != "" {
			s.add(net.HardwareAddr(ll.Addr[:6]).String(), name, now())
		}
	}
	return nil
}

// question is the name a DNS request asks the address of, "" for anything else.
// p starts at the IP header.
func question(p []byte) string {
	head := 40
	if len(p) > 0 && p[0]>>4 == 4 {
		head = int(p[0]&0xf) * 4
	}
	if head < 20 || len(p) < head+8+12 {
		return ""
	}
	q := p[head+8:]
	if q[2]&0x80 != 0 || binary.BigEndian.Uint16(q[4:]) < 1 { // an answer, or no question
		return ""
	}
	var labels []string
	at := 12
	for {
		if at >= len(q) {
			return ""
		}
		n := int(q[at])
		at++
		if n == 0 {
			break
		}
		if n > 63 || at+n > len(q) || len(labels) > 40 {
			return ""
		}
		for _, c := range q[at : at+n] {
			if !(c == '-' || c == '_' || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z') {
				return "" // nothing that could pass for text on a page
			}
		}
		labels = append(labels, string(q[at:at+n]))
		at += n
	}
	if at+2 > len(q) {
		return ""
	}
	if t := binary.BigEndian.Uint16(q[at:]); t != 1 && t != 28 && t != 65 { // A, AAAA, HTTPS
		return ""
	}
	return strings.Join(labels, ".")
}
