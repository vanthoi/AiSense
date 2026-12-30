package compile

import (
	"encoding/json"
	"net/netip"

	"aisense/internal/config"
	"aisense/internal/pppoe"
)

// PPPoEServer is the settings file of "aisense pppoe-server", "" when it is off.
func PPPoEServer(c *config.Config) string {
	c = acting(c)
	s := c.PPPoEServer
	i := c.Iface(s.Interface)
	if !s.Enabled || i == nil || i.Disabled {
		return ""
	}
	p, err := netip.ParsePrefix(s.Address)
	if err != nil {
		return ""
	}
	o := pppoe.ServerConfig{Device: i.L3(), Address: s.Address, Methods: s.Methods(), DNS: s.DNS,
		Name: c.Hostname, Service: s.Service, Max: s.Sessions()}
	if len(o.DNS) == 0 {
		o.DNS = []string{p.Addr().String()}
	}
	if x := c.AuthServer(s.Accounts); x != nil {
		a := x.Server()
		o.Server = &a
	}
	b, _ := json.MarshalIndent(o, "", "  ")
	return string(b) + "\n"
}

func (g *gen) pppoeChain() {
	if !g.c.PPPoEServer.Enabled {
		return
	}
	g.p("\tchain if_%s {", config.PPPoERules)
	for _, r := range g.c.Rules {
		if r.Enabled && r.Interface == config.PPPoERules {
			g.rule(r)
		}
	}
	g.p("\t}")
}

// pppoeInput lets clients reach the DNS server and ping the firewall; anything
// else of it needs a rule.
func (g *gen) pppoeInput() {
	if !g.c.PPPoEServer.Enabled {
		return
	}
	g.p("\t\tiifname %q icmp type echo-request accept", config.PPPoEDevices)
	g.p("\t\tiifname %q meta l4proto { tcp, udp } th dport 53 accept", config.PPPoEDevices)
}

// pppoeForward comes after the rules of the clients, which can so block.
func (g *gen) pppoeForward() {
	if w := g.wans(); w != "" && g.c.PPPoEServer.Enabled && !g.c.PPPoEServer.Closed {
		g.p("\t\tiifname %q oifname { %s } counter accept comment \"pppoe clients\"", config.PPPoEDevices, w)
	}
}
