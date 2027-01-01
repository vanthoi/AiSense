package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/diag"
	"aisense/internal/trace"
)

// Cut is a device inside without Internet for a while. It is known by its MAC
// address, so another IP address does not help it.
type Cut struct {
	MAC    string    `json:"mac"`
	IP     string    `json:"ip"`
	Reason string    `json:"reason"`
	Until  time.Time `json:"until"`
}

// strike counts how often an outside address was blocked lately.
type strike struct {
	N     int       `json:"n"`
	Until time.Time `json:"until"` // of the block counted last
}

// held is what outlives a new ruleset and a restart. The kernel sets are filled
// from it.
type held struct {
	Cut      []Cut              `json:"cut,omitempty"`
	Strikes  map[string]*strike `json:"strikes,omitempty"`
	Guests   []Guest            `json:"guests,omitempty"`
	Vouchers []Voucher          `json:"vouchers,omitempty"`
}

// Its own lock: load runs under the engine's.
type holder struct {
	sync.Mutex
	held
	read bool
}

const (
	forget  = 7 * 24 * time.Hour // without a new block, an address starts again
	longest = 7 * 24 * time.Hour // nothing is blocked for good: addresses change hands
	lanMost = time.Hour          // and a device of your own never longer than this
)

// longer is how long the nth block of an address lasts: the admin's steps, never
// shorter than the first one and never longer than a week.
func longer(p config.Protect, n int) time.Duration {
	steps := []int{p.BanMinutes, p.Ban2Minutes, p.Ban3Minutes, p.Ban4Minutes}
	m := steps[min(max(n, 1), len(steps))-1]
	return min(time.Duration(max(m, p.BanMinutes))*time.Minute, longest)
}

var neighbors = diag.Neighbors // tests replace it

func (e *Engine) heldFile() string { return filepath.Join(e.paths.State, "blocks.json") }

// open locks what is held and reads it the first time.
func (e *Engine) open() *holder {
	h := &e.holds
	h.Lock()
	if !h.read {
		h.read = true
		if b, err := os.ReadFile(e.heldFile()); err == nil {
			if err := json.Unmarshal(b, &h.held); err != nil {
				trace.Errorf("%s is damaged, its blocks are lost: %v", e.heldFile(), err)
			}
		}
	}
	if h.Strikes == nil {
		h.Strikes = map[string]*strike{}
	}
	return h
}

func (e *Engine) keepHeld(h *holder) {
	b, err := json.Marshal(h.held)
	if err == nil {
		err = writeFile(e.heldFile(), b)
	}
	e.logIf(err)
}

// CutOff lists the devices without Internet now.
func (e *Engine) CutOff() []Cut {
	h := e.open()
	defer h.Unlock()
	now := time.Now()
	l := slices.DeleteFunc(slices.Clone(h.Cut), func(c Cut) bool { return !now.Before(c.Until) })
	return append([]Cut{}, l...)
}

// fill puts what is held into the kernel. rs is the loaded ruleset: it says
// which sets exist.
func (e *Engine) fill(rs string, trustedList []string) {
	h := e.open()
	defer h.Unlock()
	var b strings.Builder
	if strings.Contains(rs, "set "+compile.Quarantine) {
		for _, c := range h.Cut {
			a, err := netip.ParseAddr(c.IP)
			if s := int(time.Until(c.Until).Seconds()); s > 0 && err == nil && !trusted(trustedList, netip.PrefixFrom(a, a.BitLen())) {
				fmt.Fprintf(&b, "add element %s %s { %s timeout %ds }\n", compile.Table, compile.Quarantine, c.MAC, s)
			}
		}
	}
	if strings.Contains(rs, "set "+compile.PortalSet) {
		h.fillPortal(&b)
	}
	if b.Len() > 0 {
		e.logIf(e.run(b.String(), "nft", "-f", "-"))
	}
}

// forgetStrikes starts an address afresh: the admin let it in.
func (e *Engine) forgetStrikes(a netip.Addr) {
	h := e.open()
	defer h.Unlock()
	delete(h.Strikes, a.String())
	if a.Is6() {
		delete(h.Strikes, net64(a).Addr().String())
	}
	e.keepHeld(h)
}

// count notes the new blocks among the current ones and blocks those that came
// back for longer.
func (e *Engine) count(now time.Time, bans []Ban) {
	c, _ := e.Live()
	p := c.Protect.WithDefaults()
	var more []Ban
	h := e.open()
	changed := false
	for _, b := range bans {
		a, err := netip.ParseAddr(b.IP)
		if err != nil || (b.Set != compile.BanScan && b.Set != compile.BanLogin && b.Set != compile.BanFound) || !outside(a) {
			continue
		}
		s := h.Strikes[b.IP]
		if s == nil {
			s = &strike{}
			h.Strikes[b.IP] = s
		}
		if now.After(s.Until) { // the block counted before has ended: this is a new one
			s.N, changed = s.N+1, true
			s.Until = b.Until
			if d := longer(p, s.N); !p.NoEscalate && s.N > 1 && now.Add(d).After(b.Until.Add(time.Minute)) {
				b.Until, s.Until = now.Add(d), now.Add(d)
				more = append(more, b)
				trace.Warnf("%s came back: blocked for %s this time", b.IP, d)
			}
		}
	}
	for ip, s := range h.Strikes {
		if now.Sub(s.Until) > forget {
			delete(h.Strikes, ip)
			changed = true
		}
	}
	if changed {
		e.keepHeld(h)
	}
	h.Unlock()
	if len(more) == 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, b := range more {
		e.unban(netip.MustParseAddr(b.IP)) // or the entry would keep its own time
	}
	e.logIf(e.addBans(more))
}

