package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"aisense/internal/config"
	"aisense/internal/netlog"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

const (
	maxOpen = 10  // unanswered proposals per plugin
	maxKept = 200 // proposals kept in total
)

// api is what one plugin sees on its own socket; which plugin is calling
// follows from the socket, so there is no token to leak.
// may counts what a plugin blocks: one gone wrong must not block everything.
func (m *Manager) may(p *installed) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if time.Since(p.hour) > time.Hour {
		p.hour, p.blocked = time.Now(), 0
	}
	p.blocked++
	return p.blocked <= 200
}

func (m *Manager) api(p *installed) http.Handler {
	mux := http.NewServeMux()
	id := p.Manifest.ID
	handle := func(pattern, perm string, h func(*http.Request) (any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 512<<10)
			w.Header().Set("Content-Type", "application/json")
			code := 400
			var v any
			err := fmt.Errorf("the plugin did not declare permission %q", perm)
			if perm == "" || p.Manifest.allows(perm) {
				v, err = h(r)
			} else {
				code = 403
			}
			m.called(p, pattern, err)
			if err != nil {
				trace.Detail("plugin %s: %s refused: %v", id, pattern, err)
				w.WriteHeader(code)
				v = map[string]string{"error": err.Error()}
			}
			json.NewEncoder(w).Encode(v)
		})
	}
	handle("GET /v1/info", "", func(*http.Request) (any, error) {
		return map[string]any{"aisense": m.Version, "api": APIVersion, "id": id, "version": p.Manifest.Version, "permissions": p.Manifest.Permissions}, nil
	})
	handle("GET /v1/settings", "", func(*http.Request) (any, error) {
		m.mu.Lock()
		defer m.mu.Unlock()
		return p.values(true), nil
	})
	handle("PUT /v1/page", "", func(r *http.Request) (any, error) {
		b, err := parsePage(r)
		if err != nil {
			return nil, err
		}
		m.mu.Lock()
		p.page = b
		m.mu.Unlock()
		return true, nil
	})
	handle("GET /v1/actions", "", func(*http.Request) (any, error) {
		m.mu.Lock()
		defer m.mu.Unlock()
		out := append([]Action{}, p.actions...)
		p.actions = nil
		return out, nil
	})
	handle("PUT /v1/filter", "filter", func(r *http.Request) (any, error) {
		var f Filter
		if err := strict(r, &f); err != nil {
			return nil, err
		}
		return true, m.setFilter(p, f)
	})
	handle("GET /v1/devices", "filter", func(r *http.Request) (any, error) {
		if m.Devices == nil {
			return []Device{}, nil
		}
		return m.Devices(r.Context()), nil
	})
	handle("GET /v1/status", "status", func(*http.Request) (any, error) {
		c, _ := m.eng.Live()
		return sysinfo.Read(c), nil
	})
	handle("GET /v1/config", "config", func(*http.Request) (any, error) {
		c, _ := m.eng.Live()
		type iface struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Device  string `json:"device"`
			Type    string `json:"type"`
			Mode    string `json:"mode"`
			Address string `json:"address"`
		}
		ifs := []iface{} // listed field by field so that a new secret is not exposed by default
		for _, i := range c.Interfaces {
			ifs = append(ifs, iface{i.ID, i.Name, i.Device, i.Type, i.Mode, i.Address})
		}
		return map[string]any{"interfaces": ifs, "aliases": c.Aliases, "rules": c.Rules, "port_forwards": c.PortForwards}, nil
	})
	handle("GET /v1/logs", "logs", func(r *http.Request) (any, error) {
		q := r.URL.Query()
		num := func(k string, def, limit int) int {
			if n, err := strconv.Atoi(q.Get(k)); err == nil && n > 0 {
				return min(n, limit)
			}
			return def
		}
		since := time.Now().Add(-time.Duration(num("minutes", 60, 10080)) * time.Minute)
		e, total := m.logs.Query(netlog.Filter{Action: q.Get("action"), Src: q.Get("src"), Dst: q.Get("dst"), Since: since, Limit: num("limit", 200, 2000)})
		return map[string]any{"entries": e, "total": total}, nil
	})
	handle("POST /v1/blocks", "block", func(r *http.Request) (any, error) {
		var in struct {
			IP      string `json:"ip"`
			Minutes int    `json:"minutes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		if !m.may(p) {
			return nil, errors.New("too many addresses in an hour")
		}
		if err := m.eng.BlockOutside(in.IP, time.Duration(in.Minutes)*time.Minute); err != nil {
			return nil, err
		}
		trace.Warnf("plugin %s blocked %s for %d minutes", id, in.IP, in.Minutes)
		return true, nil
	})
	handle("POST /v1/quarantine", "block", func(r *http.Request) (any, error) {
		var in struct {
			IP      string `json:"ip"`
			Minutes int    `json:"minutes"`
			Why     string `json:"why"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		if !m.may(p) {
			return nil, errors.New("too many addresses in an hour")
		}
		why := []rune(strings.Join(strings.Fields(in.Why), " "))
		reason := p.Manifest.Name + ": " + string(why[:min(len(why), 120)])
		if err := m.eng.Quarantine(in.IP, time.Duration(in.Minutes)*time.Minute, reason); err != nil {
			return nil, err
		}
		return true, nil
	})
	handle("POST /v1/inline", "inline", func(*http.Request) (any, error) {
		m.heard(p)
		return true, nil
	})
	handle("GET /v1/proposals", "propose", func(*http.Request) (any, error) {
		out := []Proposal{}
		for _, x := range m.Proposals() {
			if x.Plugin == id {
				out = append(out, x)
			}
		}
		return out, nil
	})
	handle("POST /v1/proposals", "propose", func(r *http.Request) (any, error) { return m.propose(id, r) })
	return mux
}

