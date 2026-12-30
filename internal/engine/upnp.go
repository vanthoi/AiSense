package engine

import (
	"os"
	"path/filepath"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/trace"
)

// UPnPConfPath is read by aisense-upnp.service.
func (e *Engine) UPnPConfPath() string {
	return filepath.Join(filepath.Dir(e.paths.Config), "miniupnpd.conf")
}

// IGMPConfPath is read by aisense-igmp.service.
func (e *Engine) IGMPConfPath() string {
	return filepath.Join(filepath.Dir(e.paths.Config), "igmpproxy.conf")
}

// UPSConfPath is read by aisense-ups.service, with its two neighbours.
func (e *Engine) UPSConfPath() string {
	return filepath.Join(filepath.Dir(e.paths.Config), "nut", "ups.conf")
}

func (e *Engine) ups(c *config.Config, boot bool) {
	want, path := compile.UPSConf(c), e.UPSConfPath()
	if want != "" {
		dir := filepath.Dir(path)
		os.MkdirAll(dir, 0o700)
		e.logIf(WriteFile(filepath.Join(dir, "upsd.conf"), []byte("# Written by AiSense.\nLISTEN 127.0.0.1 3493\n"), 0o600))
		e.logIf(WriteFile(filepath.Join(dir, "upsd.users"), []byte("# Written by AiSense: nobody may change the UPS.\n"), 0o600))
	}
	e.daemon("aisense-ups", path, want, boot)
}

// daemon starts, restarts or stops a service of an optional package by its
// settings file. It never keeps the rest from being applied: the problem is
// shown on the page of the service.
func (e *Engine) daemon(unit, path, want string, boot bool) {
	have, err := os.ReadFile(path)
	if want == "" {
		if err == nil {
			e.logIf(e.run("", "systemctl", "stop", unit))
			e.logIf(os.Remove(path))
		}
		return
	}
	if !boot && string(have) == want {
		return
	}
	if err := WriteFile(path, []byte(want), 0o600); err != nil {
		trace.Errorf("%s: %v", unit, err)
		return
	}
	if err := e.run("", "systemctl", "restart", unit); err != nil {
		trace.Errorf("%s does not start: %v", unit, err)
	}
}

func (e *Engine) upnp(c, prev *config.Config) {
	if c.UPnP.Enabled() {
		os.MkdirAll(filepath.Dir(compile.UPnPLeases), 0o755) // fails only outside the service
	}
	e.daemon("aisense-upnp", e.UPnPConfPath(), compile.UPnPConf(c), prev == nil)
	e.daemon("aisense-igmp", e.IGMPConfPath(), compile.IGMPConf(c), prev == nil)
	e.ups(c, prev == nil)
	e.snmp(c, prev == nil)
}

// SNMPConfPath is read by aisense-snmp.service, which looks for a file of this
// name in a directory of its own.
func (e *Engine) SNMPConfPath() string {
	return filepath.Join(filepath.Dir(e.paths.Config), "snmp", "snmpd.conf")
}

func (e *Engine) snmp(c *config.Config, boot bool) {
	want := compile.SNMPConf(c)
	if want != "" {
		os.MkdirAll(filepath.Dir(e.SNMPConfPath()), 0o700) // writing tells what fails
	}
	e.daemon("aisense-snmp", e.SNMPConfPath(), want, boot)
}

// RestartOptional starts the optional services anew, after their package was
// installed for settings that were applied before.
func (e *Engine) RestartOptional() {
	c, _ := e.Live()
	e.mu.Lock()
	defer e.mu.Unlock()
	e.upnp(c, nil)
	e.openvpn(c, nil)
	e.openvpnClients(c, nil)
	e.ipsec(c, nil)
	e.ha(c)              // left running when it is
	if c.DNS.Recursive { // dnsmasq was not told about it while it was missing
		e.recursion(c, true)
		e.logIf(writeFile(e.paths.Dnsmasq, []byte(e.dnsmasqConf(c))))
		e.logIf(e.run("", "systemctl", "restart", "dnsmasq"))
	}
}

// ClearUPnP closes every port that programs have opened.
func (e *Engine) ClearUPnP() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.run("", "systemctl", "stop", "aisense-upnp"); err != nil {
		return err
	}
	os.Remove(compile.UPnPLeases)
	for _, chain := range []string{"prerouting", "postrouting", "forward"} {
		e.logIf(e.run("", "nft", "flush", "chain", "inet", "aisense_upnp", chain))
	}
	return e.run("", "systemctl", "start", "aisense-upnp")
}

// Time is the time in the zone this machine is set to.
func (e *Engine) Time() time.Time { return e.now() }
