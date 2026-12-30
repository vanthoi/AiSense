package web

import (
	"log"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"aisense/internal/engine"
	"aisense/internal/trace"
)

func (s *Server) journal(r *http.Request) (any, error) {
	source := r.PathValue("source")
	var units []string
	tag := ""
	if x := findService(source); x != nil {
		units, tag = x.Units, x.Tag
	}
	if id, ok := strings.CutPrefix(source, "plugin:"); ok {
		u, err := s.Plugins.Unit(id)
		if err != nil {
			return nil, err
		}
		units = []string{u}
	}
	// WireGuard is part of the kernel: what AiSense noted about it is its log.
	if source == "wireguard" {
		units = trace.Units
	}
	// What Linux itself says of the disk, the memory and the hardware.
	if source == "machine" {
		units = []string{}
	}
	if units == nil {
		return nil, httpError{404, "no such log"}
	}
	mins, _ := strconv.Atoi(r.URL.Query().Get("minutes"))
	mins = min(max(mins, 1), 10080)
	if source == "openvpn" { // connections to other servers have units of their own
		units = append(slices.Clone(units), "aisense-openvpn-client@*.service")
	}
	c, _ := s.Eng.Live()
	args := []string{"-n", strconv.Itoa(c.Logs.ShownLines()), trace.Priority(r.URL.Query().Get("level")),
		"--since=@" + strconv.FormatInt(time.Now().Add(-time.Duration(mins)*time.Minute).Unix(), 10)}
	for _, u := range units {
		args = append(args, "-u", u)
	}
	if source == "wireguard" {
		args = append(args, "--grep", "WireGuard: ")
	}
	if source == "machine" { // errors only: warnings are full of what the firewall blocked
		args = append(args, "-k", "-p", "err")
	}
	if tag != "" { // systemd reports starts and crashes of the program
		args = append(args, "-t", tag, "-t", "systemd")
	}
	out, err := trace.Read(args...)
	if err != nil {
		return nil, err
	}
	if !c.Logs.OldestFirst {
		slices.Reverse(out)
	}
	return out, nil
}

// The journal, then the text logs beside it: old copies and crash reports are
// deleted, files in use only emptied, so that their writers go on. $1 is where
// AiSense keeps its own. The journal's files are journalctl's business.
const clearAll = `journalctl --rotate --vacuum-time=1s || exit 1
journalctl --namespace=dnsmasq --rotate --vacuum-time=1s 2>/dev/null
rm -rf "$1/dnslog" /run/log/journal/*.dnsmasq/kept-* "$1"/log/logins.log*
find /var/log -type f ! -path '/var/log/journal/*' \( -name '*.gz' -o -name '*.xz' -o -name '*.old' -o -name '*.[0-9]' -o -name '*.[0-9][0-9]' \) -delete
find /var/log -type f ! -path '/var/log/journal/*' -exec truncate -s 0 {} +
find /var/crash -type f -delete 2>/dev/null
find "$1" -maxdepth 1 -type f -name '*.log' -delete`

// clearLogs empties every log of this machine. The sandbox cannot write them,
// so a unit of its own does it.
func (s *Server) clearLogs(r *http.Request) (any, error) {
	if err := engine.Exec("", "systemd-run", "--quiet", "--wait", "--collect", "--expand-environment=no", "/bin/sh", "-c", clearAll, "sh", filepath.Dir(s.SeenFile)); err != nil {
		return nil, err
	}
	s.Logs.Clear()
	log.Printf("logs cleared from %s", from(r))
	return true, nil
}
