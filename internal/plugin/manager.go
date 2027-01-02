package plugin

import (
	"aisense/internal/compile"
	"aisense/internal/secret"
	"aisense/internal/trace"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/netlog"
)

type installed struct {
	Manifest  Manifest          `json:"manifest"`
	Source    string            `json:"source"` // empty when uploaded
	SHA256    string            `json:"sha256"`
	Installed time.Time         `json:"installed"`
	Enabled   bool              `json:"enabled"`
	Values    map[string]string `json:"values"`
	// Filter is what a filtering plugin asked for. It is about people of the
	// household, so it is not part of a backup.
	Filter *Filter `json:"filter,omitempty"`

	page    json.RawMessage
	actions []Action  // buttons pressed, waiting for the plugin to fetch them
	hour    time.Time // since when the blocks are counted
	blocked int
	srv     *http.Server
	sock    net.Listener
	seen    time.Time // last API call
	readyAt time.Time // an intrusion prevention said it inspects
	errors  []Fault   // newest last
}

// Fault is an API call AiSense refused. Kept so that a misbehaving plugin can
// be diagnosed without its author.
type Fault struct {
	Time time.Time `json:"time"`
	Call string    `json:"call"`
	Text string    `json:"text"`
}

func (m *Manager) called(p *installed, call string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.seen = time.Now()
	if err == nil {
		return
	}
	if n := len(p.errors); n > 0 && p.errors[n-1].Call == call && p.errors[n-1].Text == err.Error() {
		p.errors[n-1].Time = p.seen // the same mistake in a loop
		return
	}
	if p.errors = append(p.errors, Fault{p.seen, call, err.Error()}); len(p.errors) > 20 {
		p.errors = p.errors[1:]
	}
}

// inline says whether the plugin stands between the cards now. Only then does
// it get the rights that takes.
func (p *installed) inline() bool { return p.Manifest.allows("inline") && p.Values["ips"] == "true" }

// unit names the service. Two templates exist so that a plugin without the
// network permission has no network at all.
func (p *installed) unit() string {
	kind := "iso"
	switch {
	case p.Manifest.allows("root"):
		kind = "root"
	case p.inline():
		kind = "ips"
	case p.Manifest.allows("capture"):
		kind = "cap"
	case p.Manifest.allows("network"):
		kind = "net"
	}
	return "aisense-plugin-" + kind + "@" + p.Manifest.ID + ".service"
}

type Proposal struct {
	ID         string             `json:"id"`
	Plugin     string             `json:"plugin"`
	Time       time.Time          `json:"time"`
	Title      string             `json:"title"`
	Reason     string             `json:"explanation"`
	Operations []config.Operation `json:"operations"`
	Status     string             `json:"status"` // open | approved | rejected
}

type Manager struct {
	overlays atomic.Pointer[[]compile.Overlay]
	Dir      string // unpacked plugins
	RunDir   string // API sockets; only root may enter it
	State    string // plugins.json
	Version  string
	// Published is the list of plugins used when the admin names no other.
	Published string
	// Devices lists what a filtering plugin may choose from.
	Devices func(context.Context) []Device

	eng   *engine.Engine
	logs  *netlog.Store
	run   engine.Runner
	fetch fetcher

	op        sync.Mutex // one install, start or stop at a time
	mu        sync.Mutex // everything below
	plugins   map[string]*installed
	ready     *Preview
	proposals []*Proposal
}

