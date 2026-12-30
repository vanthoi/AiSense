package activity

import (
	"fmt"
	"slices"
	"time"
)

// Signs that a device may be doing what nobody asked of it, over the last
// hour. They are signs only: a backup of photos or file sharing looks alike.
const (
	defaultUploadMB = 1000 // sent in an hour
	manyUnnamed     = 200  // addresses without a name in an hour
	window          = time.Hour
	warningsKept    = 50
)

// Warning is one such sign.
type Warning struct {
	Time time.Time `json:"time"`
	MAC  string    `json:"mac"`
	What string    `json:"what"` // upload | addresses
	N    uint64    `json:"n"`    // megabytes, or addresses
}

// Text says it for a person, about the device by the name given.
func (w Warning) Text(name string) string {
	if w.What == "upload" {
		return fmt.Sprintf("The device %s sent %d MB to the Internet within an hour: check it", name, w.N)
	}
	return fmt.Sprintf("The device %s talked to %d addresses without a name within an hour: check it", name, w.N)
}

// lately is what a device did in the last hour, minute by minute.
type lately struct {
	up      map[int64]uint64
	unnamed map[string]int64 // address -> minute last seen
}

// Warnings lists the signs seen, the newest first.
func (s *Store) Warnings() []Warning {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.d.Warnings)
	slices.Reverse(out)
	return out
}

// Limit is the upload that warns, in MB an hour; below 0 nothing warns.
func (s *Store) Limit() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.UploadMB == 0 {
		return defaultUploadMB
	}
	return s.d.UploadMB
}

// SetLimit changes it; below 0 turns the warnings off.
func (s *Store) SetLimit(mb int) error {
	s.mu.Lock()
	s.d.UploadMB = max(-1, min(mb, 1_000_000))
	s.dirty = true
	s.mu.Unlock()
	return s.save()
}

// watch notes what a device sent and where, and warns once a day of each sign.
// The caller holds the lock.
func (s *Store) watch(mac string, up uint64, unnamed []string, now time.Time) {
	limit := s.d.UploadMB
	if limit == 0 {
		limit = defaultUploadMB
	}
	if limit < 0 {
		return
	}
	if s.hour == nil {
		s.hour = map[string]*lately{}
	}
	l := s.hour[mac]
	if l == nil {
		if len(s.hour) >= maxDevices {
			return
		}
		l = &lately{map[int64]uint64{}, map[string]int64{}}
		s.hour[mac] = l
	}
	minute := now.Unix() / 60
	first := minute - int64(window/time.Minute)
	l.up[minute] += up
	for _, ip := range unnamed {
		if _, ok := l.unnamed[ip]; ok || len(l.unnamed) < 2*manyUnnamed {
			l.unnamed[ip] = minute
		}
	}
	var sent uint64
	for m, n := range l.up {
		if m <= first {
			delete(l.up, m)
		} else {
			sent += n
		}
	}
	for ip, m := range l.unnamed {
		if m <= first {
			delete(l.unnamed, ip)
		}
	}
	warn := func(what string, n uint64) {
		day := now.Format(time.DateOnly)
		if slices.ContainsFunc(s.d.Warnings, func(w Warning) bool {
			return w.MAC == mac && w.What == what && w.Time.In(now.Location()).Format(time.DateOnly) == day
		}) {
			return
		}
		s.d.Warnings = append(s.d.Warnings, Warning{now, mac, what, n})
		s.d.Warnings = s.d.Warnings[max(0, len(s.d.Warnings)-warningsKept):]
		s.dirty = true
	}
	if mb := sent / 1_000_000; mb >= uint64(limit) {
		warn("upload", mb)
	}
	if len(l.unnamed) >= manyUnnamed {
		warn("addresses", uint64(len(l.unnamed)))
	}
}
