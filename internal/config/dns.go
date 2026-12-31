package config

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// DNS says which servers names are looked up at. An upstream is an IP address,
// or IP#name where name is the one on the server's certificate.
type DNS struct {
	Upstreams []string `json:"upstreams"`
	Encrypt   bool     `json:"encrypt,omitempty"` // DNS over TLS
	Strict    bool     `json:"strict,omitempty"`  // never plain, even when encryption stops answering
	// Recursive looks names up from the root servers on, with unbound, instead
	// of asking the servers above. DNSSEC refuses answers that were forged.
	Recursive bool `json:"recursive,omitempty"`
	DNSSEC    bool `json:"dnssec,omitempty"`

	Domain        string     `json:"domain,omitempty"`         // of the LAN, added to short names
	Hosts         []HostName `json:"hosts,omitempty"`          // names answered here
	Domains       []Forward  `json:"domains,omitempty"`        // domains asked at another server
	FromProvider  bool       `json:"from_provider,omitempty"`  // ask the provider's servers too
	RebindProtect bool       `json:"rebind_protect,omitempty"` // no private addresses in answers
	// LogQueries records every name looked up, to find a fault.
	LogQueries bool `json:"log_queries,omitempty"`
}

// HostName is a name of the admin's choosing for an address.
type HostName struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
	Note string `json:"note,omitempty"`
}

// Forward sends the questions about a domain to the server that knows it.
type Forward struct {
	Domain string `json:"domain"`
	IP     string `json:"ip"`
	Note   string `json:"note,omitempty"`
}

// isName accepts a name with or without a domain.
func isName(s string) bool {
	return len(s) <= 253 && reName.MatchString(s)
}

type DNSServer struct{ IP, Name string }

// Certificate names of well-known services, so that nobody has to type them.
var dnsNames = map[string]string{
	"1.1.1.1": "cloudflare-dns.com", "1.0.0.1": "cloudflare-dns.com",
	"1.1.1.2": "security.cloudflare-dns.com", "1.0.0.2": "security.cloudflare-dns.com",
	"1.1.1.3": "family.cloudflare-dns.com", "1.0.0.3": "family.cloudflare-dns.com",
	"8.8.8.8": "dns.google", "8.8.4.4": "dns.google",
	"9.9.9.9": "dns.quad9.net", "149.112.112.112": "dns.quad9.net",
	"94.140.14.14": "dns.adguard-dns.com", "94.140.15.15": "dns.adguard-dns.com",
	"208.67.222.222": "dns.opendns.com", "208.67.220.220": "dns.opendns.com",
}

var reName = regexp.MustCompile(`^[a-zA-Z0-9_]([a-zA-Z0-9_-]{0,61}[a-zA-Z0-9_])?(\.[a-zA-Z0-9_]([a-zA-Z0-9_-]{0,61}[a-zA-Z0-9_])?)*$`)

var reCertName = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,63}$`)

func (d DNS) Servers() []DNSServer {
	l := make([]DNSServer, 0, len(d.Upstreams))
	for _, u := range d.Upstreams {
		ip, name, _ := strings.Cut(u, "#")
		if name == "" {
			name = dnsNames[ip]
		}
		l = append(l, DNSServer{ip, name})
	}
	return l
}

// IPs lists the addresses alone.
func (d DNS) IPs() []string {
	l := []string{}
	for _, s := range d.Servers() {
		l = append(l, s.IP)
	}
	return l
}

func (d DNS) validate() error {
	for i, s := range d.Servers() {
		if !isAddr(s.IP) {
			return fmt.Errorf("DNS server %q is not an IP address", s.IP)
		}
		if strings.Contains(d.Upstreams[i], "#") && !reCertName.MatchString(s.Name) {
			return fmt.Errorf("DNS server %s: %q is not a valid certificate name", s.IP, s.Name)
		}
		if d.Encrypt && s.Name == "" {
			return fmt.Errorf("DNS server %s: encryption needs the name on its certificate, written as %s#dns.example.com", s.IP, s.IP)
		}
	}
	if d.Domain != "" && !isName(d.Domain) {
		return fmt.Errorf("invalid domain name %q", d.Domain)
	}
	if len(d.Hosts) > 500 || len(d.Domains) > 100 {
		return errors.New("there can be at most 500 host names and 100 forwarded domains")
	}
	for _, h := range d.Hosts {
		if !isName(h.Name) {
			return fmt.Errorf("invalid host name %q", h.Name)
		}
		if !isAddr(h.IP) {
			return fmt.Errorf("host name %s: %q is not an IP address", h.Name, h.IP)
		}
	}
	for _, f := range d.Domains {
		if !isName(f.Domain) {
			return fmt.Errorf("invalid domain name %q", f.Domain)
		}
		if !isAddr(f.IP) {
			return fmt.Errorf("domain %s: %q is not an IP address", f.Domain, f.IP)
		}
	}
	if d.Recursive && (d.Encrypt || d.FromProvider) {
		return fmt.Errorf("DNS: looking names up by itself cannot be combined with encryption or the provider's servers")
	}
	if d.FromProvider && d.Encrypt {
		return errors.New("the DNS servers of the provider cannot be asked while DNS is encrypted")
	}
	if d.Encrypt && len(d.Upstreams) == 0 {
		return errors.New("encrypted DNS needs at least one DNS server")
	}
	return nil
}
