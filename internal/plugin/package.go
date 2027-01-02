// Package plugin installs third-party extensions from a release address and
// runs them as isolated services. A plugin is untrusted: it gets its own user,
// no privileges, only the permissions the admin saw and accepted, and it can
// suggest rule changes but never apply them.
package plugin

import (
	"aisense/internal/compile"
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/i18n"
)

const (
	APIVersion  = 1
	Extension   = ".aisense.tar.gz"
	MaxArchive  = 64 << 20
	maxUnpacked = 256 << 20
	maxFiles    = 4000
)

// Permissions a plugin may ask for, with what the admin is told.
var Permissions = map[string]string{
	"status":  "Read the machine status: network cards, addresses, CPU, RAM",
	"config":  "Read the configuration: rules, aliases, port forwards (no passwords)",
	"logs":    "Read the firewall log, including IP addresses in your network",
	"propose": "Propose rule changes for you to approve",
	"block":   "Block addresses of the Internet (up to 7 days for those that come back) and cut your own devices off the Internet (up to 1 hour), without asking. Never your WAN address, gateway, name servers or trusted addresses",
	"network": "Use the network: it can send out any data it is able to read",
	"capture": "Read all network traffic of this machine, and use the network",
	"inline":  "When you switch it on in the settings (IPS): decide which packets pass. It then has the rights to change the network of this machine, so trust it as you trust the firewall itself",
	"tunnel":  "Let devices of its tunnel reach your network or this firewall, as far as its settings allow",
	"routing": "Exchange routes with routers (OSPF, BGP): their packets reach this firewall on the cards and from the addresses in its settings",
	"filter":  "Answer the DNS of the devices you pick on its page and cut them off the Internet, and see the devices of your network",
	"root":    "Do anything on this machine: it has full rights and can read passwords or change the firewall",
}

type Setting struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"` // text | password | check | select
	Default string   `json:"default,omitempty"`
	Options []string `json:"options,omitempty"`
}

type Manifest struct {
	API         int       `json:"api"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	MinCore     string    `json:"min_core"`           // oldest AiSense it works with
	MaxCore     string    `json:"max_core,omitempty"` // newest one; "0.2" covers every 0.2.x
	Description string    `json:"description"`
	Author      string    `json:"author"`
	Homepage    string    `json:"homepage"`
	Permissions []string  `json:"permissions"`
	Settings    []Setting `json:"settings"`
	Menu        string    `json:"menu,omitempty"` // the group of the menu its page is in
	Icon        string    `json:"icon,omitempty"`
	// Packages of Ubuntu the plugin needs; installed when the admin accepts.
	Packages []string `json:"packages,omitempty"`
	MemoryMB int      `json:"memory_mb,omitempty"` // 256 when left out
	// A source of packages outside Ubuntu that Packages come from.
	Repository *Repository `json:"repository,omitempty"`
	// Tunnel is the card of a tunnel the plugin runs, such as tailscale0. What
	// may pass through it follows its settings reach_admin, reach_lan and
	// reach_internet.
	Tunnel string `json:"tunnel,omitempty"`
	// Translations maps a language code to English text and its translation. It
	// covers everything the plugin shows: name, description, settings, page.
	Translations map[string]map[string]string `json:"translations,omitempty"`
}

var (
	reID   = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	reCard = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,15}$`)
	reKey  = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	// Never an option of apt, and no version or release either.
	rePackage = regexp.MustCompile(`^[a-z0-9][a-z0-9+.\-]{1,60}[a-z0-9+]$`)
)

func badPaths(r *Repository) bool {
	if len(r.Components) == 0 {
		return slices.ContainsFunc(r.Paths, func(p string) bool { return !reRepoPath.MatchString(p) })
	}
	return len(r.Paths) == 0 || len(r.Components) > 4 || slices.ContainsFunc(r.Paths, func(p string) bool { return !reSuite.MatchString(p) }) ||
		slices.ContainsFunc(r.Components, func(c string) bool { return !reSuite.MatchString(c) || c == "{codename}" })
}

