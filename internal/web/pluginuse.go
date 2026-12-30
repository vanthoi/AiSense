package web

import (
	"aisense/internal/snapshot"
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"aisense/internal/plugin"
	"aisense/internal/sysinfo"
)

// What a plugin takes of this machine, measured, so that the owner sees it
// before the firewall runs out.
type pluginUse struct {
	RAM  uint64 `json:"ram"`  // bytes now, 0 when it does not run
	Disk uint64 `json:"disk"` // bytes: its packages, files and data
}

// Tests replace these.
var (
	// installedPackages gives every installed package with its size in bytes.
	installedPackages = func() map[string]uint64 {
		out := map[string]uint64{}
		b, _ := exec.Command("dpkg-query", "-W", "-f=${Package} ${Installed-Size} ${Status}\n").Output()
		for _, l := range strings.Split(string(b), "\n") {
			if f := strings.Fields(l); len(f) == 5 && f[4] == "installed" {
				kib, _ := strconv.ParseUint(f[1], 10, 64)
				out[f[0]] = kib * 1024
			}
		}
		return out
	}
	unitMemory = func(unit string) uint64 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		b, _ := exec.CommandContext(ctx, "systemctl", "show", unit, "-p", "MemoryCurrent", "--value").Output()
		n, _ := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64) // "[not set]" when it does not run
		return n
	}
)

// brought remembers, per set of wanted packages, what installing them added:
// their libraries and data count too. It stays when a plugin is removed, as the
// packages do.
func (s *Server) broughtPath() string { return s.Plugins.State + ".packages" }

func (s *Server) brought() map[string][]string {
	m := map[string][]string{}
	if b, err := os.ReadFile(s.broughtPath()); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
}

// installForPluginCounted installs and notes what came.
func (s *Server) installForPluginCounted(r *http.Request, pkgs []string) error {
	before := installedPackages()
	if err := installForPlugin(r, slices.Clone(pkgs)); err != nil {
		return err
	}
	var came []string
	for p := range installedPackages() {
		if _, had := before[p]; !had {
			came = append(came, p)
		}
	}
	if len(came) > 0 {
		m, key := s.brought(), strings.Join(pkgs, " ")
		m[key] = append(m[key], came...)
		slices.Sort(m[key])
		m[key] = slices.Compact(m[key])
		b, _ := json.Marshal(m)
		return snapshot.WriteFile(s.broughtPath(), b, 0o600)
	}
	return nil
}

func dirSize(dir string) (n uint64) {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if i, err := d.Info(); err == nil {
				n += uint64(i.Size())
			}
		}
		return nil
	})
	return n
}

func (s *Server) pluginUses(l []plugin.View) map[string]pluginUse {
	out := map[string]pluginUse{}
	if len(l) == 0 {
		return out
	}
	have, came := installedPackages(), s.brought()
	for _, v := range l {
		id := v.Manifest.ID
		u := pluginUse{RAM: unitMemory(v.Unit)}
		pkgs := append(slices.Clone(v.Manifest.Packages), came[strings.Join(v.Manifest.Packages, " ")]...)
		slices.Sort(pkgs)
		for _, p := range slices.Compact(pkgs) {
			u.Disk += have[p]
		}
		u.Disk += dirSize(filepath.Join(s.Plugins.Dir, id)) + dirSize("/var/lib/aisense-plugin-"+id)
		out[id] = u
	}
	return out
}

// spare is what the machine has left.
func (s *Server) spare() pluginUse {
	st := sysinfo.Read(s.live())
	return pluginUse{RAM: st.MemTotal - min(st.MemUsed, st.MemTotal), Disk: st.Machine.DiskTotal - min(st.Machine.DiskUsed, st.Machine.DiskTotal)}
}
