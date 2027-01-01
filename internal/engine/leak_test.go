package engine

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"aisense/internal/config"
)

var secretName = regexp.MustCompile(`(?i)pass|secret|token|key|psk|community|privacy|profile`)

// fill puts a marker into every field of the configuration that sounds secret.
func fill(v reflect.Value, path string, depth int) {
	if depth > 6 {
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.CanSet() {
			v.Set(reflect.New(v.Type().Elem()))
			fill(v.Elem(), path, depth+1)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Type().Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if !f.IsExported() || name == "-" {
				continue
			}
			x, p := v.Field(i), path+"."+name
			if x.Kind() == reflect.String && secretName.MatchString(name) {
				x.SetString("LEAK[" + p + "]")
				continue
			}
			fill(x, p, depth+1)
		}
	case reflect.Slice:
		if v.Type().Elem().Kind() == reflect.Struct && v.CanSet() {
			v.Set(reflect.MakeSlice(v.Type(), 1, 1))
			fill(v.Index(0), path+"[]", depth+1)
		}
	}
}

// Public keys and fingerprints of the other side, and the key of a site that
// has to be typed in there: none of them lets anybody in by itself.
var shown = map[string]bool{"LEAK[.ha.peer_key]": true, "LEAK[.ha.password]": true, // emptied when loaded
	"LEAK[.site_sync.receivers[].key]": true, "LEAK[.site_sync.source_key]": true, "LEAK[.vpn.peers[].public_key]": true,
	"LEAK[.vpn.sites[].public_key]": true, "LEAK[.vpn.sites[].shared_key]": true, "LEAK[.ssh.keys[].key]": true}

// A new secret in the configuration has to be hidden here, or listed above.
func TestNoSecretReachesThePage(t *testing.T) {
	c := &config.Config{}
	fill(reflect.ValueOf(c).Elem(), "", 0)
	e := &Engine{draft: c, running: c.Clone()}
	b, err := json.Marshal(e.Snapshot().Draft)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`LEAK\[(\[\]|[^\]])*\]`).FindAll(b, -1) {
		if !shown[string(m)] {
			t.Error("reaches the page:", string(m))
		}
	}
}
