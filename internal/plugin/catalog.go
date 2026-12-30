package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// A catalog is the list of plugins someone publishes, a file named
// plugins.json: the admin picks from it instead of typing addresses.

// Entry is one plugin of a catalog.
type Entry struct {
	ID           string                       `json:"id"`
	Name         string                       `json:"name"`
	Version      string                       `json:"version"`
	Description  string                       `json:"description"`
	MinCore      string                       `json:"min_core"`
	MaxCore      string                       `json:"max_core,omitempty"`
	URL          string                       `json:"url"`
	SHA256       string                       `json:"sha256"`
	Translations map[string]map[string]string `json:"translations,omitempty"`
	// What an installed plugin shows, so it is known before installing.
	Author      string   `json:"author,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	MemoryMB    int      `json:"memory_mb,omitempty"`
	Packages    []string `json:"packages,omitempty"`
	Installed   string   `json:"installed,omitempty"` // filled in here
}

type catalog struct {
	Plugins []Entry `json:"plugins"`
}

const (
	CatalogFile   = "plugins.json"
	packageSuffix = ".aisense.tar.gz"
	maxCatalog    = 2 << 20
	fromList      = "catalog:"
)

// catalogURL: "owner/repository" means the file at the top of that repository.
func catalogURL(source string) string {
	if !strings.Contains(source, "://") {
		return "https://raw.githubusercontent.com/" + source + "/HEAD/" + CatalogFile
	}
	return source
}

// Source is the list to use: the admin's, or else the published one.
func (m *Manager) Source(configured string) string {
	if configured != "" {
		return configured
	}
	return m.Published
}

// Catalog lists the plugins of the source that fit this AiSense.
func (m *Manager) Catalog(ctx context.Context, source string) ([]Entry, error) {
	if source = m.Source(source); source == "" {
		return []Entry{}, nil
	}
	u := catalogURL(source)
	if !strings.HasPrefix(u, "https://") {
		return nil, errors.New("the address must start with https://")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	b, err := m.fetch.get(ctx, u, maxCatalog)
	if st := httpStatus(0); errors.As(err, &st) && int(st) == 404 {
		return []Entry{}, nil // nothing published yet
	}
	if err != nil {
		return nil, err
	}
	var c catalog
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("the plugin list is not valid: %w", err)
	}
	out := []Entry{}
	for _, e := range c.Plugins {
		fits := Manifest{API: 1, MinCore: e.MinCore, MaxCore: e.MaxCore} // the API is checked with the package
		if !reID.MatchString(e.ID) || !reSemver.MatchString(e.Version) || !reSemver.MatchString(e.MinCore) || e.Name == "" || len(e.Name) > 60 ||
			len(e.Description) > 500 || !strings.HasPrefix(e.URL, "https://") || len(e.SHA256) != 64 || fits.Compatible(m.Version) != nil || len(e.Author) > 100 || len(e.Permissions) > 20 || len(e.Packages) > 30 || e.MemoryMB < 0 || len(out) >= 500 {
			continue
		}
		e.SHA256, e.Installed = strings.ToLower(e.SHA256), ""
		if p, err := m.get(e.ID); err == nil {
			e.Installed = p.Manifest.Version
		}
		out = append(out, e)
	}
	return out, nil
}

// Choose is Fetch for a plugin of the catalog: the download must be exactly
// the package the list names.
func (m *Manager) Choose(ctx context.Context, source, id string) (*Preview, error) {
	list, err := m.Catalog(ctx, source)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(list, func(e Entry) bool { return e.ID == id })
	if i < 0 {
		return nil, errors.New("there is no such plugin")
	}
	e := list[i]
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	b, file, _, err := m.fetch.fetch(ctx, e.URL)
	if err != nil {
		return nil, err
	}
	if sum(b) != e.SHA256 {
		return nil, errors.New("the SHA-256 checksum does not match: the file is damaged or was changed")
	}
	// The list is where updates come from, not this file, whose name carries
	// the version.
	p, err := m.preview(b, fromList+catalogURL(m.Source(source)), file, true)
	if err == nil && p.Manifest.ID != e.ID {
		return nil, errors.New("the package is another plugin than the list says")
	}
	return p, err
}

// WriteCatalog makes plugins.json for the packages of a directory, which will
// be downloadable under base.
func WriteCatalog(dir, base string) (int, error) {
	if !strings.HasPrefix(base, "https://") {
		return 0, errors.New("the address must start with https://")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*"+packageSuffix))
	if err != nil {
		return 0, err
	}
	c := catalog{Plugins: []Entry{}}
	at := map[string]int{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return 0, err
		}
		m, err := Check(b)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", filepath.Base(f), err)
		}
		e := Entry{ID: m.ID, Name: m.Name, Version: m.Version, Description: m.Description, MinCore: m.MinCore, MaxCore: m.MaxCore,
			URL: strings.TrimSuffix(base, "/") + "/" + filepath.Base(f), SHA256: sum(b), Translations: map[string]map[string]string{},
			Author: m.Author, Permissions: m.Permissions, MemoryMB: m.MemoryMB, Packages: m.Packages}
		if e.MemoryMB == 0 {
			e.MemoryMB = 256 // the limit then; also tells the page that the list says these things
		}
		for lang, texts := range m.Translations { // only what the list shows
			for _, s := range []string{m.Name, m.Description} {
				if to := texts[s]; to != "" {
					if e.Translations[lang] == nil {
						e.Translations[lang] = map[string]string{}
					}
					e.Translations[lang][s] = to
				}
			}
		}
		if i, ok := at[m.ID]; !ok { // of several versions, the newest
			at[m.ID] = len(c.Plugins)
			c.Plugins = append(c.Plugins, e)
		} else if compare(e.Version, c.Plugins[i].Version) > 0 {
			c.Plugins[i] = e
		}
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return 0, err
	}
	return len(c.Plugins), os.WriteFile(filepath.Join(dir, CatalogFile), append(b, '\n'), 0o644)
}
