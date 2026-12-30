package plugin

import (
	"aisense/internal/snapshot"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aisense/internal/trace"
)

const installLogSize = 200 << 10

func (m *Manager) installLog() string {
	return filepath.Join(filepath.Dir(m.State), "plugin-install.log")
}

// InstallLog is what happened at the last installations and updates of plugins.
func (m *Manager) InstallLog() string {
	b, _ := os.ReadFile(m.installLog())
	return string(b)
}

// system names the Ubuntu this runs on.
func system() string {
	b, _ := os.ReadFile("/etc/os-release")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return "unknown system"
}

func (m *Manager) noteInstall(p *Preview, began time.Time, step string, failed error) {
	const at = "2006-01-02 15:04:05"
	b := &strings.Builder{}
	fmt.Fprintf(b, "%s  %s %s  (AiSense %s, %s)\n", began.Format(at), p.Manifest.ID, p.Manifest.Version, m.Version, system())
	if failed == nil {
		b.WriteString("  installed\n")
	} else {
		fmt.Fprintf(b, "  FAILED while %s\n  %s\n", step, strings.ReplaceAll(strings.TrimSpace(failed.Error()), "\n", "\n  "))
		var d interface{ Detail() string }
		if errors.As(failed, &d) {
			fmt.Fprintf(b, "  the program said:\n    %s\n", strings.ReplaceAll(strings.TrimSpace(d.Detail()), "\n", "\n    "))
		}
		trace.Errorf("plugin %s: failed while %s", p.Manifest.ID, step)
		// What the plugin itself wrote; it is gone from the page once removed.
		lines, err := trace.Read("-u", (&installed{Manifest: p.Manifest}).unit(), "--since=@"+strconv.FormatInt(began.Unix(), 10), "-n", "60")
		if err == nil && len(lines) > 0 {
			b.WriteString("  what the plugin and the system wrote:\n")
			for _, l := range lines {
				fmt.Fprintf(b, "    %s  %s\n", l.Time.Format(at), l.Text)
			}
		}
	}
	all := m.InstallLog() + b.String()
	if len(all) > installLogSize {
		all = all[len(all)-installLogSize:]
	}
	if err := snapshot.WriteFile(m.installLog(), []byte(all), 0o600); err != nil {
		trace.Errorf("plugin installation log: %v", err)
	}
}
