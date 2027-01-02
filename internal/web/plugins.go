package web

import (
	"aisense/internal/trace"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"aisense/internal/plugin"
)

func (s *Server) pluginRoutes(api func(string, handler)) {
	m := s.Plugins
	api("GET /api/plugins", func(*http.Request) (any, error) {
		live, _ := s.Eng.Live()
		l := m.View()
		return map[string]any{"use": s.pluginUses(l), "spare": s.spare(), "plugins": l, "proposals": m.Proposals(), "permissions": plugin.Permissions, "core": m.Version, "catalog": m.Source(live.PluginCatalog)}, nil
	})
	api("POST /api/plugins/fetch", func(r *http.Request) (any, error) {
		var in struct{ URL string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		return m.Fetch(r.Context(), in.URL)
	})
	api("GET /api/plugins/catalog", func(r *http.Request) (any, error) {
		live, _ := s.Eng.Live()
		return m.Catalog(r.Context(), live.PluginCatalog)
	})
	api("POST /api/plugins/choose", func(r *http.Request) (any, error) {
		var in struct{ ID string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		live, _ := s.Eng.Live()
		return m.Choose(r.Context(), live.PluginCatalog, in.ID)
	})
	api("POST /api/plugins/upload", func(r *http.Request) (any, error) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		return m.Upload(b)
	})
	api("POST /api/plugins/install", func(r *http.Request) (any, error) {
		var in struct{ Token string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		return true, m.Install(in.Token, func(pkgs []string) error { return s.installForPluginCounted(r, pkgs) })
	})
	api("PUT /api/plugins/{id}/settings", func(r *http.Request) (any, error) {
		var v map[string]string
		if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
			return nil, err
		}
		return true, m.SetValues(r.PathValue("id"), v)
	})
	api("GET /api/plugins/install-log", func(r *http.Request) (any, error) {
		if !who(r).Admin {
			return nil, errViewOnly
		}
		return m.InstallLog(), nil
	})
	api("GET /api/plugins/{id}/page", func(r *http.Request) (any, error) {
		if m.Private(r.PathValue("id")) && !who(r).Admin {
			return nil, errViewOnly
		}
		return m.Page(r.PathValue("id"))
	})
	api("POST /api/plugins/{id}/action", func(r *http.Request) (any, error) {
		var in plugin.Action
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		log.Printf("plugin %.40q: button %.40q pressed on %.60q from %s", r.PathValue("id"), in.ID, in.Key, from(r))
		return true, m.Press(r.PathValue("id"), in)
	})
	api("POST /api/plugins/{id}/{verb}", func(r *http.Request) (any, error) {
		id := r.PathValue("id")
		log.Printf("plugin %.40q: %.20q from %s", id, r.PathValue("verb"), from(r))
		switch r.PathValue("verb") {
		case "enable":
			return true, m.SetEnabled(id, true)
		case "disable":
			return true, m.SetEnabled(id, false)
		case "remove":
			return true, m.Remove(id)
		}
		return nil, httpError{404, "no such action"}
	})
	api("POST /api/plugin-proposals/{id}/{verb}", func(r *http.Request) (any, error) {
		v := r.PathValue("verb")
		if v != "approve" && v != "reject" {
			return nil, httpError{404, "no such action"}
		}
		return true, m.Decide(r.PathValue("id"), v == "approve")
	})
}

// Tests replace these.
var (
	hasPackage = func(p string) bool {
		b, _ := exec.Command("dpkg-query", "-W", "-f=${Status}", p).Output()
		return string(b) == "install ok installed"
	}
	packageFiles = func(p string) []string {
		b, _ := exec.Command("dpkg-query", "-L", p).Output()
		return strings.Fields(string(b))
	}
)

// installForPlugin adds the packages a plugin needs and are not there yet. A
// package may come from a source the owner has added, so this is not limited to
// Ubuntu's. The services of the new packages are turned off: the plugin runs
// the programs itself, within its own rights.
func installForPlugin(r *http.Request, pkgs []string) error {
	pkgs = slices.DeleteFunc(pkgs, hasPackage)
	if len(pkgs) == 0 {
		return nil
	}
	if err := installFrom(r, false, 900, 600, pkgs...); err != nil {
		return err
	}
	for _, p := range pkgs {
		for _, f := range packageFiles(p) {
			if u := filepath.Base(f); strings.HasSuffix(u, ".service") && !strings.Contains(u, "@") && strings.HasSuffix(filepath.Dir(f), "/systemd/system") {
				if err := aptRun(40*time.Second, "", "systemd-run", "--quiet", "--wait", "--collect", "--property=RuntimeMaxSec=30", "systemctl", "disable", "--now", u); err != nil {
					trace.Warnf("turning off %s: %v", u, err)
				}
				aptRun(10*time.Second, "", "systemctl", "reset-failed", u)
			}
		}
	}
	return nil
}