func strict(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("invalid data: %w", err)
	}
	return nil
}

func (m *Manager) propose(id string, r *http.Request) (any, error) {
	var in struct {
		Title       string             `json:"title"`
		Explanation string             `json:"explanation"`
		Operations  []config.Operation `json:"operations"`
	}
	if err := strict(r, &in); err != nil {
		return nil, err
	}
	if in.Title == "" || len(in.Title) > 200 || len(in.Explanation) > 4000 || len(in.Operations) == 0 || len(in.Operations) > 50 {
		return nil, errors.New("a title (up to 200 characters), an explanation (up to 4000) and 1 to 50 operations are required")
	}
	open := 0
	for _, x := range m.Proposals() {
		if x.Plugin == id && x.Status == "open" {
			open++
		}
	}
	if open >= maxOpen {
		return nil, fmt.Errorf("%d proposals are waiting for approval, wait for the admin to answer them", open)
	}
	// Plugins propose rules, aliases and port forwards, nothing else.
	for _, o := range in.Operations {
		if o.Op == "set_setting" {
			return nil, errors.New("plugins cannot change settings")
		}
	}
	if _, err := m.eng.Propose(in.Operations); err != nil {
		return nil, fmt.Errorf("invalid proposal: %w", err)
	}
	p := &Proposal{ID: config.NewID(), Plugin: id, Time: time.Now(), Title: in.Title, Reason: in.Explanation, Operations: in.Operations, Status: "open"}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.plugins[id] == nil {
		return nil, errors.New("the plugin was removed")
	}
	m.proposals = append(m.proposals, p)
	if n := len(m.proposals) - maxKept; n > 0 {
		m.proposals = m.proposals[n:]
	}
	return map[string]string{"id": p.ID, "status": p.Status}, nil
}

// Block is one piece of a plugin's page. AiSense draws it as text, so a plugin
// cannot put HTML or scripts into the admin UI.
type Block struct {
	Type    string     `json:"type"` // heading | text | notice | stats | table | link
	Text    string     `json:"text,omitempty"`
	Items   []Stat     `json:"items,omitempty"`
	Columns []string   `json:"columns,omitempty"`
	Rows    [][]string `json:"rows,omitempty"`
	Keys    []string   `json:"keys,omitempty"` // one per row, sent back with a button
	Actions []Button   `json:"actions,omitempty"`
	// A link opens a web page the plugin serves on this machine.
	Port int    `json:"port,omitempty"`
	Path string `json:"path,omitempty"`
	TLS  bool   `json:"tls,omitempty"`
	// Or an address elsewhere, such as a sign-in page. https only.
	URL string `json:"url,omitempty"`
	// A form: fields the admin fills in and sends back under ID and Key. Text
	// is its title, Submit the label of its button.
	ID     string  `json:"id,omitempty"`
	Key    string  `json:"key,omitempty"`
	Submit string  `json:"submit,omitempty"`
	Fields []Field `json:"fields,omitempty"`
}

// Field is one of a form.
type Field struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"` // text | lines | check | time | many
	Value   string   `json:"value,omitempty"`
	Options []Choice `json:"options,omitempty"` // of many: the boxes to tick
	Help    string   `json:"help,omitempty"`    // behind an "i"
}

// Choice is one box of a field of many.
type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitempty"` // a name in the icons of the page
}

