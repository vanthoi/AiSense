package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/rescue"
	"aisense/internal/trace"
)

// Kernel reads back what nftables is really enforcing.
type Kernel interface {
	Table() (string, error)    // our table, without counters
	Tables() ([]string, error) // every table, as "family name"
	Bans() ([]Ban, error)      // addresses blocked by the attack protection
}

type NFT struct{}

func nftOut(args ...string) (string, error) {
	ctx, end := context.WithTimeout(context.Background(), 45*time.Second)
	defer end()
	b, e, err := rescue.NFT.Run(ctx, "", args...)
	if err != nil {
		err = fmt.Errorf("nft: %w: %s", err, bytes.TrimSpace(e))
	}
	return string(b), err
}

func (NFT) Table() (string, error) {
	s, err := nftOut(append([]string{"-s", "list", "table"}, strings.Fields(compile.Table)...)...)
	return compile.StripDynamic(s), err
}

func (NFT) Tables() ([]string, error) {
	s, err := nftOut("list", "tables")
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if t, ok := strings.CutPrefix(l, "table "); ok {
			out = append(out, t)
		}
	}
	return out, err
}

type Incident struct {
	Time   time.Time `json:"time"`
	What   string    `json:"what"`
	Detail string    `json:"detail"`
	Fixed  bool      `json:"fixed"`
}

type AuditState struct {
	Last      time.Time  `json:"last"`
	OK        bool       `json:"ok"`
	Foreign   []string   `json:"foreign_tables"`
	Incidents []Incident `json:"incidents"` // newest first
}

func (p Paths) incidents() string { return filepath.Join(p.State, "incidents.json") }

var reTag = regexp.MustCompile(`comment "([rf]:[a-z0-9]+)"`)

