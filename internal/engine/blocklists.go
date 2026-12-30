package engine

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

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/dnslog"
	"aisense/internal/geoip"
	"aisense/internal/trace"
)

// blockReader is the part of the kernel check for the block lists.
type blockReader interface {
	Blocklist() (string, error) // our table of block lists, without addresses
}

type blocked struct {
	rules    string // the table without addresses, "" for none
	version  int    // of the addresses in it
	baseline string
	failed   bool // the last load did not work, so the table is an older one

	names string // the file of blocked names, "" for none
	made  string // what names was made from
	count int    // of the blocked names
	paged bool   // names is configuration that leads to the block page
}

func (NFT) Blocklist() (string, error) {
	return nftOut(append([]string{"-s", "-t", "list", "table"}, strings.Fields(compile.BlockTable)...)...)
}

// blocklists puts the lists of c in the kernel. With the same rules as before
// only the addresses are replaced, so the counters go on. A failure is shown
// to the admin but never keeps the rest of the network from starting. e.mu is
// held.
func (e *Engine) blocklists(c *config.Config, force bool) {
	rules, version := compile.Blocklists(c, e.res), e.Lists.Version()
	if !force && !e.block.failed && rules == e.block.rules && version == e.block.version {
		return
	}
	err := e.loadBlocklists(c, rules, force)
	if err != nil {
		if e.blockErr != err.Error() {
			trace.Errorf("block lists: %v", err)
		}
		e.blockErr, e.block.failed = err.Error(), true
		return
	}
	e.block.version, e.block.failed, e.blockErr = version, false, ""
}

func (e *Engine) loadBlocklists(c *config.Config, rules string, force bool) error {
	if rules == "" {
		if e.block.rules == "" && !e.block.failed && !force {
			return nil
		}
		if err := e.run("table "+compile.BlockTable+"\ndelete table "+compile.BlockTable+"\n", "nft", "-f", "-"); err != nil {
			return err
		}
		e.block.rules, e.block.baseline, e.block.failed = "", "", false
		return nil
	}
	same := !force && !e.block.failed && rules == e.block.rules
	var b strings.Builder
	if !same {
		b.WriteString(rules)
	}
	for _, l := range c.Blocklists.Active() {
		set := compile.SetOf(l)
		if set == "" {
			continue
		}
		if same {
			b.WriteString("flush set " + compile.BlockTable + " " + set + "\n")
		}
		b.WriteString(compile.BlockElements(set, e.Lists.Entries(l)))
	}
	// One transaction: there is no moment without the old or the new addresses.
	if err := e.run(b.String(), "nft", "-f", "-"); err != nil {
		return err
	}
	e.block.rules = rules
	if r, ok := e.kernel.(blockReader); ok && !same {
		got, err := r.Blocklist()
		if err != nil {
			return err
		}
		e.block.baseline = got
	}
	return nil
}

// blockNames writes the file of blocked names for dnsmasq and reports whether
// it changed. e.mu is held.
func (e *Engine) blockNames(c *config.Config) bool {
	if e.paths.DNSBlock == "" {
		return false
	}
	// Making the file takes a moment with large lists.
	b, _ := json.Marshal([]any{c.Blocklists, c.DNS})
	made := fmt.Sprint(e.Lists.Version(), string(b))
	if made == e.block.made {
		return false
	}
	n := e.Lists.Names(c)
	to := ""
	if c.Blocklists.Paged() {
		to = config.BlockIP
	}
	text := n.Servers(to)
	old, _ := os.ReadFile(e.paths.DNSBlock)
	if text != string(old) {
		var err error
		if text == "" {
			err = os.Remove(e.paths.DNSBlock)
		} else if err = os.MkdirAll(filepath.Dir(e.paths.DNSBlock), 0o755); err == nil {
			err = WriteFile(e.paths.DNSBlock, []byte(text), 0o644) // dnsmasq is not root
		}
		if err != nil {
			trace.Errorf("the list of blocked names cannot be written: %v", err)
			e.blockErr = err.Error()
			return false
		}
	}
	e.Lists.Use(n)
	e.block.names, e.block.made, e.block.count, e.block.paged = text, made, n.Count(), to != ""
	return text != string(old)
}