func New(dir, runDir, state, version string, e *engine.Engine, l *netlog.Store, run engine.Runner) *Manager {
	m := &Manager{Dir: dir, RunDir: runDir, State: state, Version: version, eng: e, logs: l, run: run,
		fetch: newFetcher(), plugins: map[string]*installed{}}
	b, err := os.ReadFile(state)
	if err == nil {
		err = json.Unmarshal(b, &m.plugins)
	}
	if err != nil && !os.IsNotExist(err) {
		trace.Errorf("could not read the plugin list: %v", err)
	}
	readable := false
	for _, p := range m.plugins {
		p.eachPassword(func(purpose, v string) string {
			readable = readable || v != "" && !secret.Sealed(v)
			s, err := secret.Open(purpose, v)
			if err != nil {
				trace.Errorf("plugin %s: %v", p.Manifest.ID, err)
			}
			return s
		})
	}
	if readable && secret.Ready() { // from before encryption
		m.logIf(m.save())
	}
	return m
}

// eachPassword replaces every stored password setting with f's result.
func (p *installed) eachPassword(f func(purpose, v string) string) {
	for _, s := range p.Manifest.Settings {
		if v, ok := p.Values[s.Key]; ok && s.Type == "password" {
			p.Values[s.Key] = f("plugin/"+p.Manifest.ID+"/"+s.Key, v)
		}
	}
}

// Start brings up the enabled plugins. Their services keep running while
// AiSense restarts; only the sockets are new.
func (m *Manager) Start() {
	m.op.Lock()
	defer m.op.Unlock()
	defer m.publish()
	for _, p := range m.list() {
		if p.Enabled {
			if err := m.start(p); err != nil {
				trace.Errorf("plugin %s: %v", p.Manifest.ID, err)
			}
		}
	}
}

func (m *Manager) list() []*installed {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.SortedFunc(maps.Values(m.plugins), func(a, b *installed) int { return strings.Compare(a.Manifest.ID, b.Manifest.ID) })
}

func (m *Manager) get(id string) (*installed, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p := m.plugins[id]; p != nil {
		return p, nil
	}
	return nil, errors.New("plugin not found")
}

func (m *Manager) save() error {
	m.mu.Lock()
	out := map[string]*installed{}
	for id, p := range m.plugins {
		n := &installed{Manifest: p.Manifest, Source: p.Source, SHA256: p.SHA256, Installed: p.Installed, Enabled: p.Enabled, Values: maps.Clone(p.Values), Filter: p.Filter}
		n.eachPassword(secret.Seal)
		out[id] = n
	}
	b, err := json.MarshalIndent(out, "", "  ")
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return engine.WriteFile(m.State, b, 0o600)
}

func (m *Manager) start(p *installed) error {
	if err := p.Manifest.Compatible(m.Version); err != nil {
		// It may still be running from before AiSense was updated.
		m.logIf(m.run("", "systemctl", "stop", p.unit()))
		return fmt.Errorf("blocked: %w", err)
	}
	// Clears an earlier crash loop, which would make systemd refuse the start.
	m.run("", "systemctl", "reset-failed", p.unit())
	if p.srv == nil {
		if err := os.MkdirAll(m.RunDir, 0o700); err != nil {
			return err
		}
		dir := filepath.Join(m.RunDir, p.Manifest.ID)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		sock := filepath.Join(dir, "api.sock")
		os.Remove(sock)
		l, err := net.Listen("unix", sock)
		if err != nil {
			return err
		}
		if err := os.Chmod(sock, 0o666); err != nil { // the plugin's user is not known in advance
			l.Close()
			return err
		}
		p.srv = &http.Server{Handler: m.api(p), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second}
		p.sock = l
		go p.srv.Serve(l)
	}
	if mb := p.Manifest.MemoryMB; mb != 0 {
		m.logIf(m.run("", "systemctl", "set-property", "--runtime", p.unit(), fmt.Sprintf("MemoryMax=%dM", mb)))
	}
	return m.run("", "systemctl", "start", p.unit())
}

func (m *Manager) stop(p *installed) error {
	err := m.run("", "systemctl", "stop", p.unit())
	if p.srv != nil {
		p.srv.Close()
		// The server may not have taken it over yet, and closing it later would
		// delete the socket file of the next start.
		p.sock.Close()
		p.srv = nil
	}
	return err
}

