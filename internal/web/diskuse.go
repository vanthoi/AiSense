package web

import (
	"context"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"aisense/internal/engine"
)

// What the disk of the system holds, so that a small one never fills up with
// nobody knowing what did it.

type diskPart struct {
	ID    string `json:"id"`
	Bytes int64  `json:"bytes"`
}

type diskParts struct {
	Total int64      `json:"total"`
	Used  int64      `json:"used"`
	Free  int64      `json:"free"`
	Parts []diskPart `json:"parts"` // they add up to Used
}

// The order matters: du counts a file once, under the first name it meets, so a
// folder inside another is named before it.
const measure = `du -xsk /swap.img /swapfile /usr/lib/modules /usr/lib/firmware /usr/src /var/cache/apt /var/lib/apt /var/log /var/lib/aisense/log /var/lib/aisense /home /root /usr /var 2>/dev/null; true`

var diskOf = map[string]string{
	"/swap.img": "swap", "/swapfile": "swap",
	"/usr/lib/modules": "kernel", "/usr/lib/firmware": "kernel", "/usr/src": "kernel",
	"/var/cache/apt": "packages", "/var/lib/apt": "lists",
	"/var/log": "logs", "/var/lib/aisense/log": "logs",
	"/var/lib/aisense": "aisense", "/home": "home", "/root": "home",
	"/usr": "system", "/var": "system",
}

// splitDisk sorts the output of measure; what none of the folders holds is
// "other", so that nothing is left out of the sum.
func splitDisk(out string, used int64) []diskPart {
	sum := map[string]int64{}
	var counted int64
	for _, l := range strings.Split(out, "\n") {
		n, path, ok := strings.Cut(l, "\t")
		k, err := strconv.ParseInt(n, 10, 64)
		if id := diskOf[path]; ok && err == nil && id != "" {
			sum[id] += k << 10
			counted += k << 10
		}
	}
	sum["other"] = max(used-counted, 0)
	parts := []diskPart{}
	for _, id := range []string{"swap", "system", "kernel", "packages", "lists", "logs", "aisense", "home", "other"} {
		parts = append(parts, diskPart{id, sum[id]})
	}
	return parts
}

func (s *Server) diskUsage(r *http.Request) (any, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err != nil {
		return nil, err
	}
	// Outside the sandbox, which cannot see every folder.
	ctx, end := context.WithTimeout(r.Context(), time.Minute)
	defer end()
	out, err := exec.CommandContext(ctx, "systemd-run", "--quiet", "--wait", "--collect", "--pipe", "/bin/sh", "-c", measure).Output()
	if err != nil {
		return nil, err
	}
	size := int64(st.Bsize)
	d := diskParts{Total: int64(st.Blocks) * size, Used: int64(st.Blocks-st.Bfree) * size, Free: int64(st.Bavail) * size}
	d.Parts = splitDisk(string(out), d.Used)
	return d, nil
}

// cleanPackages deletes the packages fetched by apt and installed since.
func (s *Server) cleanPackages(r *http.Request) (any, error) {
	if err := engine.Exec("", "systemd-run", "--quiet", "--wait", "--collect", "apt-get", "clean"); err != nil {
		return nil, err
	}
	log.Printf("downloaded packages deleted by %s", from(r))
	return true, nil
}
