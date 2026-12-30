// Package ddns tells dynamic DNS providers the address of the WANs, so that a
// name keeps leading here when the provider of the line changes the address.
package ddns

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"aisense/internal/config"
	"aisense/internal/secret"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

const (
	retry   = 30 * time.Minute
	refresh = 24 * 24 * time.Hour // providers drop names that are never touched
)

// Status is what happened to one name.
type Status struct {
	ID    string    `json:"id"`
	IP    string    `json:"ip,omitempty"` // the address the provider was told
	At    time.Time `json:"at,omitzero"`
	Error string    `json:"error,omitempty"`
}

type state struct {
	Status
	entry config.DynDNS // as it was when tried
}

type Updater struct {
	mu    sync.Mutex
	state map[string]state
	// Test replaces these.
	client  func(dev string) *http.Client
	address func(dev string) (netip.Addr, error)
	card    func(dev string) []netip.Prefix // for IPv6
}

func New() *Updater {
	u := &Updater{state: map[string]state{}, client: through}
	u.address = u.public
	u.card = sysinfo.Prefixes
	return u
}

// through makes a client whose connections leave by card dev.
func through(dev string) *http.Client {
	d := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, _ string, c syscall.RawConn) error {
		var bad error
		if err := c.Control(func(fd uintptr) { bad = unix.BindToDevice(int(fd), dev) }); err != nil {
			return err
		}
		return bad
	}}
	return &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{DialContext: d.DialContext, DisableKeepAlives: true}}
}

var shared = netip.MustParsePrefix("100.64.0.0/10")

// public is the address the world sees for what leaves by dev: that of the card
// if it is a public one, else what a server on the Internet sees.
func (u *Updater) public(dev string) (netip.Addr, error) {
	if card, err := net.InterfaceByName(dev); err == nil {
		l, _ := card.Addrs()
		for _, a := range l {
			p, err := netip.ParsePrefix(a.String())
			if x := p.Addr().Unmap(); err == nil && x.Is4() && x.IsGlobalUnicast() && !x.IsPrivate() && !shared.Contains(x) {
				return x, nil
			}
		}
	}
	body, err := get(u.client(dev), "https://1.1.1.1/cdn-cgi/trace", "", "")
	if err != nil {
		return netip.Addr{}, err
	}
	for _, l := range strings.Split(body, "\n") {
		if v, ok := strings.CutPrefix(l, "ip="); ok {
			if a, err := netip.ParseAddr(v); err == nil && a.Is4() {
				return a, nil
			}
		}
	}
	return netip.Addr{}, errors.New("the public address could not be found out")
}

func do(c *http.Client, r *http.Request) (string, error) {
	r.Header.Set("User-Agent", "AiSense dynamic DNS")
	a, err := c.Do(r)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) { // its text has the URL, which may hold a token
			err = u.Err
		}
		return "", err
	}
	defer a.Body.Close()
	b, err := io.ReadAll(io.LimitReader(a.Body, 1<<20))
	if err == nil && a.StatusCode >= 300 {
		err = fmt.Errorf("the provider answered %s", a.Status)
	}
	return string(b), err
}

func get(c *http.Client, address, user, password string) (string, error) {
	r, err := http.NewRequest("GET", address, nil)
	if err != nil {
		return "", errors.New("the address of the provider is not usable")
	}
	if user != "" {
		r.SetBasicAuth(user, password)
	}
	return do(c, r)
}

var dyndns2 = map[string]string{"noip": "https://dynupdate.no-ip.com/nic/update", "dynu": "https://api.dynu.com/nic/update", "dyndns": "https://members.dyndns.org/nic/update"}

// public6 is the IPv6 address to publish: the card's own, or with a suffix that
// of a machine in its network. Nothing outside is asked: a name is only of use
// for an address that is really here.
func (u *Updater) public6(dev, suffix string) (netip.Addr, error) {
	for _, p := range u.card(dev) {
		a := p.Addr()
		if !a.Is6() || a.Is4In6() || !a.IsGlobalUnicast() || a.IsPrivate() {
			continue
		}
		if suffix == "" {
			return a, nil
		}
		end, err := netip.ParseAddr(suffix)
		if err != nil {
			return netip.Addr{}, errors.New("the end of the address is not usable")
		}
		b, e := a.As16(), end.As16()
		copy(b[8:], e[8:])
		return netip.AddrFrom16(b), nil
	}
	return netip.Addr{}, errors.New("this interface has no public IPv6 address")
}

// update tells one provider.
func (u *Updater) update(d config.DynDNS, dev string, ip netip.Addr) error {
	// An IPv6 name may be of a LAN, which leads nowhere outside.
	if d.IPv6 {
		dev = ""
	}
	c := u.client(dev)
	switch d.Provider {
	case "duckdns":
		body, err := get(c, "https://www.duckdns.org/update?"+url.Values{"domains": {strings.TrimSuffix(d.Host, ".duckdns.org")}, "token": {d.Password}, map[bool]string{false: "ip", true: "ipv6"}[d.IPv6]: {ip.String()}}.Encode(), "", "")
		if err == nil && !strings.HasPrefix(body, "OK") {
			err = errors.New("DuckDNS refused: check the name and the token")
		}
		return err
	case "cloudflare":
		return cloudflare(c, d, ip)
	case "custom":
		_, err := get(c, strings.NewReplacer("{ip}", ip.String(), "{host}", url.QueryEscape(d.Host)).Replace(d.URL), d.User, d.Password)
		return err
	}
	q := url.Values{"hostname": {d.Host}, "myip": {ip.String()}}
	// No-IP and Dynu take it apart, and leave the IPv4 one alone.
	if d.IPv6 && d.Provider != "dyndns" {
		q = url.Values{"hostname": {d.Host}, "myipv6": {ip.String()}}
		if d.Provider == "dynu" {
			q.Set("myip", "no")
		}
	}
	body, err := get(c, dyndns2[d.Provider]+"?"+q.Encode(), d.User, d.Password)
	if err != nil {
		return err
	}
	if answer, _, _ := strings.Cut(strings.TrimSpace(body), " "); answer != "good" && answer != "nochg" {
		return fmt.Errorf("the provider answered %q", answer[:min(len(answer), 40)])
	}
	return nil
}

