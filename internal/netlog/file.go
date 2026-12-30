package netlog

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"aisense/internal/trace"
)

// The firewall log is a plain text file of its own: a line is added at the end
// and nothing else is written. When it is full it is put aside as filter.log.1,
// and so on; the oldest are removed.

const (
	fileName = "filter.log"
	partSize = 16 << 20
	// DefaultLimit holds several days of a busy home or office.
	DefaultLimit = 512 << 20
)

type File struct {
	Dir string
	// Keep tells how much to hold: bytes in all, and days (0 for any age).
	Keep func() (int64, int)
	// Every tells how long a line may wait in memory, nil for 5 seconds.
	Every func() time.Duration

	mu   sync.Mutex
	f    *os.File
	w    *bufio.Writer
	size int64
	bad  bool
}

func (l *File) path(n int) string {
	if n == 0 {
		return filepath.Join(l.Dir, fileName)
	}
	return filepath.Join(l.Dir, fmt.Sprintf("%s.%d", fileName, n))
}

func (l *File) open() error {
	if l.f != nil {
		return nil
	}
	if err := os.MkdirAll(l.Dir, 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path(0), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	i, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	l.f, l.w, l.size = f, bufio.NewWriterSize(f, 64<<10), i.Size()
	return nil
}

// Add appends one line. It reaches the disk with the next Flush.
func (l *File) Add(t time.Time, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	err := l.open()
	if err == nil {
		var n int
		n, err = fmt.Fprintf(l.w, "%s %s\n", t.UTC().Format(time.RFC3339Nano), msg)
		l.size += int64(n)
	}
	if err == nil && l.size >= partSize {
		err = l.turn()
	}
	l.report(err)
}

// report says once that the log cannot be written.
func (l *File) report(err error) {
	if err != nil && !l.bad {
		trace.Errorf("the firewall log cannot be written: %v", err)
	}
	if err != nil && l.f != nil {
		l.f.Close()
		l.f, l.w = nil, nil
	}
	l.bad = err != nil
}

func (l *File) close() error {
	if l.f == nil {
		return nil
	}
	err := l.w.Flush()
	if e := l.f.Close(); err == nil {
		err = e
	}
	l.f, l.w = nil, nil
	return err
}

// turn puts the full file aside and removes what is over the limit.
func (l *File) turn() error {
	if err := l.close(); err != nil {
		return err
	}
	last := 0
	for {
		if _, err := os.Stat(l.path(last + 1)); err != nil {
			break
		}
		last++
	}
	for n := last; n >= 0; n-- {
		if err := os.Rename(l.path(n), l.path(n+1)); err != nil {
			return err
		}
	}
	l.trim(last + 1)
	return nil
}

func (l *File) trim(last int) {
	limit, days := int64(DefaultLimit), 0
	if l.Keep != nil {
		limit, days = l.Keep()
	}
	var sum int64
	for n := 1; n <= last; n++ {
		i, err := os.Stat(l.path(n))
		if err != nil {
			continue
		}
		sum += i.Size()
		if sum > limit || days > 0 && time.Since(i.ModTime()) > time.Duration(days)*24*time.Hour {
			os.Remove(l.path(n))
		}
	}
}

func (l *File) every() time.Duration {
	if l.Every == nil {
		return 5 * time.Second
	}
	return l.Every()
}

// Flush writes what was added.
func (l *File) Flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f != nil {
		l.report(l.w.Flush())
	}
}

// Clear removes every part.
func (l *File) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.close()
	all, _ := filepath.Glob(filepath.Join(l.Dir, fileName+"*"))
	for _, p := range all {
		os.Remove(p)
	}
}

// Last returns the newest lines kept, oldest first, at most max of them.
func (l *File) Last(max int) (out []Line) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for n := 0; len(out) < max; n++ {
		b, err := os.ReadFile(l.path(n))
		if err != nil {
			if n == 0 {
				continue // only just turned
			}
			break
		}
		var part []Line
		for _, s := range strings.Split(string(b), "\n") {
			at, msg, ok := strings.Cut(s, " ")
			if t, err := time.Parse(time.RFC3339Nano, at); ok && err == nil {
				part = append(part, Line{t, msg})
			}
		}
		out = append(part, out...)
	}
	if len(out) > max {
		out = out[len(out)-max:]
	}
	return out
}

// Line is one line of the log.
type Line struct {
	Time time.Time
	Msg  string
}
