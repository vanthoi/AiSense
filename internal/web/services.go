package web

import (
	"log"
	"net/http"
	"slices"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/trace"
)

// service is a system service AiSense depends on. One entry here gives it a
// row on the services page, a restart button and a tab in the logs.
type service struct {
	ID, Name, About string
	Units           []string // the first one decides the state
	Restart         bool     // safe to restart from the UI
	Used            func(*config.Config) bool
	Tag             string // the lines of the log that belong to it, when a program does two jobs
}

func always(*config.Config) bool { return true }

var services = []service{
	{"dhcp", "DHCP", "Gives LAN machines their IP. Runs in the same program as DNS, so both restart together", []string{"dnsmasq.service"}, true, always, "dnsmasq-dhcp"},
	{"dns", "DNS", "Answers name lookups. Runs in the same program as DHCP, so both restart together", []string{"dnsmasq.service"}, true, always, "dnsmasq"},
	{"resolved", "DNS encryption", "Sends name lookups encrypted to the DNS servers", []string{"systemd-resolved.service"}, true,
		func(c *config.Config) bool { return c.DNS.Encrypt }, ""},
	{"recursive", "DNS resolver", "Looks names up from the root servers on", []string{"aisense-unbound.service"}, true,
		func(c *config.Config) bool { return c.DNS.Recursive }, "unbound"},
	{"time", "Time service", "Keeps the clock right and answers machines that ask for the time", []string{"chrony.service"}, true, always, ""},
	{"pppoe", "PPPoE", "Connects WAN through the provider with a PPPoE account", []string{"aisense-pppoe.service"}, true,
		func(c *config.Config) bool { return compile.PPPoE(c) != "" }, ""},
	{"wifi", "Wi-Fi", "Runs the Wi-Fi access point", []string{"aisense-wifi.service"}, true, func(c *config.Config) bool { return len(compile.WiFi(c)) > 0 }, ""},
	{"network", "Network cards", "Sets card addresses, gets the WAN IP by DHCP", []string{"systemd-networkd.service"}, false, always, ""},
	{"ssh", "SSH", "Lets an administrator sign in to this machine from a command line", []string{"ssh.service", "ssh.socket"}, true, always, ""},
	{"web", "Admin page", "Shows this page. Runs without rights on this machine", []string{"aisense-web.service"}, false, always, ""},
	{"aisense", "AiSense", "Loads and checks the firewall rules, applies every change", trace.Units, false, always, ""},
	{"ipsec", "IPsec", "Tunnels to other networks, and the VPN built into phones", []string{"aisense-ipsec.service"}, true,
		func(c *config.Config) bool { return c.IPsec.Active() }, "ipsec"},
	{"openvpn", "OpenVPN", "Lets people in from outside", []string{"aisense-openvpn.service"}, true,
		func(c *config.Config) bool { return c.OpenVPN.Enabled }, "openvpn"},
	{"pppoed", "PPPoE Server", "Lets devices dial in on a local network card", []string{"aisense-pppoed.service"}, true,
		func(c *config.Config) bool { return c.PPPoEServer.Enabled }, ""},
	{"snmp", "SNMP", "Lets monitoring software read the state of this machine", []string{"aisense-snmp.service"}, true,
		func(c *config.Config) bool { return c.SNMP.Enabled }, "snmpd"},
	{"upnp", "UPnP IGD & PCP", "Opens ports for programs that ask", []string{"aisense-upnp.service"}, true,
		func(c *config.Config) bool { return c.UPnP.Enabled() }, "miniupnpd"},
	{"igmp", "IGMP Proxy", "Passes multicast, such as IPTV, to the LANs", []string{"aisense-igmp.service"}, true,
		func(c *config.Config) bool { return c.IGMP.Enabled }, "igmpproxy"},
	{"ups", "UPS", "Watches the battery backup on USB", []string{"aisense-ups.service"}, true,
		func(c *config.Config) bool { return compile.UPSConf(c) != "" }, ""},
}