// Preview is what the admin sees before accepting an install.
type Preview struct {
	Token    string   `json:"token"`
	Manifest Manifest `json:"manifest"`
	Source   string   `json:"source"`
	File     string   `json:"file"`
	SHA256   string   `json:"sha256"`
	Size     int      `json:"size"`
	Verified bool     `json:"verified"`
	Current  string   `json:"current"`  // installed version, if any
	Added    []string `json:"added"`    // permissions the installed version lacks
	Moved    bool     `json:"moved"`    // comes from another address than the installed one
	Official bool     `json:"official"` // listed in the published plugin list

	archive []byte
	expires time.Time
}

// Fetch downloads and checks a plugin without installing it.
func (m *Manager) Fetch(ctx context.Context, source string) (*Preview, error) {
	source = strings.TrimSpace(source)
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	b, file, ok, err := m.fetch.fetch(ctx, source)
	if err != nil {
		return nil, err
	}
	return m.preview(b, source, file, ok)
}

// Upload is Fetch for a file the admin has at hand, e.g. while developing.
func (m *Manager) Upload(b []byte) (*Preview, error) { return m.preview(b, "", "", false) }

func (m *Manager) preview(b []byte, source, file string, verified bool) (*Preview, error) {
	man, err := inspect(b)
	if err != nil {
		return nil, err
	}
	if err := man.Compatible(m.Version); err != nil {
		return nil, err
	}
	p := &Preview{Token: config.NewID() + config.NewID(), Manifest: *man, Source: source, File: file, SHA256: sum(b), Size: len(b),
		Verified: verified, Added: []string{}, archive: b, expires: time.Now().Add(15 * time.Minute),
		Official: source == fromList+catalogURL(m.Published)}
	m.mu.Lock()
	defer m.mu.Unlock()
	if old := m.plugins[man.ID]; old != nil {
		p.Current, p.Moved = old.Manifest.Version, old.Source != source
		for _, x := range man.Permissions {
			if !old.Manifest.allows(x) {
				p.Added = append(p.Added, x)
			}
		}
	}
	m.ready = p
	return p, nil
}

