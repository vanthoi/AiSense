package compile

import "aisense/internal/config"

// PublicHost is where to reach this firewall when no address was entered: the
// name Dynamic DNS keeps for it, or the address WAN has now.
func PublicHost(c *config.Config, res Resolver, v6 bool) string {
	if name := c.PublicName(v6); name != "" {
		return name
	}
	private := ""
	for _, w := range c.WANs() {
		if w.Disabled || res == nil {
			continue
		}
		for _, p := range res(w.L3()) {
			a := p.Addr()
			if a.Is4In6() || a.Is6() != v6 || !a.IsGlobalUnicast() {
				continue
			}
			if !a.IsPrivate() {
				return a.String()
			}
			if private == "" && !v6 {
				private = a.String()
			}
		}
	}
	return private
}