func (m *Manifest) validate() error {
	if m.API < 1 {
		return errors.New("api is missing: the API version the plugin uses")
	}
	if !reID.MatchString(m.ID) || len(m.ID) > 32 {
		return fmt.Errorf("invalid id %q: use lowercase letters, digits and hyphens, at most 32 characters", m.ID)
	}
	if !reSemver.MatchString(m.Version) {
		return fmt.Errorf("version %q must look like 1.2.3", m.Version)
	}
	if !reSemver.MatchString(m.MinCore) {
		return fmt.Errorf("min_core %q must look like 1.2.3: the oldest AiSense version the plugin works with", m.MinCore)
	}
	if m.MaxCore != "" && (!reMax.MatchString(m.MaxCore) || compare(m.MinCore, m.MaxCore) > 0) {
		return fmt.Errorf("max_core %q is invalid or lower than min_core", m.MaxCore)
	}
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Description) == "" || strings.TrimSpace(m.Author) == "" {
		return errors.New("plugin.json must have a name, description and author")
	}
	if len(m.Name) > 60 || len(m.Description) > 500 || len(m.Author) > 100 || len(m.Homepage) > 300 || len(m.Settings) > 40 {
		return errors.New("name, description, author, homepage or settings is too long")
	}
	if m.Homepage != "" && !strings.HasPrefix(m.Homepage, "https://") {
		return errors.New("homepage must start with https://")
	}
	for lang, texts := range m.Translations {
		if i18n.Languages[lang] == "" || lang == "en" {
			return fmt.Errorf("translations: unknown language %q", lang)
		}
		for en, to := range texts {
			if en == "" || to == "" {
				return fmt.Errorf("translations: empty text in %q", lang)
			}
		}
	}
	if m.Permissions == nil {
		m.Permissions = []string{}
	}
	for _, p := range m.Permissions {
		if Permissions[p] == "" {
			return fmt.Errorf("permission %q does not exist", p)
		}
	}
	if m.Settings == nil {
		m.Settings = []Setting{}
	}
	if !slices.Contains([]string{"", "system", "interfaces", "firewall", "services", "vpn", "status", "diagnostics"}, m.Menu) {
		return fmt.Errorf("menu %q does not exist", m.Menu)
	}
	if !slices.Contains([]string{"", "page", "pulse", "chart", "net", "wall", "users", "log", "lock", "dns", "alert", "stream"}, m.Icon) {
		return fmt.Errorf("icon %q does not exist", m.Icon)
	}
	if len(m.Packages) > 8 || slices.ContainsFunc(m.Packages, func(p string) bool { return !rePackage.MatchString(p) }) {
		return errors.New("packages: at most 8 names of Ubuntu packages")
	}
	if r := m.Repository; r != nil {
		if len(m.Packages) == 0 || !reRepo.MatchString(r.URL) || len(r.Paths) > 4 || !reKeyFile.MatchString(r.Key) ||
			badPaths(r) {
			return errors.New("repository needs packages, an https url ending with a slash, at most 4 paths ending with a slash and the file name of its key (.gpg or .asc)")
		}
	}
	if m.MemoryMB != 0 && (m.MemoryMB < 64 || m.MemoryMB > 4096) {
		return errors.New("memory_mb must be between 64 and 4096")
	}
	if (m.Menu != "" || m.Icon != "" || len(m.Packages) > 0 || m.MemoryMB != 0 || m.Repository != nil || m.allows("capture") || m.allows("root") || slices.ContainsFunc(m.Settings, func(s Setting) bool { return s.Type == "cards" })) && compare(m.MinCore, "0.22.0") < 0 {
		return errors.New("menu, icon, packages, memory_mb, repository, cards settings, capture and root need min_core 0.22.0 or newer")
	}
	if (m.Tunnel != "") != m.allows("tunnel") || m.Tunnel != "" && !compile.OverlayName(m.Tunnel) {
		return errors.New("tunnel needs the permission tunnel and the name of a tunnel card, such as tailscale0")
	}
	if (m.Tunnel != "" || m.allows("block")) && compare(m.MinCore, "0.22.1") < 0 {
		return errors.New("tunnel and block need min_core 0.22.1 or newer")
	}
	if m.allows("routing") && (!m.allows("root") || compare(m.MinCore, "0.22.1") < 0) {
		return errors.New("routing needs the permission root and min_core 0.22.1 or newer")
	}
	if m.allows("inline") && (!m.allows("capture") || compare(m.MinCore, "0.22.7") < 0) {
		return errors.New("inline needs the permission capture and min_core 0.22.7 or newer")
	}
	if m.allows("filter") && (!m.allows("network") || compare(m.MinCore, "0.22.7") < 0) {
		return errors.New("filter needs the permission network and min_core 0.22.7 or newer")
	}
	seen := map[string]bool{}
	for _, s := range m.Settings {
		if !reKey.MatchString(s.Key) || seen[s.Key] || s.Label == "" {
			return fmt.Errorf("setting %q is invalid or duplicated", s.Key)
		}
		seen[s.Key] = true
		if !slices.Contains([]string{"text", "password", "check", "select", "cards"}, s.Type) || (s.Type == "select") != (len(s.Options) > 0) {
			return fmt.Errorf("setting %q: invalid type or options", s.Key)
		}
		if s.Default != "" {
			if err := s.check(s.Default); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *Manifest) allows(p string) bool { return slices.Contains(m.Permissions, p) }

func (s Setting) check(v string) error {
	if len(v) > 2000 {
		return fmt.Errorf("%s: the value is too long", s.Label)
	}
	if s.Type == "cards" { // network cards, by device name
		for _, d := range strings.Split(v, ",") {
			if v != "" && !reCard.MatchString(d) {
				return fmt.Errorf("%s: %q is not a network card", s.Label, d)
			}
		}
	}
	if s.Type == "check" {
		if _, err := strconv.ParseBool(v); err != nil {
			return fmt.Errorf("%s: must be true or false", s.Label)
		}
	}
	if s.Type == "select" && !slices.Contains(s.Options, v) {
		return fmt.Errorf("%s: %q is not in the list", s.Label, v)
	}
	return nil
}

// walk visits every entry of the archive, refusing anything but plain files
// and directories that stay inside it.
func walk(archive []byte, visit func(name string, h *tar.Header, r io.Reader) error) error {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return errors.New("the file is not a .tar.gz archive")
	}
	var total int64
	tr := tar.NewReader(gz)
	for n := 0; ; {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("the plugin package is damaged: %w", err)
		}
		if h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		name := path.Clean(h.Name)
		if !filepath.IsLocal(name) || strings.ContainsAny(name, "\\\x00") {
			return fmt.Errorf("the plugin package contains an unsafe path: %q", h.Name)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeDir {
			return fmt.Errorf("the plugin package contains a link or special file: %q", h.Name)
		}
		if n++; n > maxFiles {
			return errors.New("the plugin package has too many files")
		}
		if total += h.Size; total > maxUnpacked {
			return errors.New("the plugin package unpacks to too much data")
		}
		if err := visit(name, h, tr); err != nil {
			return err
		}
	}
}

