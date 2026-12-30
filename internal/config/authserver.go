package config

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/authsrv"
	"aisense/internal/secret"
)

// AuthServer is a RADIUS or LDAP server that keeps accounts.
type AuthServer struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`    // radius | ldap
	Address  string `json:"address"` // host or host:port
	Secret   string `json:"secret,omitempty"`
	Security string `json:"security,omitempty"` // ldap: starttls (default) | ldaps | none
	OwnCert  bool   `json:"own_cert,omitempty"`
	BindDN   string `json:"bind_dn,omitempty"`
	BindPass string `json:"bind_password,omitempty"`
	BaseDN   string `json:"base_dn,omitempty"`
	Attr     string `json:"attr,omitempty"`
	Group    string `json:"group,omitempty"`  // only its members come in
	Web      string `json:"web,omitempty"`    // what they may do on the web page: "" | view | admin
	Portal   bool   `json:"portal,omitempty"` // its users may sign in at the captive portal
	Disabled bool   `json:"disabled,omitempty"`
}

const (
	AuthSecretPurpose = "authentication server"
	maxAuthServers    = 5
)

var (
	reAuthID = regexp.MustCompile(`^[a-z0-9]{1,16}$`)
	reAttr   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]{0,63}$`)
)

func (c *Config) validateAuthServers() error {
	if len(c.AuthServers) > maxAuthServers {
		return fmt.Errorf("authentication servers: at most %d", maxAuthServers)
	}
	seen := map[string]bool{}
	for _, a := range c.AuthServers {
		bad := func(what string) error { return fmt.Errorf("authentication server %s: %s", a.Name, what) }
		if !reAuthID.MatchString(a.ID) || seen[a.ID] {
			return errors.New("authentication servers: invalid or repeated ID")
		}
		seen[a.ID] = true
		if a.Name == "" || len(a.Name) > 64 {
			return errors.New("authentication servers: give each one a name")
		}
		for _, s := range []string{a.Name, a.Address, a.BindDN, a.BaseDN, a.Group, a.Secret, a.BindPass} {
			if len(s) > 500 || strings.ContainsFunc(s, func(r rune) bool { return r < ' ' || r == 0x7f }) {
				return bad("a field is too long or has control characters")
			}
		}
		host, port := a.Address, "1"
		if h, p, err := net.SplitHostPort(a.Address); err == nil {
			host, port = h, p
		}
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 || !offHost.MatchString(host) && net.ParseIP(host) == nil {
			return bad("enter a host name or address")
		}
		if !slices.Contains([]string{"", "view", "admin"}, a.Web) {
			return bad("unknown access")
		}
		switch a.Kind {
		case "radius":
			if a.Secret == "" {
				return bad("enter the shared secret")
			}
		case "ldap":
			if !slices.Contains([]string{"", "starttls", "ldaps", "none"}, a.Security) {
				return bad("unknown encryption")
			}
			if !strings.Contains(a.BaseDN, "=") {
				return bad("enter where the users are, like ou=people,dc=example,dc=com")
			}
			if a.Attr != "" && !reAttr.MatchString(a.Attr) {
				return bad("the name attribute may hold letters, digits and hyphens")
			}
			if a.BindDN != "" && a.BindPass == "" {
				return bad("enter the password of the account that looks users up")
			}
		default:
			return bad("choose RADIUS or LDAP")
		}
	}
	return nil
}

func (a *AuthServer) secrets() []*string { return []*string{&a.Secret, &a.BindPass} }

func (c *Config) sealAuthServers() {
	for i := range c.AuthServers {
		for _, s := range c.AuthServers[i].secrets() {
			*s = secret.Seal(AuthSecretPurpose, *s)
		}
	}
}

func (c *Config) unsealAuthServers() {
	for i := range c.AuthServers {
		for _, s := range c.AuthServers[i].secrets() {
			if v, err := secret.Open(AuthSecretPurpose, *s); err == nil {
				*s = v
			}
		}
	}
}

// AuthSecrets names the saved secrets, for the dots on the page.
func (c *Config) AuthSecrets() (l []string) {
	for _, a := range c.AuthServers {
		if a.Secret != "" {
			l = append(l, "auth:"+a.ID+":secret")
		}
		if a.BindPass != "" {
			l = append(l, "auth:"+a.ID+":bind")
		}
	}
	return l
}

// KeepAuthSecrets fills in what the page left empty because it never saw it.
func (c *Config) KeepAuthSecrets(old *Config) {
	for i := range c.AuthServers {
		n := &c.AuthServers[i]
		for _, o := range old.AuthServers {
			if o.ID != n.ID || o.Kind != n.Kind {
				continue
			}
			if n.Secret == "" {
				n.Secret = o.Secret
			}
			if n.BindPass == "" && n.BindDN != "" {
				n.BindPass = o.BindPass
			}
		}
	}
}

// HideAuthSecrets empties them before the settings go to the page.
func (c *Config) HideAuthSecrets() {
	c.AuthServers = slices.Clone(c.AuthServers)
	for i := range c.AuthServers {
		c.AuthServers[i].Secret, c.AuthServers[i].BindPass = "", ""
	}
}

// Server is what asks it.
func (a AuthServer) Server() authsrv.Server {
	return authsrv.Server{Kind: a.Kind, Address: a.Address, Secret: a.Secret, Security: a.Security, OwnCert: a.OwnCert,
		BindDN: a.BindDN, BindPass: a.BindPass, BaseDN: a.BaseDN, Attr: a.Attr, Group: a.Group}
}
