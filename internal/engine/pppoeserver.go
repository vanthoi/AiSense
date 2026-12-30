package engine

import (
	"encoding/json"
	"os"
	"path/filepath"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/pppoe"
	"aisense/internal/trace"
)

// PPPoEServerDir holds what aisense-pppoed.service reads.
func (e *Engine) PPPoEServerDir() string {
	return filepath.Join(filepath.Dir(e.paths.Config), "pppoe-server")
}

// SetPPPoEUsers tells where the accounts of those who may dial in come from.
func (e *Engine) SetPPPoEUsers(f func() []pppoe.Account) {
	e.pppMu.Lock()
	e.pppUsers = f
	e.pppMu.Unlock()
	e.PPPoEAccountsChanged()
}

// PPPoEAccountsChanged writes the accounts, which the server reads as it needs
// them: it cuts off who was removed by itself.
func (e *Engine) PPPoEAccountsChanged() {
	e.pppMu.Lock()
	defer e.pppMu.Unlock()
	dir := e.PPPoEServerDir()
	if _, err := os.Stat(dir); err != nil || e.pppUsers == nil {
		return // the server is off
	}
	l := e.pppUsers()
	if l == nil {
		l = []pppoe.Account{}
	}
	b, err := json.Marshal(l)
	if err == nil {
		err = WriteFile(filepath.Join(dir, "accounts.json"), b, 0o600)
	}
	if err != nil {
		trace.Errorf("PPPoE server: %v", err)
	}
}

// pppoeServer writes the settings of the server and starts, restarts or stops it.
func (e *Engine) pppoeServer(c, prev *config.Config) {
	dir := e.PPPoEServerDir()
	main := filepath.Join(dir, "server.json")
	want := ""
	if compile.PPPoEServer(c) != "" {
		want = compile.PPPoEServer(c.Seal())
	}
	if want == "" {
		if _, err := os.Stat(main); err == nil {
			e.logIf(e.run("", "systemctl", "stop", "aisense-pppoed"))
			e.logIf(os.RemoveAll(dir))
		}
		return
	}
	if have, _ := os.ReadFile(main); prev != nil && string(have) == want {
		return
	}
	err := os.MkdirAll(dir, 0o700)
	if err == nil {
		err = WriteFile(main, []byte(want), 0o600)
	}
	if err != nil {
		trace.Errorf("PPPoE server: %v", err)
		return
	}
	e.PPPoEAccountsChanged()
	if err := e.run("", "systemctl", "restart", "aisense-pppoed"); err != nil {
		trace.Errorf("The PPPoE server does not start: %v", err)
	}
}
