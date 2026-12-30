package main

import (
	"errors"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/nic"
)

// reach is one way to the admin page after the restart.
type reach struct {
	role    string // lan | mgmt | wan
	card    string // as it is called now
	mac     string
	addr    netip.Addr // invalid when not known before the restart
	changes bool       // the address is given by DHCP and may differ
	dhcp    bool       // lan: a computer plugged in gets an address
	ssh     bool       // the person running setup is connected through this card
}

// ways lists where the admin page will be, the LAN first.
func ways(c *config.Config, cards []nic.Card) []reach {
	var out []reach
	for _, want := range []string{"lan", "mgmt", "wan"} {
		for _, i := range c.Interfaces {
			if i.ID != want || i.Disabled || want == "wan" && !c.Web.WANAdmin {
				continue
			}
			r := reach{role: want, card: i.Device, mac: i.MAC, dhcp: i.DHCP.Enabled}
			var now netip.Addr
			for _, k := range cards {
				if strings.EqualFold(k.MAC, i.MAC) {
					r.card, r.ssh = k.Name, k.SSH
					now = k.Addr.Addr()
				}
			}
			if p, err := netip.ParsePrefix(i.Address); err == nil && i.Mode == "static" {
				r.addr = p.Addr()
			} else {
				r.addr, r.changes = now, true
			}
			out = append(out, r)
		}
	}
	return out
}

// sayAccess tells how to reach the machine after the restart. user is the
// account that runs the installation, "" if not known.
func sayAccess(c *config.Config, cards []nic.Card, user string) {
	if user == "" || user == "root" {
		user = "USER"
	}
	port := strconv.Itoa(c.Web.Port)
	sayln("\nHOW TO GET IN AFTER THE RESTART (write this down):")
	connected := false
	for _, r := range ways(c, cards) {
		a := r.addr.String()
		if !r.addr.IsValid() {
			a = "?"
		}
		url := "https://" + a + ":" + port
		switch r.role {
		case "lan":
			say("\n  From the inside network (card %s, MAC %s):\n", r.card, r.mac)
			if r.dhcp {
				sayln("    Plug a computer into this card, leave it on automatic address, and open:")
			} else {
				sayln("    Give a computer an address in the same network, plug it into this card, and open:")
			}
		case "mgmt":
			say("\n  From the management network (card %s, MAC %s), open:\n", r.card, r.mac)
		case "wan":
			say("\n  From the WAN side (card %s, MAC %s), open:\n", r.card, r.mac)
		}
		say("    %s\n    SSH: ssh %s@%s\n", url, user, a)
		if r.changes {
			sayln("    This address comes from DHCP and may change: look it up in the router it is connected to.")
		}
		if r.ssh {
			connected = true
			say("    You are connected through this card now: reconnect to %s.\n", a)
		}
	}
	for _, k := range cards {
		if k.SSH && !connected {
			sayln("\n  WARNING: the card you are connected through now will not take administration after the restart.")
		}
	}
	sayln("\n  The browser warns about the certificate the first time: that is expected. User name: admin.")
}

// issue is shown on the console of the machine, above the sign-in.
func issue(c *config.Config) string {
	var b strings.Builder
	port := strconv.Itoa(c.Web.Port)
	for _, r := range ways(c, nil) {
		// \4{card} is replaced by the console with the address of the card.
		for _, i := range c.Interfaces {
			if i.ID == r.role {
				b.WriteString("AiSense (" + i.Name + "): https://\\4{" + i.L3() + "}:" + port + "\n")
			}
		}
	}
	return b.String() + "\n"
}

// access prints the ways in for the configuration on this machine.
func access() error {
	b, err := os.ReadFile(engine.DefaultPaths().Config)
	if err != nil {
		return errors.New("AiSense is not set up here yet")
	}
	c, err := config.Parse(b)
	if err != nil {
		return err
	}
	cards, err := nic.Detect()
	if err != nil {
		return err
	}
	sayAccess(c, cards, os.Getenv("SUDO_USER"))
	return nil
}