func cloudflare(c *http.Client, d config.DynDNS, ip netip.Addr) error {
	call := func(method, path string, body any, out any) error {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		r, err := http.NewRequest(method, "https://api.cloudflare.com/client/v4/"+path, rd)
		if err != nil {
			return err
		}
		r.Header.Set("Authorization", "Bearer "+d.Password)
		r.Header.Set("Content-Type", "application/json")
		text, err := do(c, r)
		if err != nil {
			return err
		}
		return json.Unmarshal([]byte(text), &struct{ Result any }{out})
	}
	kind := "A"
	if d.IPv6 {
		kind = "AAAA"
	}
	type item struct{ ID, Content string }
	var zones, records []item
	if err := call("GET", "zones?name="+url.QueryEscape(d.Zone), nil, &zones); err != nil {
		return err
	}
	if len(zones) == 0 {
		return errors.New("the token does not see this domain")
	}
	base := "zones/" + url.PathEscape(zones[0].ID) + "/dns_records"
	if err := call("GET", base+"?type="+kind+"&name="+url.QueryEscape(d.Host), nil, &records); err != nil {
		return err
	}
	var ignored any
	if len(records) == 0 {
		return call("POST", base, map[string]any{"type": kind, "name": d.Host, "content": ip.String(), "ttl": 120}, &ignored)
	}
	if records[0].Content == ip.String() {
		return nil
	}
	return call("PATCH", base+"/"+url.PathEscape(records[0].ID), map[string]any{"content": ip.String()}, &ignored)
}

// Pass brings every name up to date. force tries one of them now.
func (u *Updater) Pass(c *config.Config, now time.Time, force string) {
	keep := map[string]bool{}
	for _, d := range c.DDNS {
		keep[d.ID] = true
		i := c.Iface(d.Interface)
		if d.Disabled || i == nil || secret.Sealed(d.Password) {
			continue
		}
		u.mu.Lock()
		old, known := u.state[d.ID]
		u.mu.Unlock()
		same := known && old.entry == d
		if same && force != d.ID && old.Error != "" && now.Sub(old.At) < retry {
			continue
		}
		var ip netip.Addr
		var err error
		if d.IPv6 {
			ip, err = u.public6(i.L3(), d.Suffix)
		} else {
			ip, err = u.address(i.L3())
		}
		if err == nil && same && force != d.ID && old.Error == "" && old.IP == ip.String() && now.Sub(old.At) < refresh {
			continue
		}
		if err == nil {
			err = u.update(d, i.L3(), ip)
		}
		s := state{Status{ID: d.ID, At: now}, d}
		if err != nil {
			s.Error = err.Error()
			if !same || old.Error != s.Error {
				trace.Errorf("dynamic DNS of %s: %v", d.Host, err)
			}
		} else {
			s.IP = ip.String()
			trace.Detail("dynamic DNS of %s now leads to %s", d.Host, s.IP)
		}
		u.mu.Lock()
		u.state[d.ID] = s
		u.mu.Unlock()
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	for id := range u.state {
		if !keep[id] {
			delete(u.state, id)
		}
	}
}

// seen is what a pass depends on: the entries, and the addresses of their cards.
func (u *Updater) seen(c *config.Config) string {
	var b strings.Builder
	for _, d := range c.DDNS {
		fmt.Fprint(&b, d)
		if i := c.Iface(d.Interface); i != nil {
			fmt.Fprint(&b, u.card(i.L3()))
		}
	}
	return b.String()
}

// forget drops what failed, so that it is tried again at once: what it failed
// on, such as a line that was still down, may be over.
func (u *Updater) forget() {
	u.mu.Lock()
	defer u.mu.Unlock()
	for id, s := range u.state {
		if s.Error != "" {
			delete(u.state, id)
		}
	}
}

// Loop looks every few seconds whether an entry or an address changed, and
// checks everything every few minutes, until ctx ends.
func (u *Updater) Loop(ctx context.Context, live func() *config.Config, kick <-chan string) {
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	look := time.NewTicker(5 * time.Second)
	defer look.Stop()
	last := ""
	first := time.After(20 * time.Second) // the lines need a moment after a start
	for {
		force := ""
		select {
		case <-ctx.Done():
			return
		case <-first:
		case <-t.C:
		case force = <-kick:
		case <-look.C:
			// A name just applied, or a new address after a redial: no waiting.
			if u.seen(live()) == last {
				continue
			}
			u.forget()
		}
		c := live()
		last = u.seen(c)
		u.Pass(c, time.Now(), force)
	}
}

func (u *Updater) Status() []Status {
	u.mu.Lock()
	defer u.mu.Unlock()
	out := []Status{}
	for _, s := range u.state {
		out = append(out, s.Status)
	}
	return out
}
