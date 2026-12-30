// Package dnslog keeps the log of dnsmasq, its lines about addresses and
// blocked names, in a part of the journal that lives in memory: written line by
// line to a disk, the journal rewrites tens of kilobytes for every line. A
// packed copy goes to disk once an hour and when AiSense ends, and comes back
// after the machine starts again. A power cut loses what came since.
package dnslog

import (
	"cmp"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"aisense/internal/trace"
)

// Namespace is the part of the journal dnsmasq writes to.
const Namespace = "dnsmasq"

const (
	most     = 32 << 20 // what is kept, unpacked; the namespace is capped at this too
	restored = "kept-"
)

// Keeper moves the log between memory and disk.
type Keeper struct {
	Live  string // the directory of the namespace under /run/log/journal
	Saved string // where the packed copy is
}

// New gives the keeper of this machine; state is where AiSense keeps its own.
func New(state string) *Keeper {
	id, _ := os.ReadFile("/etc/machine-id")
	return &Keeper{filepath.Join("/run/log/journal", strings.TrimSpace(string(id))+"."+Namespace), filepath.Join(state, "dnslog")}
}

// Loop saves the log every hour and at the end.
func (k *Keeper) Loop(ctx context.Context) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-t.C:
		case <-ctx.Done():
		}
		if err := k.Save(); err != nil {
			trace.Warnf("the log of DNS and DHCP could not be saved: %v", err)
		}
		if ctx.Err() != nil {
			return
		}
	}
}

type file struct {
	path string
	at   time.Time
	size int64
}

func files(pattern string) (l []file) {
	names, _ := filepath.Glob(pattern)
	for _, n := range names {
		if st, err := os.Stat(n); err == nil && st.Mode().IsRegular() {
			l = append(l, file{n, st.ModTime(), st.Size()})
		}
	}
	slices.SortFunc(l, func(a, b file) int { return cmp.Or(b.at.Compare(a.at), strings.Compare(a.path, b.path)) })
	return l
}

// Save packs the newest files of the namespace in place of the copy before. A
// namespace with nothing in it leaves that copy alone.
func (k *Keeper) Save() error {
	live := files(filepath.Join(k.Live, "*.journal"))
	if len(live) == 0 {
		return nil
	}
	next := k.Saved + ".new"
	os.RemoveAll(next)
	if err := os.MkdirAll(next, 0o700); err != nil {
		return err
	}
	var total int64
	for i, f := range live {
		if total += f.size; total > most && i > 0 {
			break
		}
		// Under a name journald does not use, so that it never clashes with the
		// files it writes; the time tells them apart.
		to := filepath.Join(next, fmt.Sprintf("%s%d.journal.gz", restored, f.at.UnixNano()))
		if err := copyFile(to, f.path, true); err != nil {
			return err
		}
		os.Chtimes(to, f.at, f.at)
	}
	if err := os.RemoveAll(k.Saved); err != nil {
		return err
	}
	return os.Rename(next, k.Saved)
}

// Restore puts the saved files back, once after each start of the machine.
func (k *Keeper) Restore() error {
	if len(files(filepath.Join(k.Live, restored+"*.journal"))) > 0 {
		return nil
	}
	saved := files(filepath.Join(k.Saved, restored+"*.journal.gz"))
	if len(saved) == 0 {
		return nil
	}
	if err := os.MkdirAll(k.Live, 0o755); err != nil {
		return err
	}
	for _, f := range saved {
		to := filepath.Join(k.Live, strings.TrimSuffix(filepath.Base(f.path), ".gz"))
		if err := copyFile(to, f.path, false); err != nil {
			return err
		}
		os.Chtimes(to, f.at, f.at)
	}
	return nil
}

// copyFile packs from into to, or unpacks it.
func copyFile(to, from string, pack bool) (err error) {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o640)
	if err != nil {
		return err
	}
	defer func() {
		if e := out.Close(); err == nil {
			err = e
		}
	}()
	if pack {
		z := gzip.NewWriter(out)
		if _, err = io.Copy(z, in); err != nil {
			return err
		}
		return z.Close()
	}
	z, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, io.LimitReader(z, 2*most))
	return err
}