// Install puts in place exactly the package that was previewed.
func (m *Manager) Install(token string, packages func([]string) error) (failed error) {
	defer m.publish()
	m.op.Lock()
	defer m.op.Unlock()
	m.mu.Lock()
	p := m.ready
	if p == nil || token == "" || p.Token != token || time.Now().After(p.expires) {
		m.mu.Unlock()
		return errors.New("the preview expired, load the plugin again")
	}
	m.ready = nil
	old := m.plugins[p.Manifest.ID]
	m.mu.Unlock()

	id := p.Manifest.ID
	// What was tried and where it stopped stays readable after the change was
	// undone and the message on the page is gone.
	began, step := time.Now(), "unpacking the package"
	defer func() { m.noteInstall(p, began, step, failed) }()
	dir, fresh, back := filepath.Join(m.Dir, id), filepath.Join(m.Dir, "."+id+".new"), filepath.Join(m.Dir, "."+id+".old")
	if err := errors.Join(os.RemoveAll(fresh), os.RemoveAll(back)); err != nil {
		return err
	}
	if err := unpack(p.archive, fresh); err != nil {
		os.RemoveAll(fresh)
		return err
	}
	// The source of packages of this version, then the packages. Whatever fails
	// from here on puts back the source the machine had.
	repo, had := p.Manifest.Repository, old != nil && old.Manifest.Repository != nil
	if repo != nil {
		step = "adding its source of packages"
		key, err := os.ReadFile(filepath.Join(fresh, repo.Key))
		if err == nil {
			err = m.addRepo(id, repo, key)
		}
		if err != nil {
			os.RemoveAll(fresh)
			return err
		}
		defer func() {
			if failed == nil {
				return
			}
			if !had {
				m.logIf(m.dropRepo(id))
			} else if key, err := os.ReadFile(filepath.Join(dir, old.Manifest.Repository.Key)); err == nil {
				m.logIf(m.addRepo(id, old.Manifest.Repository, key))
			}
		}()
	}
	if len(p.Manifest.Packages) > 0 && packages != nil {
		step = "installing the packages " + strings.Join(p.Manifest.Packages, ", ")
		if err := packages(slices.Clone(p.Manifest.Packages)); err != nil {
			os.RemoveAll(fresh)
			return err
		}
	}
	n := &installed{Manifest: p.Manifest, Source: p.Source, SHA256: p.SHA256, Installed: time.Now(), Enabled: true, Values: map[string]string{}}
	if old != nil {
		n.Enabled = old.Enabled
		n.Filter = old.Filter
		for _, s := range n.Manifest.Settings { // keep settings that still make sense
			if v, ok := old.Values[s.Key]; ok && s.check(v) == nil {
				n.Values[s.Key] = v
			}
		}
		if err := m.stop(old); err != nil {
			os.RemoveAll(fresh)
			return err
		}
		if err := os.Rename(dir, back); err != nil && !os.IsNotExist(err) {
			return err
		}
	} else if err := os.RemoveAll(dir); err != nil { // leftovers of a failed removal
		return err
	}
	set := func(x *installed) error {
		m.mu.Lock()
		if x == nil {
			delete(m.plugins, id)
		} else {
			m.plugins[id] = x
		}
		m.mu.Unlock()
		return m.save()
	}
	step = "starting the plugin"
	err := os.Rename(fresh, dir)
	if err == nil {
		if err = set(n); err == nil && n.Enabled {
			err = m.start(n)
		}
	}
	if err != nil {
		m.stop(n)
		os.RemoveAll(dir)
		if old != nil {
			os.Rename(back, dir)
			if old.Enabled {
				m.logIf(m.start(old))
			}
		}
		m.logIf(set(old))
		return fmt.Errorf("the plugin could not start, so the change was undone: %w", err)
	}
	log.Printf("installed plugin %s %s", id, n.Manifest.Version)
	if had && repo == nil {
		m.logIf(m.dropRepo(id))
	}
	return os.RemoveAll(back)
}

func (m *Manager) logIf(err error) {
	if err != nil {
		trace.Errorf("%v", err)
	}
}

func (m *Manager) SetEnabled(id string, on bool) error {
	defer m.publish()
	m.op.Lock()
	defer m.op.Unlock()
	p, err := m.get(id)
	if err != nil {
		return err
	}
	if on {
		err = m.start(p)
	} else {
		err = m.stop(p)
	}
	if err != nil {
		return err
	}
	m.mu.Lock()
	p.Enabled = on
	m.mu.Unlock()
	return m.save()
}

// Remove deletes the plugin, its settings and the data it stored.
func (m *Manager) Remove(id string) error {
	defer m.publish()
	m.op.Lock()
	defer m.op.Unlock()
	p, err := m.get(id)
	if err != nil {
		return err
	}
	if err := m.stop(p); err != nil {
		return err
	}
	m.logIf(m.run("", "systemctl", "clean", "--what=state", p.unit()))
	if p.Manifest.Repository != nil {
		m.logIf(m.dropRepo(id))
	}
	m.mu.Lock()
	delete(m.plugins, id)
	m.proposals = slices.DeleteFunc(m.proposals, func(x *Proposal) bool { return x.Plugin == id })
	m.mu.Unlock()
	log.Printf("removed plugin %s", id)
	return errors.Join(m.save(), os.RemoveAll(filepath.Join(m.RunDir, id)), os.RemoveAll(filepath.Join(m.Dir, id)))
}

