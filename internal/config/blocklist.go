package config

import (
	"aisense/internal/secret"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Blocklists blocks addresses and names of lists published by others, like
// pfBlockerNG does. A zero value is off.
type Blocklists struct {
	Enabled   bool `json:"enabled,omitempty"`
	Hours     int  `json:"hours,omitempty"`       // between downloads; 0 is 24
	NoLog     bool `json:"no_log,omitempty"`      // blocked connections are not written to the firewall log
	NoNameLog bool `json:"no_name_log,omitempty"` // blocked names are not recorded
	ForceDNS  bool `json:"force_dns,omitempty"`   // DNS questions to other servers are answered here
	BlockDoT  bool `json:"block_dot,omitempty"`   // no DNS over TLS from inside
	// Page answers a blocked name with BlockIP, where a page or picture says why,
	// instead of "does not exist".
	Page bool `json:"page,omitempty"`
	// Account at MaxMind, for telling the country of an address in reports.
	GeoAccount string      `json:"geo_account,omitempty"`
	GeoKey     string      `json:"geo_key,omitempty"` // its license key, encrypted on disk
	Allow      []Entry     `json:"allow,omitempty"`   // never blocked, whatever the lists say
	Deny       []Entry     `json:"deny,omitempty"`    // blocked by the admin
	Lists      []BlockList `json:"lists,omitempty"`
}

// Entry is an address, a network or a name the admin typed in.
type Entry struct {
	Value string `json:"value"`
	Note  string `json:"note,omitempty"`
}

// BlockList is one list to download.
type BlockList struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Kind      string `json:"kind"`                // ip4 | ip6 | dns
	Group     string `json:"group,omitempty"`     // ads, tracking ... only for showing
	Action    string `json:"action,omitempty"`    // "" block | watch | allow
	Direction string `json:"direction,omitempty"` // of addresses: "" both ways | in | out
	Disabled  bool   `json:"disabled,omitempty"`
}

// HaGeZi's lists left GitHub (December 2026); the author's mirror carries on.
// Addresses saved earlier are moved, so that a list in use keeps updating.
const (
	hageziGone = "https://raw.githubusercontent.com/hagezi/dns-blocklists/main/"
	hageziNow  = "https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/"
)

func (c *Config) moveLists() {
	for i := range c.Blocklists.Lists {
		if rest, ok := strings.CutPrefix(c.Blocklists.Lists[i].URL, hageziGone); ok {
			c.Blocklists.Lists[i].URL = hageziNow + rest
		}
	}
}

var ListGroups = []string{"", "ads", "tracking", "malware", "attack", "spam", "family", "country", "other"}

var (
	reGeoAccount = regexp.MustCompile(`^[0-9]{1,20}$`)
	reGeoKey     = regexp.MustCompile(`^[A-Za-z0-9_-]{10,100}$`)
)

var reDomain = regexp.MustCompile(`^([a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)

// Domain returns s as a plain lower case name, or "" if it is none.
func Domain(s string) string {
	s = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s), "."))
	if len(s) > 253 || !reDomain.MatchString(s) {
		return ""
	}
	return s
}

// BlockIP stands for every blocked name while the block page is on. It is on no
// network: the firewall takes what is sent there, port 80 to BlockPort.
const (
	BlockIP   = "10.10.10.1"
	BlockPort = 8880
)

// Paged reports whether blocked names lead to the block page.
func (b Blocklists) Paged() bool { return b.Page && b.DNS() }

func (b Blocklists) Every() time.Duration {
	if b.Hours == 0 {
		return 24 * time.Hour
	}
	return time.Duration(b.Hours) * time.Hour
}

// Active lists the lists in use.
func (b Blocklists) Active() []BlockList {
	var out []BlockList
	for _, l := range b.Lists {
		if b.Enabled && !l.Disabled {
			out = append(out, l)
		}
	}
	return out
}

// DNS reports whether names are blocked or watched.
func (b Blocklists) DNS() bool {
	if !b.Enabled {
		return false
	}
	return slices.ContainsFunc(b.Active(), func(l BlockList) bool { return l.Kind == "dns" && l.Action == "" }) ||
		slices.ContainsFunc(b.Deny, func(e Entry) bool { return Domain(e.Value) != "" })
}

// Entries splits what the admin typed into addresses and names.
func Entries(l []Entry) (addresses, names []string) {
	for _, e := range l {
		if _, err := ParseAddress(e.Value); err == nil {
			addresses = append(addresses, e.Value)
		} else if d := Domain(e.Value); d != "" {
			names = append(names, d)
		}
	}
	return
}

func (b Blocklists) validate() error {
	if b.Hours < 0 || b.Hours > 168 {
		return fmt.Errorf("the time between downloads of block lists must be between 1 and 168 hours, not %d", b.Hours)
	}
	if len(b.Lists) > 60 {
		return errors.New("there can be at most 60 block lists")
	}
	if len(b.Allow) > 2000 || len(b.Deny) > 2000 {
		return errors.New("there can be at most 2000 entries of your own; use a list for more")
	}
	for _, e := range slices.Concat(b.Allow, b.Deny) {
		if _, err := ParseAddress(e.Value); err != nil && Domain(e.Value) == "" {
			return fmt.Errorf("%q is neither an IP address, a network nor a name such as example.com", e.Value)
		}
		if err := plainText("note", e.Note); err != nil {
			return err
		}
	}
	for _, e := range b.Deny {
		if p, err := ParseAddress(e.Value); err == nil && p.Bits() < 8 {
			return fmt.Errorf("%q would block a large part of the Internet", e.Value)
		}
	}
	if b.GeoAccount != "" || b.GeoKey != "" {
		if !reGeoAccount.MatchString(b.GeoAccount) {
			return errors.New("GeoIP: the account ID is a number, as MaxMind shows it")
		}
		if !secret.Sealed(b.GeoKey) && !reGeoKey.MatchString(b.GeoKey) {
			return errors.New("GeoIP: enter the license key of your MaxMind account")
		}
	}
	ids := map[string]bool{}
	for _, l := range b.Lists {
		if !reID.MatchString(l.ID) || ids[l.ID] {
			return fmt.Errorf("block list ID %q is invalid or duplicated", l.ID)
		}
		ids[l.ID] = true
		if l.Name == "" {
			return errors.New("every block list needs a name")
		}
		if err := plainText("block list name", l.Name); err != nil {
			return err
		}
		u, err := url.Parse(l.URL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(l.URL) > 500 || plainText("", l.URL) != nil {
			return fmt.Errorf("block list %q: the address must start with https:// or http://", l.Name)
		}
		if l.Kind != "ip4" && l.Kind != "ip6" && l.Kind != "dns" {
			return fmt.Errorf("block list %q: invalid kind %q", l.Name, l.Kind)
		}
		if !slices.Contains(ListGroups, l.Group) {
			return fmt.Errorf("block list %q: invalid group %q", l.Name, l.Group)
		}
		if l.Action != "" && l.Action != "watch" && l.Action != "allow" || l.Kind == "dns" && l.Action == "watch" {
			return fmt.Errorf("block list %q: invalid action %q", l.Name, l.Action)
		}
		if l.Direction != "" && (l.Direction != "in" && l.Direction != "out" || l.Kind == "dns") {
			return fmt.Errorf("block list %q: invalid direction %q", l.Name, l.Direction)
		}
	}
	return nil
}
