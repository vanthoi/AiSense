// Package announce learns what the machines on the local network call
// themselves. Many, televisions above all, send no name when they ask for an
// address, but give one to whoever asks them by multicast DNS.
package announce

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"aisense/internal/sysinfo"
)

// The services asked for, the one with the best name first.
var services = []string{"_googlecast._tcp.local", "_androidtvremote2._tcp.local", "_airplay._tcp.local", "_companion-link._tcp.local", "_ipp._tcp.local"}

const (
	typePTR = 12
	typeTXT = 16
	again   = 10 * time.Minute // a machine that did not answer, asleep maybe
	renew   = 24 * time.Hour   // one that did: it may have been renamed
	maxKept = 1000
)

type Store struct {
	path   string
	leases string
	mu     sync.Mutex
	names  map[string]string // by hardware address
	next   map[string]time.Time
}

func Open(path, leases string) *Store {
	s := &Store{path: path, leases: leases, names: map[string]string{}, next: map[string]time.Time{}}
	if b, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(b, &s.names) != nil || s.names == nil {
			s.names = map[string]string{}
		}
	}
	return s
}

// Names are the names learnt, by hardware address.
func (s *Store) Names() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.names)
}

// Import takes the names of a backup: a machine that sleeps cannot be asked.
// What was learnt here is newer and stays.
func (s *Store) Import(names map[string]string) {
	s.mu.Lock()
	for mac, name := range names {
		fit := map[int]string{}
		note(fit, 0, name)
		if s.names[mac] == "" && fit[0] != "" && len(mac) <= 17 && len(s.names) < maxKept {
			s.names[mac] = fit[0]
		}
	}
	s.mu.Unlock()
	s.save()
}

// Loop asks the machines that were given an address without saying their name.
func (s *Store) Loop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		s.round(ctx, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (s *Store) round(ctx context.Context, now time.Time) {
	changed := false
	for _, l := range sysinfo.Leases(s.leases) {
		mac := strings.ToLower(l.MAC)
		if ctx.Err() != nil || l.Name != "*" && l.Name != "" || now.Before(s.next[mac]) {
			continue
		}
		s.next[mac] = now.Add(again)
		name := ask(net.JoinHostPort(l.IP, "5353"))
		if name == "" {
			continue
		}
		s.next[mac] = now.Add(renew)
		s.mu.Lock()
		if s.names[mac] != name && len(s.names) < maxKept {
			s.names[mac], changed = name, true
		}
		s.mu.Unlock()
	}
	if changed {
		s.save()
	}
}

func (s *Store) save() {
	if b, err := json.Marshal(s.Names()); err == nil {
		if os.WriteFile(s.path+".new", b, 0600) == nil {
			os.Rename(s.path+".new", s.path)
		}
	}
}

// ask sends the questions to one machine only and gives the best name of its
// answers. A machine that answers none of them costs a second.
func ask(address string) string {
	c, err := net.Dial("udp", address)
	if err != nil {
		return ""
	}
	defer c.Close()
	// And its host name, asked for by its address.
	asked := services
	if host, _, err := net.SplitHostPort(address); err == nil {
		if ip := net.ParseIP(host).To4(); ip != nil {
			asked = append(slices.Clip(asked), fmt.Sprintf("%d.%d.%d.%d.in-addr.arpa", ip[3], ip[2], ip[1], ip[0]))
		}
	}
	for _, name := range asked {
		if _, err := c.Write(question(name)); err != nil {
			return ""
		}
	}
	c.SetReadDeadline(time.Now().Add(time.Second))
	found := map[int]string{}
	b := make([]byte, 9000)
	for {
		n, err := c.Read(b)
		if err != nil {
			break
		}
		read(b[:n], found)
	}
	for rank := range byHost + 1 {
		if found[rank] != "" {
			return found[rank]
		}
	}
	return ""
}

func question(name string) []byte {
	b := []byte{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, label := range strings.Split(name, ".") {
		b = append(append(b, byte(len(label))), label...)
	}
	return append(b, 0, 0, typePTR, 0x80, 1) // answer to us alone
}

// labels reads a name of a DNS message, and tells where the next field starts.
// The message comes from anyone on the network.
func labels(b []byte, at int) (l []string, end int, ok bool) {
	for jumps := 0; at < len(b); {
		n := int(b[at])
		switch {
		case n == 0:
			if end == 0 {
				end = at + 1
			}
			return l, end, true
		case n&0xc0 == 0xc0:
			if at+1 >= len(b) || jumps > 20 {
				return nil, 0, false
			}
			if end == 0 {
				end = at + 2
			}
			at, jumps = int(binary.BigEndian.Uint16(b[at:])&0x3fff), jumps+1
		default:
			if n > 63 || at+1+n > len(b) || len(l) > 40 {
				return nil, 0, false
			}
			l, at = append(l, string(b[at+1:at+1+n])), at+1+n
		}
	}
	return nil, 0, false
}

// The ranks after the services: the model, then the host name.
var byModel, byHost = len(services), len(services) + 1

// read notes the names an answer carries, by the rank of where they stood.
// Google Cast gives the chosen name in a text record, the others in the name of
// the service itself; its model is the last resort.
func read(b []byte, found map[int]string) {
	if len(b) < 12 {
		return
	}
	count := func(i int) int { return int(binary.BigEndian.Uint16(b[i:])) }
	at := 12
	for range count(4) {
		_, end, ok := labels(b, at)
		if !ok {
			return
		}
		at = end + 4
	}
	for range count(6) + count(8) + count(10) {
		owner, end, ok := labels(b, at)
		if !ok || end+10 > len(b) {
			return
		}
		kind, size := count(end), count(end+8)
		data := end + 10
		if at = data + size; at > len(b) {
			return
		}
		service := strings.Join(owner, ".")
		switch kind {
		case typePTR:
			// _googlecast instances are serial numbers, not names.
			target, _, ok := labels(b, data)
			if ok && len(target) > 0 && strings.HasSuffix(strings.ToLower(service), ".in-addr.arpa") {
				note(found, byHost, target[0])
			}
			for rank, s := range services {
				if ok && rank > 0 && strings.EqualFold(service, s) && len(target) > 0 {
					note(found, rank, target[0])
				}
			}
		case typeTXT:
			if len(owner) < 2 || !strings.EqualFold(owner[1], "_googlecast") {
				continue
			}
			for i := data; i < at; {
				n := int(b[i])
				if i+1+n > at {
					break
				}
				if key, value, ok := strings.Cut(string(b[i+1:i+1+n]), "="); ok && key == "fn" {
					note(found, 0, value)
				} else if ok && key == "md" {
					note(found, byModel, value)
				}
				i += 1 + n
			}
		}
	}
}

// note keeps a name that is fit to be shown.
func note(found map[int]string, rank int, name string) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 63 || strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return
	}
	found[rank] = name
}
