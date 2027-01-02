// Package guests remembers which devices were seen in the own networks and what
// the admin made of each: one of the house, a guest, or blocked.
package guests

import (
	"encoding/json"
	"errors"
	"maps"
	"net"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	Home    = "home"
	New     = "new" // seen, not looked at yet; nothing is held back
	Guest   = "guest"
	Blocked = "blocked"

	most = 4000
)

// Device is one hardware address.
type Device struct {
	MAC    string    `json:"mac"`
	Status string    `json:"status"`
	Name   string    `json:"name,omitempty"`  // given by the admin
	Heard  string    `json:"heard,omitempty"` // the name it gave itself
	First  time.Time `json:"first"`
	Last   time.Time `json:"last"`
}

// Random reports whether the address was made up by the device, as phones do.
func (d Device) Random() bool {
	m, err := net.ParseMAC(d.MAC)
	return err == nil && m[0]&2 != 0
}

// Seen is a device that is there now.
type Seen struct {
	MAC, Name string
	IPs       []string
}

type data struct {
	// Since is when watching began; what was there then is of the house.
	Since   time.Time          `json:"since,omitzero"`
	Devices map[string]*Device `json:"devices"`
}

// Store keeps the devices in a file.
type Store struct {
	mu    sync.Mutex
	path  string
	d     data
	ips   map[string][]string
	dirty bool
	saved time.Time
}

// Open reads what was kept.
func Open(path string) *Store {
	s := &Store{path: path}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &s.d)
	}
	if s.d.Devices == nil {
		s.d.Devices = map[string]*Device{}
	}
	return s
}

func clean(mac string) (string, bool) {
	m, err := net.ParseMAC(mac)
	if err != nil || len(m) != 6 || m[0]&1 != 0 {
		return "", false
	}
	return m.String(), true
}

// Watch takes what is there now. known are devices that were seen before
// watching began. It returns the devices that are new and whether the rules
// have to be made again.
func (s *Store) Watch(now time.Time, there []Seen, known []string, auto bool, forgetDays int) (fresh []Device, changed bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	baseline := s.d.Since.IsZero()
	ips := map[string][]string{}
	add := func(mac, status string) *Device {
		if len(s.d.Devices) >= most {
			return nil
		}
		d := &Device{MAC: mac, Status: status, First: now, Last: now}
		s.d.Devices[mac] = d
		s.dirty = true
		return d
	}
	if baseline {
		s.d.Since, s.dirty = now, true
		for _, m := range known {
			if m, ok := clean(m); ok && s.d.Devices[m] == nil {
				add(m, Home)
			}
		}
	}
	for _, x := range there {
		mac, ok := clean(x.MAC)
		if !ok {
			continue
		}
		d := s.d.Devices[mac]
		if d == nil {
			status := Home
			if !baseline {
				status = New
				if auto {
					status = Guest
				}
			}
			if d = add(mac, status); d == nil {
				continue
			}
			d.Heard = x.Name
			if !baseline {
				fresh = append(fresh, *d)
				changed = changed || status == Guest
			}
		}
		if x.Name != "" && x.Name != "*" && x.Name != d.Heard {
			d.Heard, s.dirty = x.Name, true
		}
		if now.Sub(d.Last) >= time.Minute {
			d.Last, s.dirty = now, true
		}
		ips[mac] = append(ips[mac], x.IPs...)
	}
	for mac, l := range ips {
		slices.Sort(l)
		ips[mac] = slices.Compact(l)
		if d := s.d.Devices[mac]; d.Status == Guest && !slices.Equal(ips[mac], s.ips[mac]) {
			changed = true
		}
	}
	// One away keeps the addresses it had: it may only be silent.
	for mac, l := range s.ips {
		if ips[mac] == nil {
			ips[mac] = l
		}
	}
	s.ips = ips
	if forgetDays > 0 { // never one of the house: it would come back as new
		for mac, d := range s.d.Devices {
			if (d.Status == Guest || d.Status == New) && now.Sub(d.Last) > time.Duration(forgetDays)*24*time.Hour {
				delete(s.d.Devices, mac)
				delete(s.ips, mac)
				s.dirty, changed = true, changed || d.Status == Guest
			}
		}
	}
	// The time last seen alone is not worth a write each minute.
	if len(fresh) > 0 || baseline || now.Sub(s.saved) > 10*time.Minute {
		err = s.save(now)
	}
	return fresh, changed, err
}