// inspect checks the whole archive and returns its manifest.
func inspect(archive []byte) (*Manifest, error) {
	var m *Manifest
	run := false
	seen, small := map[string]bool{}, map[string]bool{}
	err := walk(archive, func(name string, h *tar.Header, r io.Reader) error {
		if h.Typeflag == tar.TypeReg {
			if seen[name] {
				return fmt.Errorf("the plugin package has a duplicate file: %q", name)
			}
			seen[name] = true
		}
		switch {
		case name == "run" && h.Typeflag == tar.TypeReg:
			run = h.Mode&0o100 != 0
		case h.Typeflag == tar.TypeReg && reKeyFile.MatchString(name) && h.Size <= 64<<10:
			small[name] = true
		case name == "plugin.json" && h.Typeflag == tar.TypeReg:
			if h.Size > 64<<10 {
				return errors.New("plugin.json is too large")
			}
			d := json.NewDecoder(r)
			d.DisallowUnknownFields()
			m = &Manifest{}
			if err := d.Decode(m); err != nil {
				return fmt.Errorf("invalid plugin.json: %w", err)
			}
			return m.validate()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("plugin.json was not found at the top of the package")
	}
	if !seen["README.md"] {
		return nil, errors.New("README.md is missing at the top of the package: describe what the plugin does and how to use it")
	}
	if !run {
		return nil, errors.New("no executable file named \"run\" at the top of the package")
	}
	if m.Repository != nil && !small[m.Repository.Key] {
		return nil, fmt.Errorf("the key %s of the repository is not in the package, or larger than 64 KB", m.Repository.Key)
	}
	return m, nil
}

// unpack writes the archive to dir, which must not exist. Modes are reduced to
// 0644 or 0755, so setuid bits never survive.
func unpack(archive []byte, dir string) error {
	mkdir := func(p string) error {
		if err := os.MkdirAll(p, 0o755); err != nil {
			return err
		}
		return os.Chmod(p, 0o755)
	}
	if err := mkdir(dir); err != nil {
		return err
	}
	return walk(archive, func(name string, h *tar.Header, r io.Reader) error {
		p := filepath.Join(dir, name)
		if h.Typeflag == tar.TypeDir {
			return mkdir(p)
		}
		if err := mkdir(filepath.Dir(p)); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if h.Mode&0o100 != 0 {
			mode = 0o755
		}
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, r)
		return errors.Join(err, f.Chmod(mode), f.Close())
	})
}
