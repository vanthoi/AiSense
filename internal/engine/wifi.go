package engine

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/deps"
)

// HasHostapd reports whether the programs for Wi-Fi access points are there:
// hostapd runs one, iw tells what the card can do. Only those who use one need
// them.
func HasHostapd() bool {
	_, err := os.Stat("/usr/sbin/hostapd")
	return err == nil && deps.WiFi()
}

// wifi starts, changes or stops the access points.
func (e *Engine) wifi(c, prev *config.Config, moved bool) error {
	if e.paths.WiFi == "" || c.WiFiLocked() {
		return nil
	}
	want, have := compile.WiFi(c), map[string]string{}
	files, _ := filepath.Glob(filepath.Join(e.paths.WiFi, "*.conf"))
	for _, f := range files {
		b, _ := os.ReadFile(f)
		have[strings.TrimSuffix(filepath.Base(f), ".conf")] = string(b)
	}
	if maps.Equal(want, have) && (!moved || len(want) == 0) {
		return nil
	}
	for _, f := range files {
		if err := os.Remove(f); err != nil {
			return err
		}
	}
	if len(want) == 0 {
		return e.run("", "systemctl", "stop", "aisense-wifi")
	}
	if !e.Hostapd() {
		return errors.New("Wi-Fi needs the packages hostapd and iw, install them on the Wireless page first")
	}
	if err := os.MkdirAll(e.paths.WiFi, 0o700); err != nil {
		return err
	}
	for dev, s := range want {
		if err := writeFile(filepath.Join(e.paths.WiFi, dev+".conf"), []byte(s)); err != nil {
			return err
		}
	}
	if err := e.run("", "systemctl", "restart", "aisense-wifi"); err != nil {
		return err
	}
	// hostapd ends when the card cannot do what was asked, but when the channel
	// may not be used it goes on without transmitting. The card has a carrier
	// only while it is on the air.
	for end := time.Now().Add(e.WiFiWait); ; time.Sleep(200 * time.Millisecond) {
		silent := ""
		for dev := range want {
			if !e.OnAir(dev) {
				silent = dev
			}
		}
		if silent == "" {
			return nil
		}
		if time.Now().After(end) {
			return errors.New("the Wi-Fi card does not transmit with these settings: the card or the country does not allow this channel. Try another channel, another band or a width of 20 MHz; details are in the Wi-Fi log")
		}
	}
}

func onAir(dev string) bool {
	b, err := os.ReadFile("/sys/class/net/" + dev + "/carrier")
	return err == nil && strings.TrimSpace(string(b)) == "1"
}

func mtus(c *config.Config) map[string]int {
	m := map[string]int{}
	for mac, dev := range c.CardNames() {
		if i := c.On(mac); i == nil || i.Mode != "external" {
			m[dev] = c.PortMTU(mac)
		}
	}
	for _, i := range c.Interfaces {
		if i.Port != "" {
			m[i.Device] = c.PortMTU(i.Port)
		}
	}
	return m
}

// haveCards reports whether every card of c is in this machine.
func (e *Engine) haveCards(c *config.Config) bool {
	have := e.running.CardNames()
	if l, err := e.Cards(); err == nil {
		for _, k := range l {
			have[k.MAC] = k.Name
		}
	}
	for mac := range c.CardNames() {
		if _, ok := have[mac]; !ok {
			return false
		}
	}
	return len(c.CardNames()) > 0
}
