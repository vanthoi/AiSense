package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Merging the two machines of a pair. Settings are compared item by item (a
// rule, an alias, a port forward) with what was copied last, so that only what
// was newly made on the other machine is added. What is here stays as it is,
// and what was removed here does not come back. What the program cannot decide,
// something changed or removed there, or a name used on both, it asks the
// administrator about.

// identity is what makes two entries of a list the same one: they may not both
// be there.
func identity(v any) []string {
	m, ok := v.(map[string]any)
	if !ok {
		b, _ := json.Marshal(v)
		return []string{string(b)}
	}
	var keys []string
	// A name may have several addresses.
	if name, _ := m["name"].(string); name != "" && m["ip"] != nil && m["mac"] == nil {
		ip, _ := m["ip"].(string)
		return []string{"name=" + strings.ToLower(name) + " " + ip}
	}
	// Entries without a name of their own that several may share a part of: a
	// domain with two servers, a port with two addresses.
	for _, pair := range [][2]string{{"domain", "ip"}, {"interface", "address"}} {
		a, _ := m[pair[0]].(string)
		b, _ := m[pair[1]].(string)
		if a != "" && b != "" && m["id"] == nil && m["name"] == nil {
			return []string{pair[0] + "=" + strings.ToLower(a) + " " + strings.ToLower(b)}
		}
	}
	for _, k := range []string{"id", "name"} {
		if s, _ := m[k].(string); s != "" {
			keys = append(keys, k+"="+strings.ToLower(s))
		}
	}
	for _, k := range []string{"mac", "domain", "value", "wan", "interface"} {
		if s, _ := m[k].(string); s != "" && len(keys) == 0 {
			keys = append(keys, k+"="+strings.ToLower(s))
		}
	}
	if len(keys) == 0 {
		b, _ := json.Marshal(v)
		keys = []string{string(b)}
	}
	return keys
}

// label names an entry to a person.
func label(path string, v any) string {
	if m, ok := v.(map[string]any); ok {
		for _, k := range []string{"name", "description", "domain", "value", "host", "mac", "network", "id"} {
			if s, _ := m[k].(string); s != "" {
				return path + ": " + s
			}
		}
	}
	if s, ok := v.(string); ok {
		return path + ": " + s
	}
	return path
}

func sum(v any) []byte {
	b, _ := json.Marshal(v)
	s := sha256.Sum256(b)
	return s[:]
}

func generic(v any) (any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return out, d.Decode(&out)
}

// Items sums up every setting and every entry of v, to know later what is new.
func Items(prefix string, v any) (map[string][]byte, error) {
	g, err := generic(v)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, y := range x {
				walk(join(path, k), y)
			}
		case []any:
			for _, y := range x {
				for _, k := range identity(y) {
					out[path+"/"+k] = sum(y)
					// Interfaces are the machine's own, only what hangs on them counts.
					if path == "interfaces" {
						walk(path+"/"+k, y)
					}
				}
			}
		default:
			out[path] = sum(x)
		}
	}
	walk(prefix, g)
	return out, nil
}

func join(path, k string) string {
	if path == "" {
		return k
	}
	return path + "/" + k
}

// Question is one thing only the administrator can decide.
type Question struct {
	Key string `json:"key"`
	// Keys are all the entry goes by.
	Keys  []string `json:"keys,omitempty"`
	Label string   `json:"label"`
	// Kind is what happened there: changed, removed, back (removed here,
	// changed there) or setting.
	Kind  string `json:"kind"`
	Here  string `json:"here"`
	There string `json:"there"`
}

// show writes a value for a person, without anything secret.
func show(v any) string {
	if v == nil {
		return ""
	}
	var clean func(v any) any
	clean = func(v any) any {
		switch x := v.(type) {
		case map[string]any:
			out := map[string]any{}
			for k, y := range x {
				l := strings.ToLower(k)
				if slices.ContainsFunc([]string{"password", "secret", "psk", "key", "hash", "token", "profile"}, func(s string) bool { return strings.Contains(l, s) }) && l != "public_key" {
					y = "•••"
				}
				if k != "id" {
					out[k] = clean(y)
				}
			}
			return out
		case []any:
			out := []any{}
			for _, y := range x {
				out = append(out, clean(y))
			}
			return out
		}
		return v
	}
	b, _ := json.Marshal(clean(v))
	return string(b)
}

