package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
)

// Ban is an address that may not open connections from WAN for a while.
type Ban struct {
	IP     string    `json:"ip"`
	Net    bool      `json:"net,omitempty"` // IP stands for its whole /64
	Set    string    `json:"-"`
	Reason string    `json:"reason"`
	Until  time.Time `json:"until"`
}

var banReason = map[string]string{compile.BanScan: "Tried many closed ports", compile.BanLogin: "Tried many logins", compile.BanHand: "Blocked by hand", compile.BanAdmin: "Guessed passwords: may not sign in", compile.BanFound: "Reported as attacking by intrusion detection", compile.BanProbe: "A machine inside tried many ports of the firewall"}

type nftList struct {
	Nftables []struct {
		Counter *struct {
			Name    string `json:"name"`
			Packets uint64 `json:"packets"`
		} `json:"counter"`
		Set *struct {
			Name string            `json:"name"`
			Elem []json.RawMessage `json:"elem"`
		} `json:"set"`
	} `json:"nftables"`
}

// Counters returns the packets counted by the attack protection.
func (NFT) Counters() (map[string]uint64, error) {
	s, err := nftOut(append([]string{"-j", "list", "counters", "table"}, strings.Fields(compile.Table)...)...)
	if err != nil {
		return nil, err
	}
	var l nftList
	if err := json.Unmarshal([]byte(s), &l); err != nil {
		return nil, err
	}
	out := map[string]uint64{}
	for _, x := range l.Nftables {
		if x.Counter != nil {
			out[x.Counter.Name] = x.Counter.Packets
		}
	}
	return out, nil
}

func (NFT) Bans() ([]Ban, error) {
	var out []Ban
	for _, set := range append(slices.Clone(compile.BanSets), six(compile.BanSets)...) {
		s, err := nftOut(append(append([]string{"-j", "list", "set"}, strings.Fields(compile.Table)...), set)...)
		if err != nil {
			continue // protection is off, or the table is not loaded yet
		}
		b, err := parseBans(set, []byte(s))
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}

func parseBans(set string, b []byte) (out []Ban, err error) {
	var l nftList
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, err
	}
	for _, x := range l.Nftables {
		if x.Set == nil {
			continue
		}
		for _, r := range x.Set.Elem {
			var e struct {
				Elem struct {
					Val     string `json:"val"`
					Expires int    `json:"expires"`
				} `json:"elem"`
			}
			if json.Unmarshal(r, &e) == nil && e.Elem.Val != "" {
				base := strings.TrimSuffix(set, "6")
				a, _ := netip.ParseAddr(e.Elem.Val)
				out = append(out, Ban{IP: e.Elem.Val, Net: a.Is6() && a == net64(a).Addr(), Set: base, Reason: banReason[base], Until: time.Now().Add(time.Duration(e.Elem.Expires) * time.Second)})
			}
		}
	}
	return out, nil
}

// Bans lists blocked addresses, the longest first.
func (e *Engine) Bans() ([]Ban, error) {
	if e.kernel == nil {
		return []Ban{}, nil
	}
	l, err := e.kernel.Bans()
	c, _ := e.Live()
	l = slices.DeleteFunc(l, func(b Ban) bool {
		a, err := netip.ParseAddr(b.IP)
		return err != nil || trusted(c.Protect.Trusted, netip.PrefixFrom(a, a.BitLen()))
	})
	slices.SortFunc(l, func(a, b Ban) int { return b.Until.Compare(a.Until) })
	return append([]Ban{}, l...), err
}

// addBans puts bans in the kernel; loading a ruleset empties the sets.
func (e *Engine) addBans(l []Ban) error {
	var b strings.Builder
	for _, x := range l {
		if s := int(time.Until(x.Until).Seconds()); s > 0 {
			fmt.Fprintf(&b, "add element %s %s { %s timeout %ds }\n", compile.Table, setFor(x.Set, x.IP), x.IP, s)
		}
	}
	if b.Len() == 0 {
		return nil
	}
	return e.run(b.String(), "nft", "-f", "-")
}

// SignInBlocked says until when an address may not sign in, or zero.
func (e *Engine) SignInBlocked(ip string) time.Time {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return time.Time{}
	}
	a = a.Unmap().WithZone("")
	l, _ := e.Bans()
	for _, b := range l {
		if b.covers(a) && (b.Set == compile.BanAdmin || b.Set == compile.BanLogin) {
			return b.Until
		}
	}
	return time.Time{}
}

// Inside says whether an address belongs to a network behind the firewall.
func (e *Engine) Inside(a netip.Addr) bool {
	c, _ := e.Live()
	for _, i := range c.Interfaces {
		if i.Type == "wan" || e.res == nil {
			continue
		}
		for _, p := range e.res(i.L3()) {
			if p.Contains(a) {
				return true
			}
		}
	}
	return false
}

