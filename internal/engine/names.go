package engine

import (
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/trace"
)

// aliasNames holds what the names in aliases stand for. It has a lock of its
// own: looking a name up must never happen under the lock of the engine.
type aliasNames struct {
	mu     sync.Mutex
	loaded bool
	found  map[string][]string
	looked map[string]time.Time
}

var lookupHost = func(ctx context.Context, name string) ([]string, error) {
	return net.DefaultResolver.LookupHost(ctx, name)
}

func (e *Engine) namesFile() string { return filepath.Join(e.paths.State, "alias-names.json") }

// read fills the names from disk once, so the rules made at boot, before any
// name can be looked up, are those of the last run.
func (e *Engine) readNames() {
	if e.names.loaded {
		return
	}
	e.names.loaded, e.names.found, e.names.looked = true, map[string][]string{}, map[string]time.Time{}
	if b, err := os.ReadFile(e.namesFile()); err == nil {
		json.Unmarshal(b, &e.names.found)
		if e.names.found == nil {
			e.names.found = map[string][]string{}
		}
	}
}

// expand returns the configuration with the names in its aliases replaced by
// their addresses.
func (e *Engine) expand(c *config.Config) *config.Config {
	if !slices.ContainsFunc(c.Aliases, func(a config.Alias) bool {
		return a.Type == "address" && slices.ContainsFunc(a.Values, config.IsHostName)
	}) {
		return c
	}
	e.names.mu.Lock()
	defer e.names.mu.Unlock()
	e.readNames()
	n := c.Clone()
	for i, a := range n.Aliases {
		if a.Type != "address" {
			continue
		}
		var l []string
		for _, v := range a.Values {
			if config.IsHostName(v) {
				l = append(l, e.names.found[v]...)
			} else {
				l = append(l, v)
			}
		}
		n.Aliases[i].Values = l
	}
	return n
}

// usable keeps the addresses a name may stand for in a rule. A name on a block
// list answers with the block page, which must not get the rights of the name.
func usable(l []string) []string {
	var out []string
	for _, s := range l {
		a, err := netip.ParseAddr(s)
		if err != nil || a.IsUnspecified() || a.IsLoopback() || a.IsLinkLocalUnicast() || a.IsMulticast() || s == config.BlockIP {
			continue
		}
		out = append(out, a.Unmap().String())
	}
	slices.Sort(out)
	out = slices.Compact(out)
	return out[:min(len(out), 64)]
}

// LookNames looks up the names that are due, and reports whether any of them
// stands for something else now. A name that cannot be looked up keeps what it
// had.
func (e *Engine) LookNames(ctx context.Context) (changed bool) {
	c, _ := e.Live()
	want := map[string]bool{}
	for _, a := range c.Aliases {
		for _, v := range a.Values {
			if a.Type == "address" && config.IsHostName(v) {
				want[v] = true
			}
		}
	}
	every := time.Duration(c.Advanced.AliasEvery()) * time.Minute
	e.names.mu.Lock()
	e.readNames()
	var due []string
	for name := range want {
		wait := every
		if len(e.names.found[name]) == 0 {
			wait = 30 * time.Second // nothing yet: ask again soon
		}
		if time.Since(e.names.looked[name]) >= wait {
			due = append(due, name)
		}
	}
	e.names.mu.Unlock()
	for _, name := range due {
		x, cancel := context.WithTimeout(ctx, 5*time.Second)
		l, err := lookupHost(x, name)
		cancel()
		e.names.mu.Lock()
		e.names.looked[name] = time.Now()
		if l = usable(l); err != nil || len(l) == 0 {
			trace.Detail("alias name %s has no address: %v", name, err)
		} else if !slices.Equal(l, e.names.found[name]) {
			e.names.found[name], changed = l, true
		}
		e.names.mu.Unlock()
	}
	if changed {
		e.names.mu.Lock()
		b, _ := json.Marshal(e.names.found)
		e.names.mu.Unlock()
		if err := WriteFile(e.namesFile(), b, 0o600); err != nil {
			trace.Warnf("the addresses of the alias names: %v", err)
		}
	}
	return changed
}

// NamesLoop keeps the names in aliases up to date.
func (e *Engine) NamesLoop(ctx context.Context) {
	for t := time.NewTicker(10 * time.Second); ; {
		if e.LookNames(ctx) {
			e.Refresh()
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
