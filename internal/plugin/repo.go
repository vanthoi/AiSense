package plugin

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Repository is an apt repository and the key that signs it, shipped in the
// plugin package: either directories with an index, as "deb URL path/", or
// suites with components, as "deb URL suite main".
type Repository struct {
	URL   string   `json:"url"`             // may hold {release}, Ubuntu's version such as 26.04
	Paths []string `json:"paths,omitempty"` // directories with an index, under the URL; the URL itself when empty
	Key   string   `json:"key"`
	// Components makes the paths suites; {codename} stands for Ubuntu's, such
	// as resolute.
	Components []string `json:"components,omitempty"`
}

var (
	// Nothing that could start another line or option of the sources file.
	reRepo     = regexp.MustCompile(`^https://[a-z0-9.-]+/(([A-Za-z0-9._~-]|\{release\})+/)*$`)
	reRepoPath = regexp.MustCompile(`^([A-Za-z0-9_~-][A-Za-z0-9._~-]*/)+$`)
	reSuite    = regexp.MustCompile(`^([a-z][a-z0-9-]{0,30}|\{codename\})$`)
	reKeyFile  = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,40}\.(gpg|asc)$`)
)

func (r *Repository) host() string {
	h, _, _ := strings.Cut(strings.TrimPrefix(r.URL, "https://"), "/")
	return h
}

// Tests replace these.
var (
	aptDir         = "/etc/apt"
	ubuntuRelease  = func() string { return osRelease("VERSION_ID") }
	ubuntuCodename = func() string { return osRelease("VERSION_CODENAME") }
)

func osRelease(key string) string {
	b, _ := os.ReadFile("/etc/os-release")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, key+"="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return ""
}

func repoFiles(id string) []string {
	name := "aisense-plugin-" + id
	return []string{filepath.Join(aptDir, "sources.list.d", name+".sources"), filepath.Join(aptDir, "preferences.d", name),
		filepath.Join(aptDir, "keyrings", name+".gpg"), filepath.Join(aptDir, "keyrings", name+".asc")}
}

// addRepo makes apt know the repository. Its packages rank below Ubuntu's, so
// they never replace one of the system.
func (m *Manager) addRepo(id string, r *Repository, key []byte) error {
	files := repoFiles(id)
	keyFile := filepath.Join(aptDir, "keyrings", "aisense-plugin-"+id+filepath.Ext(r.Key))
	url := strings.ReplaceAll(r.URL, "{release}", ubuntuRelease())
	paths := "./"
	if len(r.Paths) > 0 {
		paths = strings.Join(r.Paths, " ")
	}
	components := ""
	if len(r.Components) > 0 {
		paths = strings.ReplaceAll(paths, "{codename}", ubuntuCodename())
		components = "Components: " + strings.Join(r.Components, " ") + "\n"
	}
	write := func(to string, b []byte) error {
		// Written through a service of its own: AiSense itself may not write
		// under /etc/apt.
		from := m.State + ".apt"
		if err := os.WriteFile(from, b, 0o644); err != nil {
			return err
		}
		defer os.Remove(from)
		return m.run("", "systemd-run", "--quiet", "--wait", "--collect", "install", "-D", "-m", "644", from, to)
	}
	err := write(keyFile, key)
	if err == nil {
		err = write(files[1], []byte(fmt.Sprintf("Package: *\nPin: origin %q\nPin-Priority: 100\n", r.host())))
	}
	if err == nil {
		err = write(files[0], []byte(fmt.Sprintf("Types: deb\nURIs: %s\nSuites: %s\n%sSigned-By: %s\n", url, paths, components, keyFile)))
	}
	if err != nil {
		err = fmt.Errorf("the source of packages could not be added: %w", errors.Join(err, m.dropRepo(id)))
	}
	return err
}

func (m *Manager) dropRepo(id string) error {
	return m.run("", "systemd-run", append([]string{"--quiet", "--wait", "--collect", "rm", "-f"}, repoFiles(id)...)...)
}
