package rescue

import (
	stdlog "log"
	"os"
	"path/filepath"

	"aisense/internal/snapshot"
)

func log(f string, a ...any) { stdlog.Printf(f, a...) }

// Root is where the system is; tests use another place.
var Root = "/"

func closedFile() string {
	return filepath.Join(Root, "run/systemd/network/00-aisense-closed.network")
}

func forwarding() []string {
	return []string{filepath.Join(Root, "proc/sys/net/ipv4/ip_forward"), filepath.Join(Root, "proc/sys/net/ipv6/conf/all/forwarding")}
}

// Close is for a start without any firewall rules: nothing is forwarded and
// WAN stays off, which needs no nft. The admin page can still be reached from
// inside. The file is in memory, so the next start tries again.
func Close() error {
	var first error
	keep := func(err error) {
		if first == nil {
			first = err
		}
	}
	for _, f := range forwarding() {
		keep(os.WriteFile(f, []byte("0"), 0o644))
	}
	keep(os.MkdirAll(filepath.Dir(closedFile()), 0o755))
	keep(snapshot.WriteFile(closedFile(), []byte("# No firewall rules could be loaded, so AiSense keeps WAN off.\n[Match]\nName=wan*\n\n[Link]\nActivationPolicy=always-down\nRequiredForOnline=no\n"), 0o644))
	return first
}

// Closed reports whether Close is in force.
func Closed() bool { _, err := os.Stat(closedFile()); return err == nil }

// Open ends Close. The caller has loaded the rules, and tells systemd-networkd.
func Open() error {
	if err := os.Remove(closedFile()); err != nil {
		return err
	}
	for _, f := range forwarding() {
		if err := os.WriteFile(f, []byte("1"), 0o644); err != nil {
			return err
		}
	}
	return nil
}