// Merger adds to one set of settings what is new in another.
type Merger struct {
	Base map[string][]byte // Items of what the other was given last
	// Theirs answers a question, by its key: true takes what is there.
	Theirs map[string]bool
	// Follow: the other one leads. What was not changed here is updated and
	// removed with it without a question.
	Follow bool
	// Changes is what Follow does without a question; Decline leaves some out.
	Changes []Question
	Decline map[string]bool
	// Keep names lists of which nothing is removed.
	Keep      map[string]bool
	Added     []string
	Questions []Question
}

// Open is how many questions have no answer yet.
func (m *Merger) Open() (n int) {
	for _, q := range m.Questions {
		if _, ok := m.Theirs[q.Key]; !ok {
			n++
		}
	}
	return n
}

// apply notes a change of Follow and says whether to do it.
func (m *Merger) apply(q Question, kind string) bool {
	if m.Decline[q.Key] {
		return false
	}
	q.Kind, q.Here = kind, ""
	m.Changes = append(m.Changes, q)
	return true
}

// ask puts a question and says whether the answer is to take what is there.
func (m *Merger) ask(q Question) bool {
	m.Questions = append(m.Questions, q)
	return m.Theirs[q.Key]
}

func (m *Merger) value(path string, mine, theirs any) any {
	switch t := theirs.(type) {
	case map[string]any:
		x, ok := mine.(map[string]any)
		if !ok {
			if mine != nil {
				return mine
			}
			x = map[string]any{}
		}
		for _, k := range keys(x, t) {
			if v := m.value(join(path, k), x[k], t[k]); v != nil {
				x[k] = v
			}
		}
		return x
	case []any:
		x, _ := mine.([]any)
		return m.list(path, x, t)
	}
	was, known := m.Base[path]
	if known && !bytes.Equal(was, sum(theirs)) && !bytes.Equal(sum(mine), sum(theirs)) &&
		m.ask(Question{Key: path, Label: path, Kind: "setting", Here: show(mine), There: show(theirs)}) {
		return theirs
	}
	return mine
}