// onlyBlocked has journald drop, before they are written, the lines about
// questions that were answered as usual: much writing that wears out an SSD,
// and a record of every site visited.
const onlyBlocked = "# Written by AiSense.\n[Service]\nLogFilterPatterns=~^[0-9]+ [0-9a-fA-F.:]+(%[^ /]+)?/[0-9]+ (?!config [^ .]+\\.\\S+ is (NXDOMAIN|10\\.10\\.10\\.1)$)\n"

// The log of dnsmasq goes to a part of the journal in memory (see dnslog): on
// disk the journal rewrites tens of kilobytes for every line.
const (
	unitHead     = "# Written by AiSense.\n[Service]\n"
	inMemory     = unitHead + "LogNamespace=" + dnslog.Namespace + "\n"
	memoryLimits = "# Written by AiSense.\n[Journal]\nStorage=volatile\nRuntimeMaxUse=32M\nRuntimeMaxFileSize=4M\nMaxLevelSyslog=debug\n"
)

// quietDNS sets the unit of dnsmasq: its log in memory, and the filter unless
// every question is asked to be recorded. It reports whether dnsmasq has to be
// started again for it.
func (e *Engine) quietDNS(c *config.Config) bool {
	p := e.paths.DNSQuiet
	if p == "" {
		return false
	}
	filter := ""
	if !c.DNS.LogQueries {
		filter = strings.TrimPrefix(onlyBlocked, unitHead)
	}
	cur, _ := os.ReadFile(p)
	if string(cur) == inMemory+filter {
		return false
	}
	// Under /run beside the unit settings: both are made again at every start.
	if p := e.paths.DNSJournal; p != "" {
		e.logIf(os.MkdirAll(filepath.Dir(p), 0o755))
		e.logIf(writeFile(p, []byte(memoryLimits)))
	}
	// The part of the journal is opened before dnsmasq is told of it: systemd
	// cannot stop or start a unit whose log has nowhere to go. Without it the
	// log stays where it was, rather than leaving the network without DNS.
	want := inMemory + filter
	if err := e.run("", "systemctl", "start", "systemd-journald@"+dnslog.Namespace+".socket", "systemd-journald-varlink@"+dnslog.Namespace+".socket"); err != nil {
		trace.Warnf("the log of DNS and DHCP stays on disk, its place in memory cannot be opened: %v", err)
		want = unitHead + filter
		if string(cur) == want {
			return false
		}
	}
	e.logIf(os.MkdirAll(filepath.Dir(p), 0o755))
	e.logIf(writeFile(p, []byte(want)))
	e.logIf(os.Chmod(p, 0o644)) // systemd complains of unit settings it alone can read
	e.logIf(e.run("", "systemctl", "daemon-reload"))
	return true
}

// dnsmasqConf is the configuration of dnsmasq with what blocking adds to it.
func (e *Engine) dnsmasqConf(c *config.Config) string {
	s := compile.Dnsmasq(resolving(c))
	if e.block.names != "" {
		if e.block.paged {
			s += "conf-file=" + e.paths.DNSBlock + "\n"
		} else {
			s += "servers-file=" + e.paths.DNSBlock + "\n"
		}
	}
	// "extra" says who asked. What of it reaches the disk: see quietDNS.
	if c.DNS.LogQueries || e.block.names != "" && !c.Blocklists.NoNameLog {
		s += "log-queries=extra\n"
	}
	return s
}

// reloadNames makes dnsmasq read the file of blocked names again, without the
// short gap of a restart.
func (e *Engine) reloadNames() error {
	if e.block.paged { // only a restart reads configuration again
		return e.run("", "systemctl", "restart", "dnsmasq")
	}
	return e.run("", "systemctl", "kill", "--signal=HUP", "--kill-whom=main", "dnsmasq.service")
}

