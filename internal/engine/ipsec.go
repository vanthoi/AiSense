package engine

import (
	"os"
	"path/filepath"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/trace"
)

// IPsecDir holds what aisense-ipsec.service hands to strongSwan.
func (e *Engine) IPsecDir() string { return filepath.Join(filepath.Dir(e.paths.Config), "ipsec") }

// ipsec writes strongSwan's settings, and starts, restarts or stops it.
func (e *Engine) ipsec(c, prev *config.Config) {
	dir := e.IPsecDir()
	if m := c.IPsec.Mobile; m.Enabled && m.Host == "" && !c.IPsec.Locked() {
		n := *c
		n.IPsec.Mobile.Host = compile.PublicHost(c, e.res, false)
		if n.IPsec.Mobile.Host == "" {
			n.IPsec.Mobile.Enabled = false // no address yet: the WAN is down
		} else {
			cert, _ := os.ReadFile(filepath.Join(dir, "server.pem"))
			key, _ := os.ReadFile(filepath.Join(dir, "key.pem"))
			var err error
			if n.IPsec.Cert, n.IPsec.Key, err = c.IPsec.ServerCert(n.IPsec.Mobile.Host, string(cert), string(key)); err != nil {
				trace.Errorf("IPsec: %v", err)
				return
			}
		}
		c = &n
	}
	conf := compile.IPsecConf(c, e.res)
	main := filepath.Join(dir, "aisense.conf")
	if conf == "" {
		if _, err := os.Stat(main); err == nil {
			e.logIf(e.run("", "systemctl", "stop", "aisense-ipsec"))
			e.logIf(os.RemoveAll(dir))
		}
		return
	}
	files := map[string]string{"aisense.conf": conf, "ca.pem": "", "server.pem": "", "key.pem": ""}
	if c.IPsec.Mobile.Enabled {
		files["ca.pem"], files["server.pem"], files["key.pem"] = c.IPsec.CA, c.IPsec.Cert, c.IPsec.Key
	}
	same := prev != nil
	for name, text := range files {
		have, _ := os.ReadFile(filepath.Join(dir, name))
		same = same && string(have) == text
	}
	if same {
		return
	}
	err := os.MkdirAll(dir, 0o700)
	for name, text := range files {
		if err == nil {
			err = writeOrRemove(filepath.Join(dir, name), text)
		}
	}
	if err != nil {
		trace.Errorf("IPsec: %v", err)
		return
	}
	// The other side may not answer yet; applying does not wait for it.
	if err := e.run("", "systemctl", "restart", "--no-block", "aisense-ipsec"); err != nil {
		trace.Errorf("IPsec does not start: %v", err)
	}
}
