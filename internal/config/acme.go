package config

import (
	"errors"
	"net/url"
	"strings"

	"aisense/internal/secret"
)

// ACME gets the certificate of the admin page from Let's Encrypt. The name is
// proven by a DNS record, so no port is opened to the Internet.
type ACME struct {
	Enabled   bool   `json:"enabled,omitempty"`
	Domain    string `json:"domain,omitempty"` // may start with "*."
	Email     string `json:"email,omitempty"`
	Provider  string `json:"provider,omitempty"`  // cloudflare | duckdns | custom
	Zone      string `json:"zone,omitempty"`      // cloudflare
	Token     string `json:"token,omitempty"`     // encrypted on disk
	URL       string `json:"url,omitempty"`       // custom: {action}, {name} and {value} are filled in
	Server    string `json:"server,omitempty"`    // "" Let's Encrypt | staging | other
	Directory string `json:"directory,omitempty"` // other: the ACME directory
}

const acmePurpose = "certificate dns"

// DirectoryURL is where the certificates are asked for.
func (a ACME) DirectoryURL() string {
	switch a.Server {
	case "staging":
		return "https://acme-staging-v02.api.letsencrypt.org/directory"
	case "other":
		return a.Directory
	}
	return "https://acme-v02.api.letsencrypt.org/directory"
}

func (c *Config) validateACME() error {
	a := c.ACME
	if len(a.Token) > 1000 || strings.ContainsAny(a.Token, "\r\n") {
		return errors.New("Let's Encrypt: the token is not usable")
	}
	if !a.Enabled {
		return nil
	}
	name := strings.TrimPrefix(a.Domain, "*.")
	if Domain(name) == "" || !strings.Contains(name, ".") {
		return errors.New("Let's Encrypt: enter the full name, such as firewall.example.com")
	}
	if a.Email != "" && (!strings.Contains(a.Email, "@") || len(a.Email) > 200 || strings.ContainsAny(a.Email, " \r\n<>,")) {
		return errors.New("Let's Encrypt: the e-mail address is not usable")
	}
	https := func(s string) bool {
		u, err := url.Parse(s)
		return err == nil && u.Scheme == "https" && u.Host != "" && len(s) <= 1000
	}
	switch a.Server {
	case "", "staging":
	case "other":
		if !https(a.Directory) {
			return errors.New("Let's Encrypt: enter the https address of the certificate server")
		}
	default:
		return errors.New("Let's Encrypt: unknown certificate server")
	}
	switch a.Provider {
	case "cloudflare":
		if Domain(a.Zone) == "" || name != a.Zone && !strings.HasSuffix(name, "."+a.Zone) {
			return errors.New("Let's Encrypt: enter the domain the name belongs to")
		}
	case "duckdns":
		if !strings.HasSuffix(name, ".duckdns.org") {
			return errors.New("Let's Encrypt: a DuckDNS name ends in .duckdns.org")
		}
	case "custom":
		if !https(a.URL) && !strings.HasPrefix(a.URL, "http://") || !strings.Contains(a.URL, "{name}") || !strings.Contains(a.URL, "{value}") {
			return errors.New("Let's Encrypt: the address needs {name} and {value}")
		}
		return nil
	default:
		return errors.New("Let's Encrypt: choose who holds the DNS of the domain")
	}
	if a.Token == "" {
		return errors.New("Let's Encrypt: enter the token of the DNS provider")
	}
	return nil
}

func (c *Config) sealACME() { c.ACME.Token = secret.Seal(acmePurpose, c.ACME.Token) }
func (c *Config) unsealACME() {
	if s, err := secret.Open(acmePurpose, c.ACME.Token); err == nil {
		c.ACME.Token = s
	}
}