// Stop forgets when watching began: what comes while it is off is not new.
func (s *Store) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Since.IsZero() {
		return nil
	}
	s.d.Since, s.dirty = time.Time{}, true
	return s.save(time.Now())
}

func (s *Store) save(now time.Time) error {
	if !s.dirty {
		return nil
	}
	b, err := json.Marshal(s.d)
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path+".new", b, 0600); err != nil {
		return err
	}
	s.dirty, s.saved = false, now
	return os.Rename(s.path+".new", s.path)
}

// Set changes what a device is: a status, or "forget". A nil name keeps it.
func (s *Store) Set(mac, status string, name *string) error {
	mac, ok := clean(mac)
	if !ok {
		return errors.New("that is not a MAC address")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.d.Devices[mac]
	if d == nil && (status == Blocked || status == Guest) { // one of the guest network, which is not watched
		d = &Device{MAC: mac, First: time.Now(), Last: time.Now()}
		s.d.Devices[mac] = d
	}
	if d == nil {
		return errors.New("that device is not known")
	}
	switch status {
	case "":
	case Home, Guest, Blocked:
		d.Status = status
	case "forget":
		delete(s.d.Devices, mac)
	default:
		return errors.New("unknown status")
	}
	if name != nil {
		d.Name = strings.TrimSpace(*name)
		if len(d.Name) > 60 {
			d.Name = d.Name[:60]
		}
	}
	s.dirty = true
	return s.save(time.Now())
}

// List gives every device, the latest seen first.
func (s *Store) List() []Device {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Device{}
	for _, d := range s.d.Devices {
		out = append(out, *d)
	}
	slices.SortFunc(out, func(a, b Device) int {
		if c := b.Last.Compare(a.Last); c != 0 {
			return c
		}
		return strings.Compare(a.MAC, b.MAC)
	})
	return out
}

// IPs are the addresses a device had when last seen.
func (s *Store) IPs(mac string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.ips[mac])
}

// Members are the guests, their addresses, and the blocked devices. It must
// not call anything: the engine asks while it holds its lock.
func (s *Store) Members() (guests, addresses, blocked []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, mac := range slices.Sorted(maps.Keys(s.d.Devices)) {
		switch s.d.Devices[mac].Status {
		case Guest:
			guests = append(guests, mac)
			addresses = append(addresses, s.ips[mac]...)
		case Blocked:
			blocked = append(blocked, mac)
		}
	}
	return guests, addresses, blocked
}

// Export gives what a backup keeps: what the admin made of the devices. The
// times are left out, so that a backup changes only when a choice does.
func (s *Store) Export() []Device {
	out := []Device{}
	for _, d := range s.List() {
		if d.Status != New {
			out = append(out, Device{MAC: d.MAC, Status: d.Status, Name: d.Name, Heard: d.Heard})
		}
	}
	slices.SortFunc(out, func(a, b Device) int { return strings.Compare(a.MAC, b.MAC) })
	return out
}

// Import takes the devices of a backup; one already known is set as it says.
func (s *Store) Import(l []Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range l {
		mac, ok := clean(d.MAC)
		if !ok || !slices.Contains([]string{Home, New, Guest, Blocked}, d.Status) || len(s.d.Devices) >= most {
			continue
		}
		d.MAC = mac
		d.First, d.Last = time.Now(), time.Now()
		s.d.Devices[mac] = &d
	}
	s.dirty = true
	return s.save(time.Now())
}