func keys(a, b map[string]any) []string {
	var out []string
	for k := range a {
		out = append(out, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// unchanged says whether an entry here is still what was received.
func (m *Merger) unchanged(path string, v any) bool {
	for _, k := range identity(v) {
		if was, ok := m.Base[path+"/"+k]; ok {
			return bytes.Equal(was, sum(v))
		}
	}
	return false
}

func (m *Merger) list(path string, mine, theirs []any) []any {
	at := map[string]int{}
	for i, v := range mine {
		for _, k := range identity(v) {
			at[k] = i
		}
	}
	there := map[string]bool{}
	for _, v := range theirs {
		ids := identity(v)
		var found, known, same bool
		var i int
		for _, k := range ids {
			there[k] = true
			if j, ok := at[k]; ok {
				found, i = true, j
			}
			if was, ok := m.Base[path+"/"+k]; ok {
				known = true
				same = same || bytes.Equal(was, sum(v))
			}
		}
		q := Question{Key: path + "/" + ids[0], Label: label(path, v), There: show(v)}
		for _, k := range ids {
			q.Keys = append(q.Keys, path+"/"+k)
		}
		switch {
		case path == "interfaces":
			// The machine's own, only what hangs on them is merged.
			if found {
				mine[i] = m.value(q.Key, mine[i], v)
			}
		case found && m.Follow:
			// Updated, if this side left it as it was received.
			if same || bytes.Equal(sum(mine[i]), sum(v)) {
				break
			}
			if m.unchanged(path, mine[i]) {
				if m.apply(q, "update") {
					mine[i] = v
				}
				break
			}
			q.Kind, q.Here = "changed", show(mine[i])
			if m.ask(q) {
				mine[i] = v
			}
		case found:
			// Changed there, or a new one with a name that is taken here.
			if !same && !bytes.Equal(sum(mine[i]), sum(v)) {
				q.Kind, q.Here = "changed", show(mine[i])
				if m.ask(q) {
					mine[i] = v
				}
			}
		case !known:
			// Made on both sides on its own, so under two IDs: asked, and what
			// is taken stands where the one made here stood.
			if j, kind := m.twin(path, mine, theirs, v); j >= 0 {
				asked := Question{Key: "twin/" + q.Key, Keys: q.Keys, Label: q.Label, Kind: kind, Here: show(mine[j]), There: show(v)}
				if m.ask(asked) {
					mine[j] = v
					for _, k := range ids {
						at[k] = j
					}
				}
				break
			}
			if m.Follow && !m.apply(q, "add") {
				break
			}
			for _, k := range ids {
				at[k] = len(mine)
			}
			mine = append(mine, v)
			m.Added = append(m.Added, q.Label)
		case !same:
			if q.Kind = "back"; m.ask(q) {
				mine = append(mine, v)
			}
		}
	}
	if path == "interfaces" {
		return mine
	}
	// Removed there, still here.
	return slices.DeleteFunc(mine, func(v any) bool {
		ids := identity(v)
		if slices.ContainsFunc(ids, func(k string) bool { return there[k] }) ||
			!slices.ContainsFunc(ids, func(k string) bool { _, ok := m.Base[path+"/"+k]; return ok }) {
			return false
		}
		if m.Keep[path] {
			return false
		}
		q := Question{Key: path + "/" + ids[0], Label: label(path, v), Kind: "removed", Here: show(v)}
		for _, k := range ids {
			q.Keys = append(q.Keys, path+"/"+k)
		}
		if m.Follow && m.unchanged(path, v) {
			return m.apply(q, "remove")
		}
		return m.ask(q)
	})
}

// twins lists what makes two entries do the same job, and what they do.
var twins = map[string]struct{ match, does []string }{
	"rules": {[]string{"interface", "ifaces", "out", "proto", "family", "src", "dst", "src_port", "dst_port", "src_not", "dst_not", "schedule"},
		[]string{"action", "gateway"}},
	"port_forwards": {[]string{"interface", "proto", "port", "to", "src"}, []string{"target", "target_port"}},
}

// twin finds the entry made here that does the job of one that arrives: kind is
// "same" when both do the same with it, "clash" when not, and -1 when none.
func (m *Merger) twin(path string, mine, theirs []any, v any) (int, string) {
	t, listed := twins[path]
	entry, ok := v.(map[string]any)
	if !listed || !ok || entry["enabled"] != true {
		return -1, ""
	}
	alike := func(a, b map[string]any, keys []string) bool {
		return !slices.ContainsFunc(keys, func(k string) bool { return !bytes.Equal(sum(a[k]), sum(b[k])) })
	}
	there := map[string]bool{}
	for _, y := range theirs {
		for _, k := range identity(y) {
			there[k] = true
		}
	}
	for j, y := range mine {
		have, ok := y.(map[string]any)
		if !ok || have["enabled"] != true || !alike(have, entry, t.match) ||
			// Only one made here: not the other side's, now or before.
			slices.ContainsFunc(identity(y), func(k string) bool { _, known := m.Base[path+"/"+k]; return known || there[k] }) {
			continue
		}
		if alike(have, entry, t.does) {
			return j, "same"
		}
		return j, "clash"
	}
	return -1, ""
}

// Add puts into mine what is new in theirs, and returns the result.
func (m *Merger) Add(prefix string, mine, theirs, out any) error {
	a, err := generic(mine)
	if err != nil {
		return err
	}
	b, err := generic(theirs)
	if err != nil {
		return err
	}
	j, err := json.Marshal(m.value(prefix, a, b))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(j, out); err != nil {
		return fmt.Errorf("merging: %w", err)
	}
	return nil
}
