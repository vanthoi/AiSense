package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
)

// hangUp ends the PPPoE connection with that device and leaves those of other
// WANs alone. It stays down until activate writes its settings again.
func (e *Engine) hangUp(dev string) error {
	b, _ := os.ReadFile(e.paths.PPPoE)
	var l []map[string]any
	if json.Unmarshal(b, &l) != nil || len(l) < 2 { // at most one, which is this one
		var one map[string]any
		if json.Unmarshal(b, &one) == nil && one["name"] != dev {
			return nil
		}
		return e.run("", "systemctl", "stop", "aisense-pppoe")
	}
	n := len(l)
	l = slices.DeleteFunc(l, func(c map[string]any) bool { return c["name"] == dev })
	if len(l) == n {
		return nil
	}
	b, _ = json.MarshalIndent(l, "", "  ")
	if err := writeFile(e.paths.PPPoE, b); err != nil {
		return err
	}
	if e.run("", "systemctl", "reload", "aisense-pppoe") != nil { // an old service file, or it does not run
		return e.run("", "systemctl", "stop", "aisense-pppoe")
	}
	for range 30 { // until the provider has been told
		if _, err := net.InterfaceByName(dev); err != nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

// hangUpOn does so for the WAN whose card has the name dev.
func (e *Engine) hangUpOn(dev string) error {
	for _, w := range e.running.WANs() {
		if w.Device == dev {
			return e.hangUp(config.PPPName(w.ID))
		}
	}
	return nil
}

var wanNames = []string{"wan2", "wan3", "wan4", "wan5", "wan6", "wan7", "wan8", "wan9"}

// several reports whether settings for "aisense pppoe" hold a list.
func several(s string) bool { return strings.HasPrefix(s, "[") }

// Reconnect dials the PPPoE connection of one WAN again.
func (e *Engine) Reconnect(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	i := c.Iface(id)
	if i == nil || i.Disabled || i.Mode != "pppoe" {
		return errors.New("this interface has no connection to renew")
	}
	s := compile.PPPoE(c.Seal())
	if !several(s) {
		return e.run("", "systemctl", "restart", "aisense-pppoe")
	}
	if err := e.hangUp(i.L3()); err != nil {
		return err
	}
	if err := writeFile(e.paths.PPPoE, []byte(s)); err != nil {
		return err
	}
	return e.run("", "systemctl", "reload-or-restart", "aisense-pppoe")
}

// priorities gives a VLAN that exists already its new priority; systemd only
// does so for one it makes.
func (e *Engine) priorities(c, prev *config.Config) {
	if e.paths.Networkd == "" || prev == nil {
		return
	}
	for _, v := range c.VLANs {
		if o := prev.VLAN(v.ID); o == nil || o.Priority == v.Priority || c.On(v.ID) == nil && c.BridgeOf(v.ID) == nil {
			continue
		}
		e.logIf(e.run("", "ip", append([]string{"link", "set", "dev", c.Device(v.ID), "type", "vlan", "egress-qos-map"}, compile.VLANMap(v, ":")...)...))
	}
}

// newInterface refuses what cannot be added to the running config.
func newInterface(i config.Interface) error {
	switch {
	// On a card the device has the card's name, see nameByMachine.
	case reOpt.MatchString(i.ID) && (i.Device == i.ID || i.MAC != "" || i.Port != "") && i.Type == "lan":
	case i.ID == "mgmt" && (i.Device == "mgmt0" || i.MAC != "") && i.Type == "mgmt":
	case slices.Contains(wanNames, i.ID) && (i.Device == i.ID || i.MAC != "" || i.Port != "") && i.Type == "wan":
	default:
		return fmt.Errorf("interface %q cannot be added", i.ID)
	}
	return nil
}