func findService(id string) *service {
	if i := slices.IndexFunc(services, func(s service) bool { return s.ID == id }); i >= 0 {
		return &services[i]
	}
	return nil
}

type serviceView struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Names   map[string]string `json:"names,omitempty"` // of a plugin, by language
	About   string            `json:"about"`
	State   string            `json:"state"` // running | failed | stopped | unused
	Restart bool              `json:"restart"`
}

func (s *Server) listServices(*http.Request) (any, error) {
	c, _ := s.Eng.Live()
	out := []serviceView{}
	for _, x := range services {
		v := serviceView{ID: x.ID, Name: x.Name, About: x.About, State: "unused", Restart: x.Restart}
		if x.ID == "ssh" { // its own rules, see engine.SSHStatus
			managed, wanted, state := s.Eng.SSHStatus()
			v.State, v.Restart = state, state != "stopped" || wanted
			switch {
			case !managed:
				v.About = "Set up by Ubuntu. AiSense only shows it, until the SSH page is saved"
			case !wanted && state == "stopped":
				v.State = "unused"
			case !wanted:
				v.State, v.Restart = "failed", false
				v.About = "Turned off on the SSH page but running. The service watchdog turns it off again"
			}
		} else if x.Used(c) {
			switch unitState(x.Units[0]) {
			case "active", "reloading":
				v.State = "running"
			case "failed", "activating":
				v.State = "failed"
			default:
				v.State = "stopped"
			}
		} else {
			v.Restart = false
		}
		out = append(out, v)
	}
	for _, p := range s.Plugins.View() {
		st := map[string]string{"running": "running", "silent": "failed", "crashed": "failed", "off": "unused"}[p.State]
		if st == "" {
			st = "stopped"
		}
		out = append(out, serviceView{ID: "plugin:" + p.Manifest.ID, Name: p.Manifest.Name, Names: p.Manifest.Names(), About: "Plugin", State: st})
	}
	return out, nil
}

func (s *Server) restartService(r *http.Request) (any, error) {
	x := findService(r.PathValue("id"))
	c, _ := s.Eng.Live()
	if x == nil || !x.Restart || !x.Used(c) {
		return nil, httpError{404, "this service cannot be restarted"}
	}
	log.Printf("restarted %s from %s", x.Name, from(r))
	if x.ID == "ssh" { // socket and service have to be started in order
		if _, wanted, state := s.Eng.SSHStatus(); !wanted && state == "stopped" {
			return nil, httpError{404, "this service cannot be restarted"}
		}
		return true, s.Eng.RestartSSH()
	}
	return true, engine.Exec("", "systemctl", "restart", x.Units[0])
}

// switchService stops or starts a service by hand, until the next apply or
// restart. SSH is turned off on its own page: stopping it here could lock the
// owner out without saying so.
func (s *Server) switchService(r *http.Request) (any, error) {
	x, verb := findService(r.PathValue("id")), r.PathValue("verb")
	c, _ := s.Eng.Live()
	if x == nil || !x.Restart || x.ID == "ssh" || !x.Used(c) || verb != "stop" && verb != "start" {
		return nil, httpError{404, "this service cannot be stopped or started here"}
	}
	log.Printf("%s: %s from %s", x.Name, verb, from(r))
	return true, engine.Exec("", "systemctl", verb, x.Units[0])
}

// renew asks for a new DHCP address, or dials PPPoE again.
func (s *Server) renew(r *http.Request) (any, error) {
	c, _ := s.Eng.Live()
	i := c.Iface(r.PathValue("id"))
	if i == nil || i.Disabled || i.Mode != "dhcp" && i.Mode != "pppoe" {
		return nil, httpError{404, "this interface has no connection to renew"}
	}
	log.Printf("connection of %s renewed by %s", i.Name, from(r))
	if i.Mode == "pppoe" {
		return true, s.Eng.Reconnect(i.ID)
	}
	return true, engine.Exec("", "networkctl", "renew", i.Device)
}
