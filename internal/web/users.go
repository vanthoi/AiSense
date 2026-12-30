package web

import (
	"aisense/internal/authsrv"
	"aisense/internal/trace"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"aisense/internal/users"
)

// identity is who is signed in.
type identity struct {
	Name  string `json:"name"`
	Admin bool   `json:"admin"` // may change things
}

type identityKey struct{}

func who(r *http.Request) identity {
	i, _ := r.Context().Value(identityKey{}).(identity)
	return i
}

// from names the user and address behind a request, for the log.
func from(r *http.Request) string { return who(r).Name + "@" + clientIP(r) }

// identify checks a sign-in to the web page.
func (s *Server) identify(name, password string) (identity, bool) {
	if a := s.Eng.Admin(); name == a.User {
		return identity{name, true}, users.Matches(a.PasswordHash, password)
	}
	if s.Users.Check(name, password, users.WebAdmin) {
		return identity{name, true}, true
	}
	// An account kept here comes first, also when it is switched off: a server
	// must not let in under the same name who was locked out here.
	if _, local := s.Users.Get(name); local {
		if u, _ := s.Users.Get(name); u.Can(users.WebAdmin) {
			return identity{}, false
		}
		return identity{name, false}, s.Users.Check(name, password, users.WebView)
	}
	return s.external(name, password)
}

// external asks the authentication servers that may let somebody on the page.
func (s *Server) external(name, password string) (identity, bool) {
	if len(name) > 128 || strings.ContainsFunc(name, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return identity{}, false
	}
	ctx, end := context.WithTimeout(context.Background(), 8*time.Second)
	defer end()
	for _, a := range s.live().AuthServers {
		if a.Disabled || a.Web == "" {
			continue
		}
		err := a.Server().Check(ctx, name, password)
		if err == nil {
			log.Printf("%s was let in by the authentication server %s", name, a.Name)
			return identity{name, a.Web == "admin"}, true
		}
		if !errors.Is(err, authsrv.ErrRefused) {
			trace.Warnf("authentication server %s: %v", a.Name, err)
		}
	}
	return identity{}, false
}

// authTest asks one server, as in effect, about a name and password.
func (s *Server) authTest(r *http.Request) (any, error) {
	var in struct{ ID, Name, Password string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	for _, a := range s.live().AuthServers {
		if a.ID != in.ID {
			continue
		}
		ctx, end := context.WithTimeout(r.Context(), 15*time.Second)
		defer end()
		if err := a.Server().Check(ctx, in.Name, in.Password); err != nil {
			return nil, err
		}
		return true, nil
	}
	return nil, errors.New("press Apply first: the server is not in effect yet")
}

func (s *Server) userRoutes(api func(string, handler)) {
	api("GET /api/users", func(r *http.Request) (any, error) {
		if me := who(r); !me.Admin { // only their own account
			u, _ := s.Users.Get(me.Name)
			u.Hash = ""
			return map[string]any{"users": []users.User{u}, "services": users.Services}, nil
		}
		return map[string]any{"users": s.Users.List(false), "services": users.Services, "builtin": s.Eng.Admin().User}, nil
	})
	type input struct {
		users.User
		Password string `json:"password"`
	}
	read := func(r *http.Request) (in input, err error) {
		err = json.NewDecoder(r.Body).Decode(&in)
		in.Hash = ""
		return
	}
	api("POST /api/authsrv/test", s.authTest)
	api("POST /api/users", func(r *http.Request) (any, error) {
		in, err := read(r)
		if err != nil {
			return nil, err
		}
		if err := s.Users.Add(in.User, in.Password); err != nil {
			return nil, err
		}
		s.accountsChanged()
		log.Printf("user %s added by %s", in.Name, from(r))
		return true, nil
	})
	api("PUT /api/users/{name}", func(r *http.Request) (any, error) {
		in, err := read(r)
		if err != nil {
			return nil, err
		}
		in.Name = r.PathValue("name")
		if err := s.Users.Update(in.User, in.Password); err != nil {
			return nil, err
		}
		s.accountsChanged()
		s.auth.logoutUser(in.Name) // old rights end now
		log.Printf("user %s changed by %s", in.Name, from(r))
		return true, nil
	})
	api("DELETE /api/users/{name}", func(r *http.Request) (any, error) {
		name := r.PathValue("name")
		if err := s.Users.Remove(name); err != nil {
			return nil, err
		}
		s.accountsChanged()
		s.auth.logoutUser(name)
		// Someone else by that name is asked again.
		if err := s.aiAgree(name, false); err != nil {
			trace.Warnf("assistant consent of the removed user %s: %v", name, err)
		}
		log.Printf("user %s removed by %s", name, from(r))
		return true, nil
	})
}

// password changes the password of whoever is signed in.
func (s *Server) password(r *http.Request) (any, error) {
	var in struct{ Old, New string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	s.auth.hashing.Lock()
	defer s.auth.hashing.Unlock()
	me := who(r).Name
	if _, ok := s.identify(me, in.Old); !ok {
		return nil, errors.New("the current password is wrong")
	}
	if me != s.Eng.Admin().User {
		u, local := s.Users.Get(me)
		if !local {
			return nil, errors.New("this account is kept on the authentication server: change the password there")
		}
		if in.New == "" {
			return nil, errors.New("the password needs at least 10 characters")
		}
		if err := s.Users.Update(u, in.New); err != nil {
			return nil, err
		}
		s.accountsChanged()
		s.auth.logoutUser(me)
		return true, nil
	}
	h, err := users.Hash(in.New)
	if err != nil {
		return nil, err
	}
	if err := s.Eng.SetPassword(h); err != nil {
		return nil, err
	}
	s.auth.logoutUser(me)
	return true, nil
}

// accountsChanged tells the PPPoE server who may dial in now.
func (s *Server) accountsChanged() { s.Eng.PPPoEAccountsChanged() }
