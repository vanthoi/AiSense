package config

import (
	"fmt"
	"slices"
)

// SyncPart is a part of the settings the primary can copy to the secondary.
type SyncPart struct{ ID, Name string }

// SyncParts are what can be copied. Everything that belongs to one machine,
// its cards, addresses, name, admin and HA settings, is never copied.
var SyncParts = []SyncPart{
	{"rules", "Rules and interface groups"},
	{"aliases", "Aliases"},
	{"nat", "NAT"},
	{"schedules", "Schedules"},
	{"shaper", "Bandwidth"},
	{"dhcp", "DHCP server and relay"},
	{"dns", "DNS"},
	{"routing", "Routing"},
	{"users", "Users and authentication servers"},
	{"vpn", "VPN"},
	{"block", "Block lists and attack protection"},
	{"services", "Dynamic DNS, Wake-on-LAN, SNMP, UPnP, IGMP, Captive Portal, PPPoE Server"},
}

func knownPart(id string) bool {
	return slices.ContainsFunc(SyncParts, func(p SyncPart) bool { return p.ID == id })
}

// TakeFrom is c with the named parts as p has them. p is not changed.
func (c *Config) TakeFrom(p *Config, parts []string) *Config {
	n, p := c.Clone(), p.Clone()
	for _, part := range parts {
		switch part {
		case "rules":
			n.Rules, n.Groups, n.LogDefault = p.Rules, p.Groups, p.LogDefault
		case "aliases":
			n.Aliases = p.Aliases
		case "nat":
			n.PortForwards, n.NAT = p.PortForwards, p.NAT
		case "schedules":
			n.Schedules = p.Schedules
		case "shaper":
			n.Shaper, n.Limits = p.Shaper, p.Limits
		case "dhcp":
			for i := range n.Interfaces {
				if from := p.Iface(n.Interfaces[i].ID); from != nil {
					n.Interfaces[i].DHCP = from.DHCP
				}
			}
			n.Relay, n.Relay6 = p.Relay, p.Relay6
		case "dns":
			n.DNS = p.DNS
		case "routing":
			n.Routing = p.Routing
		case "users": // the accounts themselves travel beside the settings
			n.AuthServers = p.AuthServers
		case "vpn":
			// The one standing by does not call out, see Standby.
			n.VPN, n.OpenVPN, n.IPsec, n.OpenVPNClients = p.VPN, p.OpenVPN, p.IPsec, p.OpenVPNClients
		case "block":
			n.Blocklists, n.Protect = p.Blocklists, p.Protect
		case "services":
			n.DDNS, n.Wake, n.SNMP, n.UPnP, n.IGMP, n.Portal, n.PPPoEServer = p.DDNS, p.Wake, p.SNMP, p.UPnP, p.IGMP, p.Portal, p.PPPoEServer
		}
	}
	n.Normalize()
	return n
}

func validateParts(parts []string) error {
	for _, p := range parts {
		if !knownPart(p) {
			return fmt.Errorf("high availability: unknown part %q to copy", p)
		}
	}
	return nil
}
