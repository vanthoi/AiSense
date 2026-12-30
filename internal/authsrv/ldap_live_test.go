package authsrv

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Against a real OpenLDAP server. It runs when SLAPD names the folder the
// packages slapd and ldap-utils were unpacked in, or "/" when installed.
func TestLDAPServer(t *testing.T) {
	root := os.Getenv("SLAPD")
	if root == "" {
		t.Skip("set SLAPD to run this")
	}
	dir := t.TempDir()
	cert, key := filepath.Join(dir, "c.pem"), filepath.Join(dir, "k.pem")
	run := func(name string, args ...string) {
		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			t.Fatal(name, err, string(out))
		}
	}
	run("openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "2", "-subj", "/CN=127.0.0.1", "-addext", "subjectAltName=IP:127.0.0.1", "-keyout", key, "-out", cert)
	conf := "include ROOT/etc/ldap/schema/core.schema\ninclude ROOT/etc/ldap/schema/cosine.schema\ninclude ROOT/etc/ldap/schema/inetorgperson.schema\n" +
		"modulepath ROOT/usr/lib/ldap\nmoduleload back_mdb\nmoduleload memberof\n" +
		"TLSCertificateFile " + cert + "\nTLSCertificateKeyFile " + key + "\n" +
		"database mdb\nsuffix dc=ex\nrootdn cn=root,dc=ex\nrootpw rootpw\ndirectory " + dir + "\noverlay memberof\n" +
		"access to attrs=userPassword by anonymous auth by * none\naccess to * by users read by * none\n"
	confFile := filepath.Join(dir, "slapd.conf")
	os.WriteFile(confFile, []byte(strings.ReplaceAll(conf, "ROOT", strings.TrimSuffix(root, "/"))), 0o600)
	port := func() string {
		l, _ := net.Listen("tcp", "127.0.0.1:0")
		defer l.Close()
		return l.Addr().String()
	}
	plain, secured := port(), port()
	d := exec.Command(filepath.Join(root, "usr/sbin/slapd"), "-f", confFile, "-h", "ldap://"+plain+"/ ldaps://"+secured+"/", "-d", "0")
	d.Stderr = os.Stderr
	if err := d.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Process.Kill(); d.Wait() })
	for range 100 {
		if c, err := net.Dial("tcp", secured); err == nil {
			c.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	ldif := filepath.Join(dir, "a.ldif")
	os.WriteFile(ldif, []byte(`dn: dc=ex
objectClass: dcObject
objectClass: organization
o: ex
dc: ex

dn: ou=people,dc=ex
objectClass: organizationalUnit
ou: people

dn: cn=reader,dc=ex
objectClass: person
cn: reader
sn: reader
userPassword: reader pass

dn: uid=an,ou=people,dc=ex
objectClass: inetOrgPerson
uid: an
cn: An
sn: An
userPassword: an's secret pass

dn: cn=staff,dc=ex
objectClass: groupOfNames
cn: staff
member: uid=an,ou=people,dc=ex
`), 0o600)
	run(filepath.Join(root, "usr/bin/ldapadd"), "-H", "ldap://"+plain, "-x", "-D", "cn=root,dc=ex", "-w", "rootpw", "-f", ldif)
	t.Setenv("PATH", filepath.Join(root, "usr/bin")+":"+os.Getenv("PATH"))
	ctx, end := context.WithTimeout(context.Background(), time.Minute)
	defer end()
	base := Server{Kind: "ldap", BindDN: "cn=reader,dc=ex", BindPass: "reader pass", BaseDN: "ou=people,dc=ex", OwnCert: true}
	for name, s := range map[string]Server{
		"starttls": func() Server { s := base; s.Address = plain; return s }(),
		"ldaps":    func() Server { s := base; s.Address, s.Security = secured, "ldaps"; return s }(),
		"plain":    func() Server { s := base; s.Address, s.Security = plain, "none"; return s }(),
	} {
		t.Run(name, func(t *testing.T) {
			if err := s.Check(ctx, "an", "an's secret pass"); err != nil {
				t.Fatal(err)
			}
			for user, pass := range map[string]string{"an": "wrong", "nobody": "x", "*": "an's secret pass", "a*": "an's secret pass"} {
				if err := s.Check(ctx, user, pass); !errors.Is(err, ErrRefused) {
					t.Error(user, err)
				}
			}
			g := s
			g.Group = "cn=staff,dc=ex"
			if err := g.Check(ctx, "an", "an's secret pass"); err != nil {
				t.Error("in the group:", err)
			}
			g.Group = "cn=admins,dc=ex"
			if err := g.Check(ctx, "an", "an's secret pass"); !errors.Is(err, ErrRefused) {
				t.Error("not in the group:", err)
			}
		})
	}
	strict := base
	strict.Address, strict.Security, strict.OwnCert = secured, "ldaps", false
	if err := strict.Check(ctx, "an", "an's secret pass"); err == nil || errors.Is(err, ErrRefused) {
		t.Error("an unknown certificate was accepted:", err)
	}
	bad := base
	bad.Address, bad.BindPass = plain, "wrong"
	if err := bad.Check(ctx, "an", "an's secret pass"); err == nil || errors.Is(err, ErrRefused) {
		t.Error("a wrong account for looking up must be told apart:", err)
	}
}