func tags(s string) string {
	var out []string
	for _, m := range reTag.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

// load puts a ruleset in the kernel and reads it back. The read-back becomes
// the baseline for Audit, after checking that exactly the intended rules are
// there: nothing missing, and nothing left over from a deleted rule.
func (e *Engine) load(rs string) error {
	if e.BeforeLoad != nil {
		e.BeforeLoad()
	}
	var bans []Ban
	if e.kernel != nil && strings.Contains(rs, "set "+compile.BanScan) {
		bans, _ = e.kernel.Bans() // blocked addresses stay blocked
	}
	var keep string
	if e.kernel != nil {
		keep = e.learned(rs)
	}
	if err := e.run(rs, "nft", "-f", "-"); err != nil {
		return err
	}
	if keep != "" {
		e.logIf(e.run(keep, "nft", "-f", "-"))
	}
	e.loaded = rs
	e.logIf(e.addBans(bans))
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	e.fill(rs, c.Protect.Trusted)
	if e.kernel == nil {
		return nil
	}
	got, err := e.kernel.Table()
	if err != nil {
		return err
	}
	if tags(got) != tags(rs) {
		return errors.New("the rules in the kernel do not match the configuration just loaded")
	}
	e.baseline, e.reader = got, rescue.NFT.ID()
	return nil
}

// Audit compares the kernel and the files on disk with what AiSense put
// there, repairs differences and records them.
//
// It catches mistakes, conflicting software and simple tampering. Someone with
// root can also stop AiSense itself, so it does not replace securing the host.
func (e *Engine) Audit() AuditState {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.kernel == nil || e.loaded == "" {
		return e.audit
	}
	ok := true
	got, err := e.kernel.Table()
	if id := rescue.NFT.ID(); err == nil && got != e.baseline && id != e.reader {
		// Another version of nft may write the same rules differently. They are
		// loaded again, so that a change hidden behind this does not stay.
		trace.Warnf("nft was updated and shows the rules differently, loading them again")
		if e.logIf(e.load(e.loaded)); e.reader == id {
			got = e.baseline
		}
	}
	if err != nil || got != e.baseline {
		what, detail := "Rules in the kernel were changed outside AiSense", diff(e.baseline, got)
		if err != nil {
			what, detail = "The AiSense rule table is missing or unreadable", err.Error()
		}
		if who := e.changer.Load(); who != nil {
			detail = "changed by " + *who + "\n" + detail // read before loading, which is a change too
		}
		err := e.load(e.loaded)
		ok = err == nil
		e.incident(what, detail, err)
	}
	if e.boot != "" {
		if b, err := os.ReadFile(e.paths.Ruleset()); err != nil || string(b) != e.boot {
			err := writeFile(e.paths.Ruleset(), []byte(e.boot))
			ok = ok && err == nil
			e.incident("The rule file used at boot was changed or deleted", e.paths.Ruleset(), err)
		}
	}
	e.auditBlocklists()
	// Reported, not reverted: "aisense passwd" and "aisense setup" edit this file
	// and expect a restart.
	if b, _ := os.ReadFile(e.paths.Config); string(b) != e.disk && checkConfig(b) != nil {
		err := writeFile(e.paths.Config, []byte(e.disk))
		ok = ok && err == nil
		e.incident("The configuration file was damaged or deleted", e.paths.Config, err)
	} else if string(b) != e.disk {
		e.disk = string(b)
		e.incident("The configuration file was changed outside the web page", e.paths.Config+
			" (AiSense keeps using the old configuration until the service restarts)", errors.New("warning only"))
	}
	e.audit.Foreign = []string{}
	if ts, err := e.kernel.Tables(); err == nil {
		for _, t := range ts {
			if t != compile.Table && t != compile.BlockTable && t != countTable {
				e.audit.Foreign = append(e.audit.Foreign, t)
			}
		}
	}
	e.audit.Last, e.audit.OK = time.Now(), ok
	return e.auditCopy()
}

func (e *Engine) auditCopy() AuditState {
	a := e.audit
	a.Incidents = append([]Incident{}, a.Incidents...)
	a.Foreign = append([]string{}, a.Foreign...)
	return a
}

// Note records something the admin should know about; err says it is not solved.
func (e *Engine) Note(what, detail string, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.incident(what, detail, err)
}

func (e *Engine) incident(what, detail string, err error) {
	i := Incident{Time: time.Now(), What: what, Detail: detail, Fixed: err == nil}
	log.Printf("WARNING: %s (fixed: %v): %s", what, i.Fixed, strings.ReplaceAll(detail, "\n", " | "))
	// A failure that repeats every minute must not push out older entries.
	if l := e.audit.Incidents; len(l) > 0 && !i.Fixed && !l[0].Fixed && l[0].What == what && l[0].Detail == detail {
		l[0].Time = i.Time
	} else {
		e.audit.Incidents = slices.Insert(l, 0, i)
	}
	e.audit.Incidents = e.audit.Incidents[:min(len(e.audit.Incidents), 100)]
	b, _ := json.Marshal(e.audit.Incidents)
	e.logIf(writeFile(e.paths.incidents(), b))
}

func (e *Engine) loadIncidents() {
	if b, err := os.ReadFile(e.paths.incidents()); err == nil {
		e.logIf(json.Unmarshal(b, &e.audit.Incidents))
	}
}

// diff lists lines that disappeared (-) and appeared (+), ignoring order.
func diff(want, got string) string {
	count := map[string]int{}
	for _, l := range strings.Split(want, "\n") {
		count[strings.TrimSpace(l)]++
	}
	var add, del []string
	for _, l := range strings.Split(got, "\n") {
		if l = strings.TrimSpace(l); count[l] > 0 {
			count[l]--
		} else {
			add = append(add, "+ "+l)
		}
	}
	for _, l := range strings.Split(want, "\n") {
		if l = strings.TrimSpace(l); count[l] > 0 {
			count[l]--
			del = append(del, "- "+l)
		}
	}
	out := append(del, add...)
	if len(out) == 0 {
		return "the order of the rules changed"
	}
	if len(out) > 20 {
		out = append(out[:20], fmt.Sprintf("… and %d more lines", len(out)-20))
	}
	return strings.Join(out, "\n")
}