// SetValues stores settings and restarts the plugin so it reads them. An empty
// password means "unchanged", since the UI never receives the stored one.
func (m *Manager) SetValues(id string, v map[string]string) error {
	defer m.publish()
	m.op.Lock()
	defer m.op.Unlock()
	p, err := m.get(id)
	if err != nil {
		return err
	}
	next := map[string]string{}
	for _, s := range p.Manifest.Settings {
		x, ok := v[s.Key]
		if s.Type == "password" && x == "" {
			x, ok = p.Values[s.Key]
		}
		if !ok {
			continue
		}
		if err := s.check(x); err != nil {
			return err
		}
		next[s.Key] = x
	}
	was := p.unit()
	m.mu.Lock()
	p.Values = next
	m.mu.Unlock()
	if p.Enabled && p.unit() != was { // other rights: another service
		m.logIf(m.run("", "systemctl", "stop", was))
	}
	if err := m.save(); err != nil || !p.Enabled {
		return err
	}
	if err := m.start(p); err != nil {
		return err
	}
	return m.run("", "systemctl", "restart", p.unit())
}

type View struct {
	Manifest  Manifest          `json:"manifest"`
	Source    string            `json:"source"`
	SHA256    string            `json:"sha256"`
	Installed time.Time         `json:"installed"`
	Enabled   bool              `json:"enabled"`
	State     string            `json:"state"`  // running | silent | crashed | blocked | off
	Reason    string            `json:"reason"` // why it is not running
	Seen      time.Time         `json:"seen"`
	Errors    []Fault           `json:"errors"`
	Values    map[string]string `json:"values"`
	Unit      string            `json:"-"` // of systemd, that runs it
	HasPage   bool              `json:"has_page"`
	Saved     []string          `json:"saved,omitempty"` // password settings that have a value
}

func (p *installed) values(secrets bool) map[string]string {
	out := map[string]string{}
	for _, s := range p.Manifest.Settings {
		out[s.Key] = s.Default
		if v, ok := p.Values[s.Key]; ok {
			out[s.Key] = v
		}
		if s.Type == "password" && !secrets {
			out[s.Key] = ""
		}
	}
	return out
}

func (m *Manager) View() []View {
	out := []View{}
	for _, p := range m.list() {
		m.mu.Lock()
		v := View{Manifest: p.Manifest, Source: p.Source, SHA256: p.SHA256, Installed: p.Installed, Enabled: p.Enabled,
			Values: p.values(false), Unit: p.unit(), HasPage: p.page != nil, Seen: p.seen, Errors: append([]Fault{}, p.errors...)}
		for _, s := range p.Manifest.Settings {
			if s.Type == "password" && p.Values[s.Key] != "" {
				v.Saved = append(v.Saved, s.Key)
			}
		}
		m.mu.Unlock()
		v.State, v.Reason = m.health(p, v.Seen)
		out = append(out, v)
	}
	return out
}

// silence is how long a plugin may go without calling the API before it is
// reported as hung.
const silence = 5 * time.Minute

func (m *Manager) health(p *installed, seen time.Time) (state, reason string) {
	if err := p.Manifest.Compatible(m.Version); err != nil {
		return "blocked", err.Error()
	}
	if !p.Enabled {
		return "off", ""
	}
	b, _ := exec.Command("systemctl", "show", "-P", "ActiveState", p.unit()).Output()
	switch s := strings.TrimSpace(string(b)); s {
	case "active":
	case "activating":
		return "crashed", "The plugin just stopped with an error and is being restarted. See its log."
	default:
		return "crashed", "The plugin stopped (" + s + "). Its log shows the error; fix it, then turn the plugin on again."
	}
	if !seen.IsZero() && time.Since(seen) > silence {
		return "silent", "The plugin is running but has not called AiSense since " + seen.Format("2006-01-02 15:04") + "."
	}
	return "running", ""
}

type Link struct {
	ID    string            `json:"id"`
	Name  string            `json:"name"`
	Names map[string]string `json:"names"` // by language
	Menu  string            `json:"menu,omitempty"`
	Icon  string            `json:"icon,omitempty"`
}

