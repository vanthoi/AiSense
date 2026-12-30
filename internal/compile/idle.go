package compile

import (
	"slices"
	"strings"

	"aisense/internal/config"
)

// IdleName sorts behind every real configuration of a card, netplan's
// (10-netplan-*) included, and before a catch-all such as
// zzzz-dracut-default.network, which some installations of Ubuntu have.
const IdleName = "90-aisense-idle.network"

// IdleCards keeps a network card that has no configuration switched off: on a
// firewall, a cable in an unused port must do nothing. A WAN or
// management card left to the system is not touched, since the system may be
// reaching it by that very catch-all.
func IdleCards(c *config.Config) string {
	var keep []string
	for _, i := range c.Interfaces {
		if i.Mode == "external" && !i.Disabled && i.Device != "" {
			keep = append(keep, i.Device)
		}
	}
	for _, w := range c.Wireless { // hostapd runs those
		if d := c.CardNames()[strings.ToLower(w.MAC)]; d != "" {
			keep = append(keep, d)
		}
	}
	slices.Sort(keep)
	s := "# Written by AiSense.\n[Match]\nType=ether wlan\nKind=!*\n"
	if len(keep) > 0 {
		s += "Name=!" + strings.Join(keep, " ") + "\n"
	}
	return s + "\n[Link]\nRequiredForOnline=no\nActivationPolicy=down\n\n[Network]\nDHCP=no\nLinkLocalAddressing=no\nIPv6AcceptRA=no\n"
}

// UpName holds the ports that are switched on without an address: the link
// comes up, so it can be watched, and nothing else.
const UpName = "89-aisense-up.network"

// UpCards is "" when there is no such port.
func UpCards(c *config.Config) string {
	var up []string
	for _, i := range c.Interfaces {
		if i.Mode == "external" && i.Type == "lan" && !i.Disabled && i.Device != "" {
			up = append(up, i.Device)
		}
	}
	if len(up) == 0 {
		return ""
	}
	slices.Sort(up)
	return "# Written by AiSense.\n[Match]\nName=" + strings.Join(up, " ") + "\n\n[Link]\nRequiredForOnline=no\nActivationPolicy=up\n\n[Network]\nDHCP=no\nLinkLocalAddressing=no\nIPv6AcceptRA=no\nConfigureWithoutCarrier=yes\n"
}
