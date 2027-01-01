// Package metrics remembers how busy the machine was, for the graphs: one value
// a minute for a week, and one an hour for a year.
package metrics

import (
	"cmp"
	"context"
	"encoding/gob"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

const (
	keepMinutes = 7 * 24 * 60
	keepHours   = 366 * 24
)

// Sample holds the averages of one minute or hour. Keys: cpu, cpu_user,
// cpu_system, cpu_irq, mem, disk, temp, states, procs, and by interface ID
// rx:, tx: (bytes a second), lat: (ms) and loss: (percent).
type Sample struct {
	T int64              `json:"t"` // Unix seconds
	V map[string]float64 `json:"v"`
	// Max is kept for an hour only: the highest minute in it.
	Max map[string]float64 `json:"-"`
}

// Stat sums up one value over a period.
type Stat struct {
	Min  float64 `json:"min"`
	Avg  float64 `json:"avg"`
	Max  float64 `json:"max"`
	Last float64 `json:"last"`
	P95  float64 `json:"p95"`
}

type Report struct {
	Samples []Sample        `json:"samples"`
	Stats   map[string]Stat `json:"stats"`
	Hourly  bool            `json:"hourly"` // each value is the average of an hour
}

type kept struct{ Minutes, Hours []Sample }

type Store struct {
	mu   sync.Mutex
	path string
	kept
}

// Open reads what was kept in path; a file that cannot be read starts afresh.
func Open(path string) *Store {
	s := &Store{path: path}
	if f, err := os.Open(path); err == nil {
		defer f.Close()
		if gob.NewDecoder(f).Decode(&s.kept) != nil {
			s.kept = kept{}
		}
	}
	// Hours saved without their highest get it from the minutes still there.
	for i, h := range s.Hours {
		if h.Max != nil {
			continue
		}
		from, _ := slices.BinarySearchFunc(s.Minutes, h.T, func(x Sample, t int64) int { return cmp.Compare(x.T, t) })
		to := from
		for to < len(s.Minutes) && s.Minutes[to].T < h.T+3600 {
			to++
		}
		if to > from {
			s.Hours[i].Max = highest(s.Minutes[from:to])
		}
	}
	return s
}

// highest is the largest of each key over the samples that have it.
func highest(l []Sample) map[string]float64 {
	m := map[string]float64{}
	for _, x := range l {
		for k, v := range x.V {
			if old, ok := m[k]; !ok || v > old {
				m[k] = v
			}
		}
	}
	return m
}

// mean averages each key over the samples that have it.
func mean(l []Sample) map[string]float64 {
	sum, n := map[string]float64{}, map[string]float64{}
	for _, x := range l {
		for k, v := range x.V {
			sum[k] += v
			n[k]++
		}
	}
	for k := range sum {
		sum[k] /= n[k]
	}
	return sum
}

// Add takes the values of one minute. The hour it falls in is kept up to date.
func (s *Store) Add(x Sample) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Minutes = append(s.Minutes, x)
	if n := len(s.Minutes) - keepMinutes; n > 0 {
		s.Minutes = s.Minutes[n:]
	}
	hour := x.T - x.T%3600
	i := len(s.Minutes)
	for i > 0 && s.Minutes[i-1].T >= hour {
		i--
	}
	h := Sample{T: hour, V: mean(s.Minutes[i:]), Max: highest(s.Minutes[i:])}
	if n := len(s.Hours); n > 0 && s.Hours[n-1].T == hour {
		s.Hours[n-1] = h
	} else {
		s.Hours = append(s.Hours, h)
	}
	if n := len(s.Hours) - keepHours; n > 0 {
		s.Hours = s.Hours[n:]
	}
}

// Since reports on the last d, with at most n samples.
func (s *Store) Since(now time.Time, d time.Duration, n int) Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	all, hourly := s.Minutes, d > 7*24*time.Hour
	if hourly {
		all = s.Hours
	}
	from := now.Add(-d).Unix()
	i := len(all)
	for i > 0 && all[i-1].T >= from {
		i--
	}
	l := all[i:]
	r := Report{Samples: []Sample{}, Stats: map[string]Stat{}, Hourly: hourly}
	values := map[string][]float64{}
	peak := map[string]float64{}
	for _, x := range l {
		for k, v := range x.V {
			values[k] = append(values[k], v)
			if m, ok := x.Max[k]; ok {
				v = m
			}
			if old, ok := peak[k]; !ok || v > old {
				peak[k] = v
			}
		}
	}
	for k, v := range values {
		st := Stat{Min: math.Inf(1), Max: peak[k], Last: v[len(v)-1]}
		for _, x := range v {
			st.Min, st.Avg = min(st.Min, x), st.Avg+x/float64(len(v))
		}
		sorted := slices.Clone(v)
		slices.Sort(sorted)
		st.P95 = sorted[(len(sorted)*95+99)/100-1]
		r.Stats[k] = st
	}
	step := max(1, (len(l)+n-1)/n)
	for k := 0; k < len(l); k += step {
		part := l[k:min(k+step, len(l))]
		r.Samples = append(r.Samples, Sample{T: part[len(part)-1].T, V: mean(part)})
	}
	return r
}

func (s *Store) save() {
	s.mu.Lock()
	c := kept{slices.Clone(s.Minutes), slices.Clone(s.Hours)}
	s.mu.Unlock()
	tmp := s.path + ".new"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err == nil {
		err = gob.NewEncoder(f).Encode(c)
		if e := f.Close(); err == nil {
			err = e
		}
		if err == nil {
			err = os.Rename(tmp, s.path)
		}
	}
	if err != nil {
		trace.Detail("the graphs are not saved: %v", err)
	}
}

// processes counts the programs that run.
func processes() (n float64) {
	l, _ := os.ReadDir("/proc")
	for _, d := range l {
		if _, err := strconv.Atoi(d.Name()); err == nil {
			n++
		}
	}
	return n
}

// Gateways gives the values of the gateway monitor, keys lat: and loss:.
type Gateways func() map[string]float64

// Loop takes a sample every minute until ctx ends.
func (s *Store) Loop(ctx context.Context, live func() *config.Config, gateways Gateways) {
	st := sysinfo.Read(live())
	before, last := st.Interfaces, time.Now()
	cpu := sysinfo.CPUShares()
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	defer s.save()
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			st = sysinfo.Read(live())
			sec := now.Sub(last).Seconds()
			user, system, irq := cpu()
			v := map[string]float64{"cpu": user + system + irq, "cpu_user": user, "cpu_system": system, "cpu_irq": irq,
				"mem": 100 * float64(st.MemUsed) / float64(max(st.MemTotal, 1)), "states": float64(st.States), "procs": processes(),
				"disk": 100 * float64(st.Machine.DiskUsed) / float64(max(st.Machine.DiskTotal, 1))}
			if st.Machine.Temp > 0 {
				v["temp"] = st.Machine.Temp
			}
			for _, i := range st.Interfaces {
				for _, o := range before {
					// A counter that began again is skipped.
					if o.ID == i.ID && i.RxBytes >= o.RxBytes && i.TxBytes >= o.TxBytes {
						v["rx:"+i.ID], v["tx:"+i.ID] = float64(i.RxBytes-o.RxBytes)/sec, float64(i.TxBytes-o.TxBytes)/sec
					}
				}
			}
			if gateways != nil {
				maps.Copy(v, gateways())
			}
			s.Add(Sample{T: now.Unix(), V: v})
			before, last = st.Interfaces, now
			if n%30 == 0 {
				s.save()
			}
		}
	}
}
