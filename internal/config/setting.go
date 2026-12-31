package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// The assistant may draft any part of the settings below. What is left out
// lets somebody in, runs commands or chooses where programs come from: the
// assistant reads logs that an attacker can write into, so these stay in the
// hands of the administrator. (Not listed: admin, web, ssh, cron, auth_servers,
// acme, cards, update_source, plugin_catalog.)
var Assistable = []string{"hostname", "interfaces", "aliases", "rules", "port_forwards", "nat", "offload", "dns", "time",
	"shaper", "wake", "ddns", "portal", "pppoe_server", "schedules", "limits", "virtual_ips", "snmp", "upnp", "igmp", "ups",
	"logs", "advanced", "max_states", "log_default_deny", "auto_backup", "protect", "watchdog", "vpn", "relay", "relay6",
	"vlans", "bridges", "laggs", "tunnels", "wireless", "groups", "routing", "openvpn", "openvpn_clients", "ipsec", "blocklists", "ha", "notify", "offbox"}

// Secrets are typed in by the administrator, never written by the assistant and
// never shown to it.
var secretFields = []string{"profile", "password", "password_hash", "psk", "private_key", "shared_key", "key", "ca_key", "tls_key", "secret", "token", "geo_key"}

// isSecret also knows the address of a webhook, which holds its own password.
func isSecret(in, field string) bool {
	return slices.Contains(secretFields, field) || in == "snmp" && (field == "privacy" || field == "community") || in == "webhook" && field == "url" || in == "offbox" && (field == "encrypt" || field == "cloud")
}

// Where a password or token is sent. When one of these changes, the one that
// was kept is not: it would go to the new place. Keys made here stay, whatever
// port they serve on.
var destinations = []string{"host", "url", "server", "provider", "user", "username", "peer", "remote", "port", "security"}

// forget blanks the secrets of every part whose destination changed, unless
// this change brought a new one.
func forget(old, new any, typed map[string]bool, in string) {
	switch n := new.(type) {
	case map[string]any:
		o, _ := old.(map[string]any)
		to := destinations
		if in == "offbox" {
			to = append(slices.Clip(to), "kind", "address")
		}
		moved := o != nil && slices.ContainsFunc(to, func(k string) bool { return !reflect.DeepEqual(o[k], n[k]) })
		for k, v := range n {
			if isSecret(in, k) {
				if s, ok := v.(string); ok && moved && (k == "password" || k == "token") && !typed[s] && reflect.DeepEqual(o[k], v) {
					delete(n, k)
				}
				continue
			}
			// The two of a pair never send their password: they prove they know it.
			if k != "ha" {
				forget(o[k], v, typed, k)
			}
		}
	case []any:
		l, _ := old.([]any)
		for _, x := range n {
			var was any
			for _, y := range l {
				if a, b := itemName(x), itemName(y); len(a) > 0 && len(b) > 0 && a[0] == b[0] {
					was = y
				}
			}
			forget(was, x, typed, in)
		}
	}
}

// Also the administrator's alone, inside parts that are otherwise open.
var closedFields = []string{"logs/remote", "portal/html"}

// standsFor takes the place of a secret while a proposal is checked.
const standsFor = "to-be-typed-by-the-administrator-1A"

// Some secrets have a form of their own, which the placeholder must have too.
var standsForField = map[string]string{
	"token": "1000000000:to-be-typed-by-the-administrator-1A",
	"url":   "https://to-be-typed.invalid/by-the-administrator",
}

// Scrub returns v as JSON data with the secrets blanked.
func Scrub(v any) any {
	b, _ := json.Marshal(v)
	var x any
	json.Unmarshal(b, &x)
	var walk func(string, any)
	walk = func(in string, x any) {
		switch x := x.(type) {
		case map[string]any:
			for k, v := range x {
				if s, ok := v.(string); ok && s != "" && isSecret(in, k) {
					x[k] = "(set)"
				} else {
					walk(k, v)
				}
			}
		case []any:
			for _, v := range x {
				walk(in, v)
			}
		}
	}
	walk("", x)
	return x
}

