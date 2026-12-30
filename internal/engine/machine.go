package engine

import (
	"fmt"
	"regexp"
	"strings"

	"aisense/internal/config"
)

// roleDevice is the device name of an interface that sits on a VLAN, bridge or
// LAGG, which AiSense makes and names itself.
func roleDevice(id string) string {
	switch id {
	case "wan", "lan", "mgmt":
		return id + "0"
	}
	return id
}

// reRole matches the names older installations gave cards after their role.
var reRole = regexp.MustCompile(`^(wan0|wan[2-9]|lan0|mgmt0|opt[1-9][0-9]?)$`)

// nameByMachine settles the device names of a draft. A card keeps the name it
// has: giving it a role does not rename it, which would take down whatever
// already runs over it, such as the VLAN of a WAN. A card nobody has used yet
// keeps the name the machine gave it, and so does one that is taken out of the
// role it was named after.
func (e *Engine) nameByMachine(c *config.Config) {
	known := e.running.CardNames()
	var system map[string]string
	name := func(mac string) string {
		if n := known[mac]; n != "" && !reRole.MatchString(n) {
			return n
		}
		if system == nil {
			system = map[string]string{}
			if cards, err := e.Cards(); err == nil {
				for _, k := range cards {
					if k.Problem == "" {
						system[k.MAC] = k.System
					}
				}
			}
		}
		return system[mac]
	}
	cards := c.CardNames()
	for i := range c.Cards {
		if d := name(strings.ToLower(c.Cards[i].MAC)); d != "" {
			c.Cards[i].Device, cards[strings.ToLower(c.Cards[i].MAC)] = d, d
		}
	}
	for i := range c.Interfaces {
		n := &c.Interfaces[i]
		old := e.running.Iface(n.ID)
		switch {
		case n.MAC != "":
			if old != nil && strings.EqualFold(old.MAC, n.MAC) {
				n.Device = old.Device
			} else if d := name(strings.ToLower(n.MAC)); d != "" {
				n.Device = d
			}
		case n.Port != "" && old != nil && old.MAC == "" && old.Port == n.Port:
			n.Device = old.Device // what runs is not renamed
		case c.VLAN(n.Port) != nil:
			// As pfSense names it: the card and the number, enp5s0f0.10.
			v := c.VLAN(n.Port)
			on := cards[strings.ToLower(v.Card)]
			if c.Lagg(v.Card) != nil {
				on = v.Card // a LAGG is a device of that name
			}
			d := fmt.Sprintf("%s.%d", on, v.Tag)
			if on == "" || len(d) > 15 {
				d = roleDevice(n.ID)
			}
			n.Device = d
		case old != nil && old.MAC != "" && n.Device == old.Device:
			n.Device = roleDevice(n.ID) // the card needs its name for itself now
		}
	}
}