// outside says whether an address is one of the Internet.
func outside(a netip.Addr) bool {
	return a.IsGlobalUnicast() && !config.Private(a) && !shared.Contains(a)
}

// Quarantine cuts a device inside off the Internet, for an hour at most.
// It can still reach the local network and the admin page.
func (e *Engine) Quarantine(ip string, d time.Duration, reason string) error {
	a, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return errors.New("that is not an IP address")
	}
	a = a.Unmap().WithZone("")
	if d < time.Minute || d > lanMost {
		return errors.New("a device of your own can be cut off for 1 minute to 1 hour")
	}
	ctx, end := context.WithTimeout(context.Background(), 5*time.Second)
	defer end()
	list, err := neighbors(ctx)
	if err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	wan := map[string]bool{}
	for _, i := range c.Interfaces {
		if i.Type == "wan" {
			wan[i.L3()], wan[i.Device] = true, true
		}
	}
	var mac string
	for _, n := range list {
		if x, err := netip.ParseAddr(n.IP); err == nil && x == a && !wan[n.Device] {
			if m, err := net.ParseMAC(n.MAC); err == nil && len(m) == 6 {
				mac = m.String()
			}
		}
	}
	// Through another router, its address would take everything behind it along.
	if mac == "" {
		return fmt.Errorf("%s is not a device connected to this firewall", a)
	}
	// Any address of the device counts: it has several with IPv6.
	for _, n := range list {
		x, err := netip.ParseAddr(n.IP)
		if m, merr := net.ParseMAC(n.MAC); err != nil || merr != nil || m.String() != mac {
			continue
		}
		x = x.Unmap().WithZone("")
		who := netip.PrefixFrom(x, x.BitLen())
		if trusted(c.Protect.Trusted, who) {
			return fmt.Errorf("%s is on the list of trusted addresses", x)
		}
		if what := vital(c, who); what != "" || isVia(c, x) {
			return fmt.Errorf("%s is a router or an address of this firewall and is never cut off", x)
		}
	}
	if !strings.Contains(e.loaded, "set "+compile.Quarantine) {
		return errors.New("there is no WAN to cut a device off from")
	}
	s := fmt.Sprintf("add element %s %s { %s }\ndelete element %[1]s %[2]s { %[3]s }\n", compile.Table, compile.Quarantine, mac)
	s += fmt.Sprintf("add element %s %s { %s timeout %ds }\n", compile.Table, compile.Quarantine, mac, int(d.Seconds()))
	if err := e.run(s, "nft", "-f", "-"); err != nil {
		return err
	}
	h := e.open()
	defer h.Unlock()
	now := time.Now()
	h.Cut = slices.DeleteFunc(h.Cut, func(x Cut) bool { return x.MAC == mac || !now.Before(x.Until) })
	h.Cut = append(h.Cut, Cut{mac, a.String(), reason, now.Add(d)})
	e.keepHeld(h)
	trace.Warnf("%s (%s) is cut off the Internet until %s: %s", a, mac, now.Add(d).Format("15:04"), reason)
	return nil
}

func isVia(c *config.Config, a netip.Addr) bool {
	return slices.ContainsFunc(c.Routing.Static, func(r config.StaticRoute) bool { x, err := netip.ParseAddr(r.Via); return err == nil && x == a })
}

// Release gives a device its Internet back.
func (e *Engine) Release(mac string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	h := e.open()
	defer h.Unlock()
	i := slices.IndexFunc(h.Cut, func(c Cut) bool { return c.MAC == mac })
	if i < 0 {
		return fmt.Errorf("%s is not cut off", mac)
	}
	err := e.run(fmt.Sprintf("delete element %s %s { %s }\n", compile.Table, compile.Quarantine, h.Cut[i].MAC), "nft", "-f", "-")
	if err != nil && time.Now().Before(h.Cut[i].Until) {
		e.logIf(err) // not in the kernel: nothing keeps it out
	}
	h.Cut = slices.Delete(h.Cut, i, i+1)
	e.keepHeld(h)
	return nil
}

// HoldsLoop counts new blocks and keeps the kernel sets filled.
func (e *Engine) HoldsLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
		if l, err := e.Bans(); err == nil {
			e.count(time.Now(), l)
		}
		e.mu.Lock()
		c := e.running
		if e.trial != nil {
			c = e.trial
		}
		e.fill(e.loaded, c.Protect.Trusted)
		e.mu.Unlock()
	}
}