// Names returns the plugin's name in the languages it was translated to.
func (m *Manifest) Names() map[string]string {
	out := map[string]string{}
	for lang, t := range m.Translations {
		if t[m.Name] != "" {
			out[lang] = t[m.Name]
		}
	}
	return out
}

// Links lists plugins with a page, for the navigation; Waiting counts
// proposals the admin has not answered.
func (m *Manager) Links() (links []Link, waiting int) {
	links = []Link{}
	for _, p := range m.list() {
		m.mu.Lock()
		if p.Enabled && p.page != nil && p.Manifest.Compatible(m.Version) == nil {
			links = append(links, Link{p.Manifest.ID, p.Manifest.Name, p.Manifest.Names(), p.Manifest.Menu, p.Manifest.Icon})
		}
		m.mu.Unlock()
	}
	for _, p := range m.Proposals() {
		if p.Status == "open" {
			waiting++
		}
	}
	return
}

// Page is what the plugin last sent, with the texts to translate it.
type Page struct {
	Page         json.RawMessage              `json:"page"`
	Translations map[string]map[string]string `json:"translations"`
}

func (m *Manager) Page(id string) (*Page, error) {
	p, err := m.get(id)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.page == nil {
		return nil, errors.New("this plugin has not sent a page yet")
	}
	return &Page{p.page, p.Manifest.Translations}, nil
}

// Private reports whether the page of a plugin is for administrators alone: a
// filtering plugin shows what people of the household do.
func (m *Manager) Private(id string) bool {
	p, err := m.get(id)
	return err == nil && p.Manifest.allows("filter")
}

// Unit returns the plugin's service name, for reading its journal.
func (m *Manager) Unit(id string) (string, error) {
	p, err := m.get(id)
	if err != nil {
		return "", err
	}
	return p.unit(), nil
}

func (m *Manager) Proposals() []Proposal {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Proposal{}
	for _, p := range m.proposals {
		out = append(out, *p)
	}
	return out
}

// Decide records the admin's answer. Approval merges into the draft only.
func (m *Manager) Decide(id string, approve bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.proposals {
		if p.ID != id {
			continue
		}
		if p.Status != "open" {
			return errors.New("this proposal has already been answered")
		}
		if !approve {
			p.Status = "rejected"
			return nil
		}
		if err := m.eng.ApplyOps(p.Operations); err != nil {
			return err
		}
		p.Status = "approved"
		return nil
	}
	return errors.New("proposal not found")
}

// Action is a button of the plugin's page that the admin pressed.
type Action struct {
	ID  string `json:"id"`
	Key string `json:"key"` // of the row or the form
	// Values are the fields of a form; a list is joined with commas.
	Values map[string]string `json:"values,omitempty"`
}

// Press queues a button for the plugin.
func (m *Manager) Press(id string, a Action) error {
	p, err := m.get(id)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !offered(p.page, a) {
		return errors.New("the page of the plugin has no such button")
	}
	if len(p.actions) >= 20 {
		return errors.New("the plugin has not fetched the earlier actions yet")
	}
	p.actions = append(p.actions, a)
	return nil
}

// offered tells whether the page shows that button on that row.
func offered(page json.RawMessage, a Action) bool {
	var in pageData
	if json.Unmarshal(page, &in) != nil {
		return false
	}
	blocks := in.Blocks
	for _, t := range in.Tabs {
		blocks = append(blocks, t.Blocks...)
	}
	for _, b := range blocks {
		if b.Type == "form" {
			if b.ID == a.ID && b.Key == a.Key && b.answers(a.Values) {
				return true
			}
			continue
		}
		if a.Values != nil {
			continue
		}
		if slices.ContainsFunc(b.Actions, func(x Button) bool { return x.ID == a.ID }) && slices.Contains(b.Keys, a.Key) {
			return true
		}
	}
	return false
}
