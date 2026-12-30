// Package authsrv asks a RADIUS or LDAP server whether a user name and password
// are right, and whether the user is in the group that may come in.
package authsrv

import (
	"context"
	"errors"
)

// Server is one the admin entered.
type Server struct {
	Kind    string // radius | ldap
	Address string // host or host:port

	Secret string // radius: shared with the server

	Security string // ldap: starttls (default) | ldaps | none
	OwnCert  bool   // ldap: accept a certificate the server made itself
	BindDN   string // ldap: account that may look users up; "" looks up without one
	BindPass string
	BaseDN   string // ldap: where users are
	Attr     string // ldap: the attribute holding the user name; "" is uid

	// Group, when set, is required: of LDAP the DN in memberOf, of RADIUS the
	// text in Class or Filter-Id.
	Group string
}

// ErrRefused: the server answered, and the answer is no.
var ErrRefused = errors.New("wrong user name or password")

// Check returns nil when the user may come in, ErrRefused when not, and another
// error when the server could not be asked.
func (s Server) Check(ctx context.Context, name, password string) error {
	// An empty password makes an LDAP bind "anonymous", which succeeds.
	if name == "" || password == "" || len(name) > 128 || len(password) > 128 {
		return ErrRefused
	}
	switch s.Kind {
	case "radius":
		return s.radius(ctx, name, password)
	case "ldap":
		return s.ldap(ctx, name, password)
	}
	return errors.New("unknown kind of server")
}