var errProtectionOff = errors.New("attack protection is turned off")

// Ban blocks an address. One the admin trusts is refused.
func (e *Engine) Ban(ip, set string, d time.Duration) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	who, err := e.parseWho(ip)
	if err != nil {
		return err
	}
	a := who.Addr()
	if c.Protect.Disabled {
		return errProtectionOff
	}
	if trusted(c.Protect.Trusted, who) {
		return fmt.Errorf("%s is on the list of trusted addresses", a)
	}
	// Never this firewall's own addresses, its gateways or its name servers,
	// whoever asks: blocking one of those cuts the line off.
	if what := vital(c, who); what != "" {
		return fmt.Errorf("%s is %s and is never blocked", a, what)
	}
	if d < time.Second || d > longest+time.Minute {
		return errors.New("the blocking time must be between 1 minute and 7 days")
	}
	e.unban(a) // or an existing entry would keep its own time
	return e.addBans([]Ban{{IP: a.String(), Set: set, Until: time.Now().Add(d + time.Second)}})
}

// Unban lets an address in again.
func (e *Engine) Unban(ip string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	a, err := netip.ParseAddr(strings.TrimSuffix(strings.TrimSpace(ip), "/64"))
	if err != nil {
		return fmt.Errorf("%q is not an IP address", ip)
	}
	a = a.Unmap().WithZone("")
	found := e.unban(a)
	e.forgetStrikes(a)
	if n := net64(a).Addr(); a.Is6() && n != a {
		found = e.unban(n) || found
	}
	if !found {
		return fmt.Errorf("%s is not blocked", a)
	}
	return nil
}

func (e *Engine) unban(a netip.Addr) (found bool) {
	for _, s := range append([]string{"g_scan", "g_login"}, compile.BanSets...) { // its count starts again too
		ok := e.run(fmt.Sprintf("delete element %s %s { %s }\n", compile.Table, setFor(s, a.String()), a), "nft", "-f", "-") == nil
		found = found || ok && slices.Contains(compile.BanSets, s)
	}
	return found
}

func trusted(l []string, who netip.Prefix) bool {
	return slices.ContainsFunc(l, func(s string) bool { p, err := config.ParseAddress(s); return err == nil && p.Overlaps(who) })
}

func six(sets []string) (out []string) {
	for _, s := range sets {
		out = append(out, s+"6")
	}
	return
}

func setFor(set, ip string) string {
	if strings.Contains(ip, ":") {
		return set + "6"
	}
	return set
}

func net64(a netip.Addr) netip.Prefix {
	p, _ := a.WithZone("").Prefix(min(64, a.BitLen()))
	return p
}

func (b Ban) covers(a netip.Addr) bool {
	x, err := netip.ParseAddr(b.IP)
	return err == nil && (x == a || b.Net && net64(a).Addr() == x)
}

// Covers says whether an address is among the blocked ones.
func Covers(l []Ban, ip string) bool {
	a, err := netip.ParseAddr(ip)
	return err == nil && slices.ContainsFunc(l, func(b Ban) bool { return b.covers(a) })
}

// Who returns what has to be blocked to stop the user of an address: the
// address, or for an IPv6 address on the Internet its whole /64, because its
// user can take any other in it. Machines inside and neighbours on WAN share
// their /64 with others. The kernel rules draw the same line (compile.senders).
func (e *Engine) Who(a netip.Addr) netip.Prefix {
	c, _ := e.Live()
	return e.who(c, a)
}

func (e *Engine) who(c *config.Config, a netip.Addr) netip.Prefix {
	a = a.Unmap().WithZone("")
	one := netip.PrefixFrom(a, a.BitLen())
	if a.Is4() || a.IsLinkLocalUnicast() {
		return one
	}
	if e.res != nil {
		for _, i := range c.Interfaces {
			for _, p := range e.res(i.L3()) {
				if p.Bits() < 128 && p.Contains(a) {
					return one
				}
			}
		}
	}
	return net64(a)
}

// parseWho reads an address, or an IPv6 /64. The caller holds the lock.
func (e *Engine) parseWho(s string) (netip.Prefix, error) {
	s = strings.TrimSpace(s)
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	if p, err := netip.ParsePrefix(s); err == nil && p.Addr().Is6() && p.Bits() == 64 {
		return p.Masked(), nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil || a.IsUnspecified() || a.IsLoopback() || a.IsMulticast() {
		return netip.Prefix{}, fmt.Errorf("%q is not an address that can be blocked", s)
	}
	return e.who(c, a), nil
}
