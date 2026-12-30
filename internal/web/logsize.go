package web

import (
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"aisense/internal/trace"
)

// logSize is how much of the disk the logs take now.
type logSize struct {
	Journal  int64     `json:"journal"` // the system log on the disk
	RAM      int64     `json:"ram"`     // of the system log, held in RAM and lost at a restart
	Firewall int64     `json:"firewall"`
	Other    int64     `json:"other"` // other files in /var/log
	Limit    int64     `json:"limit"` // what the system log may grow to
	Auto     bool      `json:"auto"`  // the limit is the system's own
	Oldest   time.Time `json:"oldest,omitzero"`
}

// diskUse adds up the room taken by the files under dir. What cannot be read is
// left out.
func diskUse(dir, skip string) (sum int64) {
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case path == skip:
			return fs.SkipDir
		case !d.Type().IsRegular():
			return nil
		}
		if i, err := d.Info(); err == nil {
			if st, ok := i.Sys().(*syscall.Stat_t); ok {
				sum += st.Blocks * 512 // some files have holes
			}
		}
		return nil
	})
	return
}

// journalLimit is what journald chooses by itself: a tenth of the file system,
// 4 GB at most.
func journalLimit(fileSystem int64) int64 { return min(fileSystem/10, 4<<30) }

func (s *Server) logSizes(r *http.Request) (any, error) {
	c, _ := s.Eng.Live()
	out := logSize{
		Journal: diskUse("/var/log/journal", ""),
		RAM:     diskUse("/run/log/journal", ""),
		Other:   diskUse("/var/log", "/var/log/journal"),
		Limit:   int64(c.Logs.MaxMB) << 20,
	}
	if s.Logs != nil && s.Logs.Log != nil { // the firewall log
		out.Firewall = diskUse(s.Logs.Log.Dir, "")
	}
	var st syscall.Statfs_t
	if out.Limit == 0 && syscall.Statfs("/var/log", &st) == nil {
		out.Limit, out.Auto = journalLimit(int64(st.Blocks)*int64(st.Bsize)), true
	}
	// "+1" is the first line kept.
	if first, err := trace.Read("-n", "+1"); err != nil {
		trace.Detail("the oldest line of the log: %v", err)
	} else if len(first) > 0 && !strings.HasPrefix(first[0].Text, "-- ") {
		out.Oldest = first[0].Time
	}
	return out, nil
}