// answers reports whether v fills in this form and nothing else.
func (b Block) answers(v map[string]string) bool {
	n := 0
	for _, f := range b.Fields {
		x, ok := v[f.Key]
		if !ok {
			continue
		}
		n++
		switch f.Type {
		case "check":
			if x != "true" && x != "false" {
				return false
			}
		case "time":
			if x != "" && !reClock.MatchString(x) {
				return false
			}
		case "many":
			for _, one := range strings.Split(x, ",") {
				if one != "" && !slices.ContainsFunc(f.Options, func(c Choice) bool { return c.Value == one }) {
					return false
				}
			}
		default:
			if len(x) > 20000 {
				return false
			}
		}
	}
	return n == len(v)
}

func (b Block) validForm() bool {
	if !reKey.MatchString(b.ID) || b.Submit == "" || len(b.Fields) == 0 || len(b.Fields) > 30 || len(b.Key) > 64 {
		return false
	}
	return !slices.ContainsFunc(b.Fields, func(f Field) bool {
		return !reKey.MatchString(f.Key) || f.Label == "" || !slices.Contains([]string{"text", "lines", "check", "time", "many"}, f.Type) ||
			len(f.Options) > 600 || slices.ContainsFunc(f.Options, func(c Choice) bool { return c.Value == "" || c.Label == "" || strings.Contains(c.Value, ",") })
	})
}

// Button is one the admin can press on a row of a table.
type Button struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Confirm string `json:"confirm,omitempty"` // asked first
}

type Stat struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Tab struct {
	Title  string  `json:"title"`
	Blocks []Block `json:"blocks"`
}

type pageData struct {
	Blocks []Block `json:"blocks,omitempty"`
	Tabs   []Tab   `json:"tabs,omitempty"`
	// Icons are pictures the choices of forms show: SVG in base64, drawn in the
	// colour of the text, so that no script or style of theirs can act.
	Icons map[string]string `json:"icons,omitempty"`
}

var reIcon = regexp.MustCompile(`^[A-Za-z0-9+/]+={0,2}$`)

var reClock = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

var rePath = regexp.MustCompile(`^/(([a-zA-Z0-9._~\-?=&][a-zA-Z0-9._~/\-?=&]{0,200})?)$`) // never "//host"

func (b Block) valid() bool {
	switch b.Type {
	case "heading", "text", "notice":
		return b.Text != ""
	case "form":
		return b.validForm()
	case "stats":
		return len(b.Items) > 0
	case "link":
		if b.URL != "" {
			u, err := url.Parse(b.URL)
			return b.Text != "" && b.Port == 0 && b.Path == "" && err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && len(b.URL) <= 500
		}
		return b.Text != "" && b.Port >= 1 && b.Port <= 65535 && (b.Path == "" || rePath.MatchString(b.Path))
	case "table":
		if len(b.Columns) == 0 || len(b.Rows) > 1000 || len(b.Actions) > 4 {
			return false
		}
		if slices.ContainsFunc(b.Rows, func(r []string) bool { return len(r) != len(b.Columns) }) {
			return false
		}
		if len(b.Actions) > 0 && len(b.Keys) != len(b.Rows) {
			return false
		}
		return !slices.ContainsFunc(b.Actions, func(x Button) bool { return !reKey.MatchString(x.ID) || x.Label == "" })
	}
	return false
}

func parsePage(r *http.Request) (json.RawMessage, error) {
	var in pageData
	if err := strict(r, &in); err != nil {
		return nil, err
	}
	if (len(in.Blocks) == 0) == (len(in.Tabs) == 0) {
		return nil, errors.New("a page has either blocks or tabs")
	}
	if len(in.Tabs) > 8 || slices.ContainsFunc(in.Tabs, func(t Tab) bool { return t.Title == "" || len(t.Blocks) == 0 }) {
		return nil, errors.New("at most 8 tabs, each with a title and blocks")
	}
	if len(in.Icons) > 400 {
		return nil, errors.New("at most 400 icons")
	}
	for _, i := range in.Icons {
		if len(i) > 24000 || !reIcon.MatchString(i) {
			return nil, errors.New("an icon is an SVG picture in base64")
		}
	}
	all := in.Blocks
	for _, t := range in.Tabs {
		all = append(all, t.Blocks...)
	}
	if len(all) > 50 {
		return nil, errors.New("a page has at most 50 blocks")
	}
	for i, b := range all {
		if !b.valid() {
			return nil, fmt.Errorf("block %d (%s) is not valid", i+1, b.Type)
		}
	}
	return json.Marshal(in)
}