// Shape describes the fields of one part of the settings.
func Shape(section string) (any, error) {
	if !slices.Contains(Assistable, section) {
		return nil, fmt.Errorf("the assistant cannot change %q", section)
	}
	var walk func(t reflect.Type, in, at string, depth int) any
	walk = func(t reflect.Type, in, at string, depth int) any {
		switch t.Kind() {
		case reflect.Pointer:
			return walk(t.Elem(), in, at, depth)
		case reflect.Slice:
			return []any{walk(t.Elem(), in, at, depth+1)}
		case reflect.Struct:
			m := map[string]any{}
			for i := range t.NumField() {
				f := t.Field(i)
				name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
				if name == "" || name == "-" || depth > 6 {
					continue
				}
				switch where := at + "." + name; {
				case made[where]:
					m[name] = secretMade
				case name == "profile":
					m[name] = "pasted by the administrator on the OpenVPN page: leave it out"
				case isSecret(in, name):
					m[name] = "secret, " + hints[where] + ": typed by the administrator. Leave it out of value, point path at the object that holds it (a new list entry: .../-) and name it in secrets"
				default:
					m[name] = walk(f.Type, name, where, depth+1)
				}
			}
			return m
		}
		kind := t.Kind().String()
		switch t.Kind() {
		case reflect.Float64:
			kind = "number"
		case reflect.Int:
			kind = "integer"
		}
		if h := hints[at]; h != "" {
			return kind + ": " + h
		}
		return kind
	}
	t, ok := fieldType(reflect.TypeFor[Config](), section)
	if !ok {
		return nil, fmt.Errorf("no settings named %q", section)
	}
	return walk(t, section, section, 0), nil
}

func fieldType(t reflect.Type, name string) (reflect.Type, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, false
	}
	for i := range t.NumField() {
		if n, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); n == name {
			return t.Field(i).Type, true
		}
	}
	return nil, false
}

