package authsrv

import (
	"context"
	"encoding/base64"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// escape makes a user name harmless inside a search filter (RFC 4515).
func escape(s string) string {
	return strings.NewReplacer(`\`, `\5c`, `*`, `\2a`, `(`, `\28`, `)`, `\29`, "\x00", `\00`).Replace(s)
}

// parse reads the LDIF ldapsearch prints: the DNs found and their memberOf.
func parse(ldif string) (dns, groups []string) {
	ldif = strings.ReplaceAll(ldif, "\n ", "") // long lines are folded
	for _, line := range strings.Split(ldif, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if v, coded := strings.CutPrefix(value, ":"); coded {
			b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(v))
			if err != nil {
				continue
			}
			value = string(b)
		} else {
			value = strings.TrimPrefix(value, " ")
		}
		switch strings.ToLower(key) {
		case "dn":
			dns = append(dns, value)
		case "memberof":
			groups = append(groups, value)
		}
	}
	return dns, groups
}

// ldap looks the user up, then signs in as that user.
func (s Server) ldap(ctx context.Context, name, password string) error {
	scheme, host := "ldap://", s.Address
	if s.Security == "ldaps" {
		scheme = "ldaps://"
	}
	if _, _, err := net.SplitHostPort(host); err != nil && strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	// Passwords are given in files, never as arguments others can see.
	tmp, err := os.MkdirTemp("", "aisense-ldap-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	run := func(program, dn, pass string, args ...string) (string, int, error) {
		a := []string{"-H", scheme + host, "-x", "-o", "nettimeout=5"}
		if s.Security == "" || s.Security == "starttls" {
			a = append(a, "-ZZ")
		}
		if dn != "" {
			file := filepath.Join(tmp, "p")
			if err := os.WriteFile(file, []byte(pass), 0o600); err != nil {
				return "", 0, err
			}
			a = append(a, "-D", dn, "-y", file)
		}
		c := exec.CommandContext(ctx, program, append(a, args...)...)
		// /etc/ldap/ldap.conf stays in use: it names the trusted authorities.
		c.Env = os.Environ()
		if s.OwnCert {
			c.Env = append(c.Env, "LDAPTLS_REQCERT=never")
		}
		out, err := c.Output()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			why := strings.TrimSpace(string(exit.Stderr))
			return "", exit.ExitCode(), errors.New(why[max(0, len(why)-300):])
		}
		if errors.Is(err, exec.ErrNotFound) {
			return "", 0, errors.New("ldap-utils is not installed")
		}
		return string(out), 0, err
	}
	attribute := s.Attr
	if attribute == "" {
		attribute = "uid"
	}
	out, _, err := run("ldapsearch", s.BindDN, s.BindPass, "-LLL", "-l", "8", "-z", "2", "-b", s.BaseDN, "("+attribute+"="+escape(name)+")", "memberOf")
	if err != nil {
		return errors.New("the LDAP server: " + err.Error())
	}
	dns, groups := parse(out)
	if len(dns) != 1 {
		return ErrRefused
	}
	_, code, err := run("ldapwhoami", dns[0], password)
	if code == 49 { // invalid credentials
		return ErrRefused
	}
	if err != nil {
		return errors.New("the LDAP server: " + err.Error())
	}
	if s.Group != "" {
		for _, g := range groups {
			if strings.EqualFold(g, s.Group) {
				return nil
			}
		}
		return ErrRefused
	}
	return nil
}
