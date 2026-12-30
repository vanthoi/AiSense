package engine

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/trace"
)

// OpenVPNDir holds the settings aisense-openvpn.service reads.
func (e *Engine) OpenVPNDir() string {
	return filepath.Join(filepath.Dir(e.paths.Config), "openvpn")
}

// openvpn writes the settings of the server and of its users, and starts,
// restarts or stops it.
func (e *Engine) openvpn(c, prev *config.Config) {
	dir := e.OpenVPNDir()
	ccd := filepath.Join(dir, "ccd")
	conf, users := compile.OpenVPNServer(c, ccd, e.res)
	main := filepath.Join(dir, "server.conf")
	if conf == "" {
		if _, err := os.Stat(main); err == nil {
			e.logIf(e.run("", "systemctl", "stop", "aisense-openvpn"))
			e.logIf(os.RemoveAll(dir))
		}
		return
	}
	list := filepath.Join(dir, "passwords")
	exe, _ := os.Executable()
	auth, hashes := compile.OpenVPNAuth(c, exe, list)
	conf += auth
	// The users are part of what is compared: who was removed is cut off.
	ids := []string{}
	for id := range users {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	want := conf
	for _, id := range ids {
		want += "# " + id + ": " + strings.ReplaceAll(users[id], "\n", "; ") + "\n"
	}
	for _, l := range strings.Split(strings.TrimSpace(hashes), "\n") {
		if l != "" {
			want += "# password " + l + "\n"
		}
	}
	if have, _ := os.ReadFile(main); prev != nil && string(have) == want {
		return
	}
	err := os.RemoveAll(ccd)
	if err == nil {
		err = os.MkdirAll(ccd, 0o700)
	}
	for _, id := range ids {
		if err == nil {
			err = WriteFile(filepath.Join(ccd, id), []byte(users[id]), 0o600)
		}
	}
	if err == nil {
		err = WriteFile(list, []byte(hashes), 0o600)
	}
	if err == nil {
		err = WriteFile(main, []byte(want), 0o600)
	}
	if err != nil {
		trace.Errorf("OpenVPN: %v", err)
		return
	}
	if err := e.run("", "systemctl", "restart", "aisense-openvpn"); err != nil {
		trace.Errorf("OpenVPN does not start: %v", err)
	}
}

// OpenVPNClientDir holds the settings of the connections to other servers.
func (e *Engine) OpenVPNClientDir() string {
	return filepath.Join(filepath.Dir(e.paths.Config), "openvpn-clients")
}

// openvpnClients starts, restarts and stops one service for each connection.
func (e *Engine) openvpnClients(c, prev *config.Config) {
	dir := e.OpenVPNClientDir()
	wanted := map[string]bool{}
	for _, x := range compile.Acting(c).OpenVPNClients {
		if x.Disabled {
			continue
		}
		auth, main := filepath.Join(dir, x.ID+".auth"), filepath.Join(dir, x.ID+".conf")
		conf, login, err := compile.OpenVPNClientConf(x, auth)
		if err != nil {
			trace.Errorf("OpenVPN of %s: %v", x.Name, err)
			continue
		}
		wanted[x.ID] = true
		have, _ := os.ReadFile(main)
		old, _ := os.ReadFile(auth)
		if prev != nil && string(have) == conf && string(old) == login {
			continue
		}
		err = os.MkdirAll(dir, 0o700)
		if err == nil {
			err = writeOrRemove(auth, login)
		}
		if err == nil {
			err = WriteFile(main, []byte(conf), 0o600)
		}
		if err != nil {
			trace.Errorf("OpenVPN of %s: %v", x.Name, err)
			continue
		}
		// It goes on trying by itself; applying does not wait for the other side.
		e.logIf(e.run("", "systemctl", "restart", "--no-block", "aisense-openvpn-client@"+x.ID))
	}
	old, _ := filepath.Glob(filepath.Join(dir, "*.conf"))
	for _, f := range old {
		if id := strings.TrimSuffix(filepath.Base(f), ".conf"); !wanted[id] {
			e.logIf(e.run("", "systemctl", "stop", "aisense-openvpn-client@"+id))
			e.logIf(os.Remove(f))
			os.Remove(filepath.Join(dir, id+".auth"))
		}
	}
}