// itemName finds one entry of a list.
func itemName(x any) []string {
	m, _ := x.(map[string]any)
	var out []string
	for _, k := range []string{"id", "name", "mac"} {
		if s, ok := m[k].(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

func merge(old, new any) any {
	n, ok := new.(map[string]any)
	o, was := old.(map[string]any)
	if !ok || !was {
		return new
	}
	for k, v := range n {
		if v == nil {
			delete(o, k)
		} else {
			o[k] = merge(o[k], v)
		}
	}
	return o
}

func closed(path []string, v any) error {
	if slices.Contains(closedFields, strings.Join(path, "/")) {
		return fmt.Errorf("the assistant cannot change %s", strings.Join(path, "/"))
	}
	if n := len(path); n > 1 && isSecret(path[n-2], path[n-1]) || n == 1 && isSecret("", path[0]) {
		return fmt.Errorf("%s is secret: leave it out and name it in secrets", path[len(path)-1])
	}
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if err := closed(append(slices.Clip(path), k), x); err != nil {
				return err
			}
		}
	case []any:
		for _, x := range v {
			if err := closed(path, x); err != nil {
				return err
			}
		}
	}
	return nil
}

// Some lists name their entries in a fixed way.
var idPrefix = map[string]string{"vlans": "vlan", "bridges": "bridge", "laggs": "lagg", "tunnels": "tunnel", "groups": "grp"}

func (c *Config) newItemID(section string) string {
	prefix, ok := idPrefix[section]
	if !ok { // some lists want a letter first
		return "a" + NewID()
	}
	used := map[string]bool{}
	for _, v := range c.VLANs {
		used[v.ID] = true
	}
	for _, v := range c.Bridges {
		used[v.ID] = true
	}
	for _, v := range c.Laggs {
		used[v.ID] = true
	}
	for _, v := range c.Tunnels {
		used[v.ID] = true
	}
	for _, v := range c.Groups {
		used[v.ID] = true
	}
	for n := 1; ; n++ {
		if id := prefix + strconv.Itoa(n); !used[id] {
			return id
		}
	}
}

// fillIDs gives the list entries in v, of type t, the ID they lack. entry says
// that v itself is one.
func (c *Config) fillIDs(t reflect.Type, v any, section string, entry bool) (added bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch v := v.(type) {
	case []any:
		if t.Kind() == reflect.Slice {
			t = t.Elem()
		}
		for _, x := range v {
			added = c.fillIDs(t, x, section, true) || added
		}
	case map[string]any:
		if t.Kind() != reflect.Struct {
			return false
		}
		if _, has := fieldType(t, "id"); has && entry && (v["id"] == nil || v["id"] == "") {
			v["id"], added = c.newItemID(section), true
		}
		for k, x := range v {
			if f, ok := fieldType(t, k); ok {
				added = c.fillIDs(f, x, section, false) || added
			}
		}
	}
	return added
}

// set changes one place of the settings: o.Path leads to it, o.Value is JSON.
// An object is merged into what is there, null removes, and "-" adds to a list.
// Each field named in o.Secrets gets the value secrets has for it.
func (c *Config) set(o *Operation, secrets map[string]string) error {
	path := strings.Split(strings.Trim(o.Path, "/"), "/")
	if !slices.Contains(Assistable, path[0]) {
		return fmt.Errorf("the assistant cannot change %q", path[0])
	}
	var value any
	if err := json.Unmarshal([]byte(o.Value), &value); err != nil {
		return fmt.Errorf("value is not JSON: %w", err)
	}
	var names []string // of the path, without the entries of lists
	t := reflect.TypeFor[Config]()
	for _, p := range path {
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Kind() == reflect.Slice {
			t = t.Elem()
			continue
		}
		f, ok := fieldType(t, p)
		if !ok {
			return fmt.Errorf("there is no setting %q in %s", p, o.Path)
		}
		names, t = append(names, p), f
	}
	if err := closed(names, value); err != nil {
		return err
	}
	// Entries of lists that are known by ID get one now, inside what is set as
	// well, so that what was shown is what is approved.
	if path[0] != "interfaces" && c.fillIDs(t, value, path[0], path[len(path)-1] == "-") {
		b, _ := json.Marshal(value)
		o.Value = string(b)
	}
	typed := map[string]bool{}
	for _, s := range o.Secrets {
		m, ok := value.(map[string]any)
		// An rclone section is many lines: it is pasted on its own page.
		if !ok || !isSecret(path[len(path)-1], s) || s == "password_hash" || s == "cloud" {
			return fmt.Errorf("%q cannot be asked for here", s)
		}
		v := secrets[s]
		if v == "" {
			v = standsFor
			if x, ok := standsForField[s]; ok {
				v = x
			}
		}
		m[s], typed[v] = v, true
	}
	b, _ := json.Marshal(c)
	var all, before map[string]any
	json.Unmarshal(b, &all)
	json.Unmarshal(b, &before)
	out, err := put(all, path, value)
	if err != nil {
		return fmt.Errorf("%s: %w", o.Path, err)
	}
	// A new rule that blocks has to stand before what lets everything through.
	if o.Path == "rules/-" {
		if m, ok := out.(map[string]any); ok {
			if l, ok := m["rules"].([]any); ok && len(l) > 1 {
				action, _ := value.(map[string]any)["action"].(string)
				if onTop(o.Position, action) {
					m["rules"] = append([]any{l[len(l)-1]}, l[:len(l)-1]...)
				}
			}
		}
	}
	forget(before, out, typed, "")
	b, _ = json.Marshal(out)
	var n Config
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&n); err != nil {
		return fmt.Errorf("%s: %w", o.Path, err)
	}
	// A new interface gets its system name as the pages give it: its ID.
	for k := range n.Interfaces {
		if i := &n.Interfaces[k]; i.Device == "" && c.Iface(i.ID) == nil {
			i.Device = i.ID
		}
	}
	if o.Path != "" {
		for _, i := range append(slices.Clone(c.Interfaces), n.Interfaces...) {
			if i.Type == "mgmt" && !reflect.DeepEqual(c.Iface(i.ID), n.Iface(i.ID)) {
				return errors.New("the management interface stays as it is")
			}
		}
	}
	n.HA.PeerKey = c.HA.PeerKey // who is trusted is put in by hand
	n.HA.TwoWay = c.HA.TwoWay
	n.Site = c.Site // who fetches from whom is set by hand
	*c = n
	return nil
}