// auditBlocklists brings back what something removed or changed.
func (e *Engine) auditBlocklists() {
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	if e.block.names != "" {
		if b, err := os.ReadFile(e.paths.DNSBlock); err != nil || string(b) != e.block.names {
			err := WriteFile(e.paths.DNSBlock, []byte(e.block.names), 0o644)
			if err == nil {
				err = e.reloadNames()
			}
			e.incident("The list of blocked names was changed or deleted", e.paths.DNSBlock, err)
		}
	}
	r, ok := e.kernel.(blockReader)
	if !ok || e.block.rules == "" {
		return
	}
	got, err := r.Blocklist()
	if err == nil && got == e.block.baseline {
		return
	}
	detail := diff(e.block.baseline, got)
	if err != nil {
		detail = err.Error()
	}
	e.blocklists(c, true)
	var failed error
	if e.blockErr != "" {
		failed = errors.New(e.blockErr)
	}
	e.incident("The block lists in the kernel were changed outside AiSense", detail, failed)
}

// ReloadBlocklists puts newly downloaded addresses in the kernel.
func (e *Engine) ReloadBlocklists() {
	e.mu.Lock()
	defer e.mu.Unlock()
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	e.blocklists(c, false)
	if e.blockNames(c) {
		dm := e.dnsmasqConf(c)
		var err error
		if cur, _ := os.ReadFile(e.paths.Dnsmasq); string(cur) != dm {
			if err = writeFile(e.paths.Dnsmasq, []byte(dm)); err == nil {
				err = e.run("", "systemctl", "restart", "dnsmasq")
			}
		} else {
			err = e.reloadNames()
		}
		e.logIf(err)
	}
}

// ListStatus is a block list as shown to the admin.
type ListStatus struct {
	ID      string    `json:"id"`
	Count   int       `json:"count"`
	Updated time.Time `json:"updated,omitzero"`
	Error   string    `json:"error,omitempty"`
	In      uint64    `json:"blocked_in"` // packets since the rules were last built
	Out     uint64    `json:"blocked_out"`
}

// BlockState is all lists, and the admin's own entries under "deny".
type BlockState struct {
	Lists []ListStatus `json:"lists"`
	Deny  ListStatus   `json:"deny"`
	Names int          `json:"names"` // blocked by DNS
	Geo   geoip.State  `json:"geo"`
}

// BlockStatus reports the lists of the draft, so that a new one shows up.
func (e *Engine) BlockStatus() BlockState {
	e.mu.Lock()
	lists := slices.Clone(e.draft.Blocklists.Lists)
	on, names := e.block.rules != "", e.block.count
	e.mu.Unlock()
	counts := map[string]uint64{}
	if on {
		counts = blockCounters()
	}
	out := BlockState{Lists: []ListStatus{}, Deny: ListStatus{ID: "deny", In: counts["in_deny"], Out: counts["out_deny"]}, Names: names, Geo: e.Geo.State()}
	for _, l := range lists {
		s := e.Lists.State(l)
		out.Lists = append(out.Lists, ListStatus{ID: l.ID, Count: s.Count, Updated: s.Updated, Error: s.Error, In: counts["in_"+l.ID], Out: counts["out_"+l.ID]})
	}
	return out
}

// UpdateBlocklist downloads one list of the draft now.
func (e *Engine) UpdateBlocklist(ctx context.Context, id string) error {
	e.mu.Lock()
	lists := slices.Clone(e.draft.Blocklists.Lists)
	e.mu.Unlock()
	for _, l := range lists {
		if l.ID == id {
			return e.Lists.Update(ctx, l, true)
		}
	}
	return errors.New("no such block list")
}

func blockCounters() map[string]uint64 {
	out := map[string]uint64{}
	s, err := nftOut(append([]string{"-j", "list", "counters", "table"}, strings.Fields(compile.BlockTable)...)...)
	var v struct {
		Nftables []struct {
			Counter *struct {
				Name    string
				Packets uint64
			}
		}
	}
	if err == nil {
		err = json.Unmarshal([]byte(s), &v)
	}
	if err != nil {
		trace.Detail("reading the counters of the block lists: %v", err)
	}
	for _, x := range v.Nftables {
		if x.Counter != nil {
			out[x.Counter.Name] = x.Counter.Packets
		}
	}
	return out
}

// Blocked says which list blocks a name, for the block page. It is told to
// anyone who asks from inside.
func (e *Engine) Blocked(name string) (list, group string) {
	name = config.Domain(name)
	id := e.Lists.Why(name)
	if id == "" {
		return "", ""
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, l := range e.running.Blocklists.Lists {
		if l.ID == id {
			return l.Name, l.Group
		}
	}
	return "", "" // an entry of the admin's own
}
