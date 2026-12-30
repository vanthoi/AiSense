package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"aisense/internal/secret"
)

// DynDNS keeps a name pointing at the address of a WAN, or with IPv6 at that of
// any interface or of a machine behind it.
type DynDNS struct {
	ID        string `json:"id"`
	Disabled  bool   `json:"disabled,omitempty"`
	Provider  string `json:"provider"` // cloudflare | duckdns | noip | dynu | dyndns | custom
	Interface string `json:"interface"`
	IPv6      bool   `json:"ipv6,omitempty"` // an AAAA record instead of an A one
	// Suffix names a machine in the network of Interface by the end of its
	// address, such as "::10": the start follows the provider's prefix.
	Suffix   string `json:"suffix,omitempty"`
	Host     string `json:"host"`
	Zone     string `json:"zone,omitempty"`     // Cloudflare: the domain the host is in
	User     string `json:"user,omitempty"`     // not for Cloudflare and DuckDNS
	Password string `json:"password,omitempty"` // password or token, encrypted on disk
	URL      string `json:"url,omitempty"`      // custom: {ip} and {host} are filled in
}

const ddnsPurpose = "dynamic dns"

var (
	DDNSProviders = []string{"cloudflare", "duckdns", "noip", "dynu", "dyndns", "custom"}
	reDDNSID      = regexp.MustCompile(`^[a-z0-9]{1,16}$`)
)

func (c *Config) validateDDNS() error {
	seen := map[string]bool{}
	for _, d := range c.DDNS {
		if !reDDNSID.MatchString(d.ID) || seen[d.ID] {
			return fmt.Errorf("dynamic DNS: bad or double entry %q", d.ID)
		}
		seen[d.ID] = true
		if !slices.Contains(DDNSProviders, d.Provider) {
			return fmt.Errorf("dynamic DNS: unknown provider %q", d.Provider)
		}
		if Domain(d.Host) == "" || !strings.Contains(d.Host, ".") {
			return fmt.Errorf("dynamic DNS: %q is not a full host name", d.Host)
		}
		if i := c.Iface(d.Interface); i == nil || i.Type != "wan" && !d.IPv6 {
			return fmt.Errorf("dynamic DNS of %s: choose a WAN", d.Host)
		}
		if d.Suffix != "" {
			a, err := netip.ParseAddr(d.Suffix)
			if !d.IPv6 || err != nil || !a.Is6() || a.Zone() != "" || [8]byte(a.AsSlice()[:8]) != [8]byte{} || a.IsUnspecified() {
				return fmt.Errorf("dynamic DNS of %s: the end of the address must look like ::10", d.Host)
			}
		}
		if len(d.User) > 200 || len(d.Password) > 1000 || strings.ContainsAny(d.User+d.Password, "\r\n") {
			return fmt.Errorf("dynamic DNS of %s: the user name or password is not usable", d.Host)
		}
		switch d.Provider {
		case "custom":
			if u, err := url.Parse(d.URL); err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || len(d.URL) > 1000 {
				return fmt.Errorf("dynamic DNS of %s: enter an http or https address", d.Host)
			}
		case "cloudflare":
			if Domain(d.Zone) == "" || d.Host != d.Zone && !strings.HasSuffix(d.Host, "."+d.Zone) {
				return fmt.Errorf("dynamic DNS of %s: enter the domain it belongs to", d.Host)
			}
			fallthrough
		default:
			if d.Password == "" {
				return fmt.Errorf("dynamic DNS of %s: enter the password or token", d.Host)
			}
		}
	}
	return nil
}

func (c *Config) sealDDNS() {
	for i := range c.DDNS {
		c.DDNS[i].Password = secret.Seal(ddnsPurpose, c.DDNS[i].Password)
	}
}

func (c *Config) unsealDDNS() {
	for i := range c.DDNS {
		if s, err := secret.Open(ddnsPurpose, c.DDNS[i].Password); err == nil {
			c.DDNS[i].Password = s
		}
	}
}

// PublicName is a name that Dynamic DNS keeps on the address of a WAN, "" if
// there is none. A VPN with no address entered is reached by it.
func (c *Config) PublicName(v6 bool) string {
	for _, d := range c.DDNS {
		if !d.Disabled && d.IPv6 == v6 && d.Suffix == "" && slices.ContainsFunc(c.WANs(), func(w Interface) bool { return w.ID == d.Interface && !w.Disabled }) {
			return d.Host
		}
	}
	return ""
}