func put(at any, path []string, value any) (any, error) {
	step, last := path[0], len(path) == 1
	if l, ok := at.([]any); ok || (at == nil && step == "-") {
		if step == "-" {
			if !last {
				return nil, errors.New(`"-" must be the end of the path`)
			}
			return append(l, value), nil
		}
		i := slices.IndexFunc(l, func(x any) bool { return slices.Contains(itemName(x), step) })
		if i < 0 {
			return nil, fmt.Errorf("no entry %q", step)
		}
		if last {
			if value == nil {
				return slices.Delete(l, i, i+1), nil
			}
			l[i] = merge(l[i], value)
			return l, nil
		}
		x, err := put(l[i], path[1:], value)
		l[i] = x
		return l, err
	}
	m, ok := at.(map[string]any)
	if !ok {
		if at != nil {
			return nil, fmt.Errorf("%q leads nowhere", step)
		}
		m = map[string]any{} // a part that was empty
	}
	if last {
		if value == nil {
			delete(m, step)
		} else {
			m[step] = merge(m[step], value)
		}
		return m, nil
	}
	x, err := put(m[step], path[1:], value)
	if err != nil {
		return nil, err
	}
	m[step] = x
	return m, nil
}

// Change is one setting a proposal would alter.
type Change struct {
	Path string `json:"path"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

func hideStandsFor(s string) string {
	for _, x := range standsForField {
		s = strings.ReplaceAll(s, x, "(to be typed)")
	}
	return strings.ReplaceAll(s, standsFor, "(to be typed)")
}

// Diff lists what differs between two configurations, secrets blanked.
func Diff(a, b *Config) []Change {
	out := []Change{}
	var walk func(path string, a, b any)
	text := func(v any) string {
		if v == nil {
			return ""
		}
		if s, ok := v.(string); ok {
			return hideStandsFor(s)
		}
		j, _ := json.Marshal(v)
		return hideStandsFor(string(j))
	}
	walk = func(path string, a, b any) {
		if reflect.DeepEqual(a, b) {
			return
		}
		am, aok := a.(map[string]any)
		bm, bok := b.(map[string]any)
		if aok && bok {
			keys := map[string]bool{}
			for k := range am {
				keys[k] = true
			}
			for k := range bm {
				keys[k] = true
			}
			var sorted []string
			for k := range keys {
				sorted = append(sorted, k)
			}
			sort.Strings(sorted)
			for _, k := range sorted {
				walk(path+"/"+k, am[k], bm[k])
			}
			return
		}
		al, aok := a.([]any)
		bl, bok := b.([]any)
		named := func(l []any) bool {
			return !slices.ContainsFunc(l, func(x any) bool { return len(itemName(x)) == 0 })
		}
		if (aok || a == nil) && (bok || b == nil) && named(al) && named(bl) {
			find := func(l []any, name string) any {
				for _, x := range l {
					if itemName(x)[0] == name {
						return x
					}
				}
				return nil
			}
			for _, x := range al {
				walk(path+"/"+itemName(x)[0], x, find(bl, itemName(x)[0]))
			}
			for _, x := range bl {
				if n := itemName(x)[0]; find(al, n) == nil {
					walk(path+"/"+n, nil, x)
				}
			}
			return
		}
		out = append(out, Change{Path: strings.TrimPrefix(path, "/"), Old: text(a), New: text(b)})
	}
	walk("", Scrub(a), Scrub(b))
	return out
}
