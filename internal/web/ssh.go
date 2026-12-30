package web

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"aisense/internal/config"
	"aisense/internal/sshd"
)

func (s *Server) sshRoutes(api func(string, handler)) {
	api("GET /api/ssh", func(*http.Request) (any, error) { return s.noteKeys(s.Eng.SSHD()), nil })
	api("POST /api/ssh/remove", func(r *http.Request) (any, error) {
		var in struct{ Account, Key string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		key, err := config.ParseSSHKey(in.Key)
		if err != nil {
			return nil, err
		}
		if err := sshd.Remove(in.Account, key); err != nil {
			return nil, err
		}
		log.Printf("an SSH key of the account %.32q was removed from Ubuntu by %s", in.Account, from(r))
		s.noteKeys(s.Eng.SSHD())
		return true, nil
	})
	api("POST /api/ssh/install", func(r *http.Request) (any, error) {
		if s.Eng.SSHD().Installed {
			return true, nil
		}
		return true, install(r, "openssh-server")
	})
	// A new pair: the private half goes to the browser once and is not kept.
	api("POST /api/ssh/newkey", func(r *http.Request) (any, error) {
		var in struct{ Name string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		private, public, err := sshd.NewKey(in.Name)
		if err != nil {
			return nil, err
		}
		log.Printf("SSH key pair %.60q made for %s", in.Name, from(r))
		return map[string]string{"private": private, "public": public}, nil
	})
	api("POST /api/ssh/checkkey", func(r *http.Request) (any, error) {
		var in struct{ Key string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		return config.ParseSSHKey(in.Key)
	})
}

// noteKeys keeps what the last look at the home directories found.
func (s *Server) noteKeys(st sshd.State) sshd.State {
	s.machineMu.Lock()
	defer s.machineMu.Unlock()
	s.keys, s.keysAt = st.Accounts, time.Now()
	return st
}

// strangeKeys tells of keys that open this machine, or were put there to, and
// are not in the list of AiSense. What was found is compared with the list as
// it is now, so accepting a key ends its warning at once.
func (s *Server) strangeKeys() (out []string) {
	if s.Eng == nil {
		return nil
	}
	live, _ := s.Eng.Live()
	listed := map[string]bool{}
	if live.SSH != nil {
		for _, k := range live.SSH.Keys {
			listed[k.Account+" "+k.Key] = true
		}
	}
	s.machineMu.Lock()
	defer s.machineMu.Unlock()
	for _, a := range s.keys {
		n := 0
		for _, k := range a.Found {
			if !listed[a.Name+" "+k.Key] {
				n++
			}
		}
		if n > 0 {
			out = append(out, fmt.Sprintf("SSH keys that AiSense does not manage: %d, in the account %s. See System, General settings, SSH, and remove those you do not know.", n, a.Name))
		}
	}
	return out
}
