package engine

import (
	"fmt"
	"log"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/wg"
)

// wgSilent is how long without new keys means a connection is gone: WireGuard
// renews them every 2 minutes while there is traffic.
const wgSilent = 3 * time.Minute

// WireGuard runs in the kernel and writes no log of its own, so AiSense notes
// when a device or a site comes and goes. WireGuardLog is called every few
// seconds by one goroutine.
func (e *Engine) WireGuardLog() {
	c, _ := e.Live()
	if compile.VPN(c, nil) == nil {
		e.wgUp = nil
		return
	}
	seen, err := wg.Peers(config.VPNDevice)
	if err != nil {
		return // the VPN page says that it is not running
	}
	var lines []string
	e.wgUp, lines = wgChanges(e.wgUp, c, seen, time.Now())
	for _, l := range lines {
		log.Print("WireGuard: ", l)
	}
}

// wgChanges returns who is connected now, by public key, and what to note about
// those who came or went since before.
func wgChanges(before map[string]string, c *config.Config, seen map[string]wg.Status, now time.Time) (map[string]string, []string) {
	up := map[string]string{}
	var lines []string
	one := func(kind, name, pub string) {
		x := seen[pub]
		if x.Handshake.IsZero() || now.Sub(x.Handshake) >= wgSilent {
			return
		}
		who := fmt.Sprintf("%s %q", kind, name)
		up[pub] = who
		if _, was := before[pub]; !was {
			lines = append(lines, fmt.Sprintf("%s connected from %s", who, x.Endpoint))
		}
	}
	for _, p := range c.VPN.Peers {
		if pub, err := p.Public(); err == nil && !p.Disabled {
			one("device", p.Name, pub)
		}
	}
	for _, s := range c.VPN.Sites {
		if !s.Disabled {
			one("site", s.Name, s.PublicKey)
		}
	}
	for pub, who := range before {
		if _, is := up[pub]; !is {
			lines = append(lines, who+" disconnected")
		}
	}
	return up, lines
}
