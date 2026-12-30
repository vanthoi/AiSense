package web

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/trace"
)

// optional are the services whose program is only installed when the admin
// switches them on.
var optional = map[string]struct {
	Name    string   // as people know it
	Program string   // present means installed
	Pkgs    []string // of Ubuntu
	Units   []string // of the packages, which must not run: AiSense has its own
}{
	"snmp":      {"snmpd", "snmpd", []string{"snmpd"}, []string{"snmpd"}},
	"upnp":      {"miniupnpd", "miniupnpd", []string{"miniupnpd-nftables"}, []string{"miniupnpd"}},
	"smart":     {"smartmontools", "smartctl", []string{"smartmontools"}, []string{"smartmontools"}},
	"ipsec":     {"IPsec", "swanctl", []string{"charon-systemd", "strongswan-swanctl", "libcharon-extauth-plugins", "libcharon-extra-plugins"}, []string{"strongswan"}},
	"recursive": {"Unbound", "unbound", []string{"unbound", "dns-root-data"}, []string{"unbound-resolvconf", "unbound"}},
	"openvpn":   {"OpenVPN", "openvpn", []string{"openvpn"}, []string{"openvpn"}},
	"igmp":      {"igmpproxy", "igmpproxy", []string{"igmpproxy"}, []string{"igmpproxy"}},
	"ups":       {"NUT", "upsc", []string{"nut-server", "nut-client"}, []string{"nut.target", "nut-server", "nut-monitor", "nut-driver-enumerator.path", "nut-driver-enumerator"}},
	"rclone":    {"rclone", "rclone", []string{"rclone"}, nil},
	"ldap":      {"LDAP tools", "ldapsearch", []string{"ldap-utils"}, nil},
	"ha":        {"keepalived", "keepalived", []string{"keepalived", "conntrackd"}, []string{"keepalived", "conntrackd"}},
}

var lookProgram = exec.LookPath // tests replace it

// lacking names the services c switches on whose program is not installed. The
// pages ask before applying, but the secondary of a pair is handed its
// settings, and a program can be removed later. As ensureNeeded in app.js.
func lacking(c *config.Config) (out []string) {
	on := func(wanted bool, service string) {
		if !wanted {
			return
		}
		if _, err := lookProgram(optional[service].Program); err != nil {
			out = append(out, service)
		}
	}
	on(c.UPnP.IGD || c.UPnP.PCP, "upnp")
	on(c.DNS.Recursive, "recursive")
	on(c.SNMP.Enabled, "snmp")
	on(c.UPS.Enabled, "ups")
	on(c.IGMP.Enabled, "igmp")
	on(c.OpenVPN.Enabled || slices.ContainsFunc(c.OpenVPNClients, func(x config.OpenVPNClient) bool { return !x.Disabled }), "openvpn")
	on(c.IPsec.Mobile.Enabled || slices.ContainsFunc(c.IPsec.Tunnels, func(x config.IPsecTunnel) bool { return !x.Disabled }), "ipsec")
	on(c.HA.Enabled, "ha")
	on(c.Offbox.Enabled && slices.Contains([]string{"ftp", "smb", "cloud"}, c.Offbox.Kind), "rclone")
	return out
}

func aptNames(services []string) string {
	var p []string
	for _, s := range services {
		p = append(p, optional[s].Pkgs...)
	}
	return strings.Join(p, " ")
}

// serviceNames are what people know the optional services by.
func serviceNames(services []string) string {
	var n []string
	for _, s := range services {
		n = append(n, optional[s].Name)
	}
	return strings.Join(n, ", ")
}

// missingWarnings tells of this machine and, on the primary, of the other one.
func (s *Server) missingWarnings() (out []string) {
	c, err := s.Eng.Confirmed()
	if err != nil {
		return nil
	}
	if l := lacking(c); len(l) > 0 {
		out = append(out, fmt.Sprintf("Switched on but not installed on this machine, so it does not run: %s. Install it: sudo apt install %s", serviceNames(l), aptNames(l)))
	}
	s.pair.mu.Lock()
	other := s.pair.lacking
	s.pair.mu.Unlock()
	if len(other) > 0 && c.HA.Enabled && c.HA.Role == "primary" {
		out = append(out, fmt.Sprintf("The other machine of the pair has not installed what is switched on: %s. It installs them by itself when it can reach the Internet. If this stays, run there: sudo apt install %s", serviceNames(other), aptNames(other)))
	}
	return out
}

func (s *Server) packages(*http.Request) (any, error) {
	out := map[string]bool{}
	for k, o := range optional {
		_, err := lookProgram(o.Program)
		out[k] = err == nil
	}
	return out, nil
}

func (s *Server) installService(r *http.Request) (any, error) {
	o, ok := optional[r.PathValue("service")]
	if !ok {
		return nil, errors.New("there is no such service")
	}
	if _, err := lookProgram(o.Program); err == nil {
		return true, nil
	}
	if err := s.addService(r, r.PathValue("service")); err != nil {
		return nil, err
	}
	return true, nil
}

var installPackages = install // tests replace it

// addService installs the program of an optional service and starts what needs it.
func (s *Server) addService(r *http.Request, service string) error {
	o := optional[service]
	if err := installPackages(r, o.Pkgs...); err != nil {
		return err
	}
	for _, u := range o.Units {
		// Through a unit of its own: for a package with an old-style start script
		// systemctl writes under /etc, which this service may not.
		if err := aptRun(40*time.Second, "", "systemd-run", "--quiet", "--wait", "--collect", "--property=RuntimeMaxSec=30", "systemctl", "disable", "--now", u); err != nil {
			return err
		}
		// A service that could not start without settings stays listed as
		// failed; there is nothing wrong once it is off.
		aptRun(10*time.Second, "", "systemctl", "reset-failed", u)
	}
	s.Eng.RestartOptional()
	return nil
}

// How long the secondary waits before it tries an installation again.
const followRetry = 10 * time.Minute

// installFollowed installs, on the secondary of a pair, what the settings taken
// over from the primary switch on. There the admin agreed to it already; here
// nobody is asked, and nobody would notice until the primary fails.
func (s *Server) installFollowed(r *http.Request, c *config.Config) {
	if !c.HA.Enabled || c.HA.Role != "secondary" {
		return
	}
	missing := lacking(c)
	if len(missing) == 0 {
		return
	}
	s.pair.mu.Lock()
	defer s.pair.mu.Unlock()
	if s.pair.installing || time.Since(s.pair.tried) < followRetry {
		return
	}
	s.pair.installing = true
	req := r.Clone(context.Background()) // outlives the call that started it
	go func() {
		var failed bool
		for _, service := range missing {
			if err := s.addService(req, service); err != nil {
				trace.Errorf("High availability: installing %s, which the primary uses: %v", optional[service].Name, err)
				failed = true
			}
		}
		s.pair.mu.Lock()
		defer s.pair.mu.Unlock()
		s.pair.installing = false
		if failed {
			s.pair.tried = time.Now()
		}
	}()
}

type portMapping struct {
	Proto   string `json:"proto"`
	Port    string `json:"port"`
	IP      string `json:"ip"`
	InPort  string `json:"in_port"`
	Until   int64  `json:"until"` // Unix seconds, 0 is until restart
	Program string `json:"program"`
}

// parseLeases reads the lease file of miniupnpd: proto:port:ip:port:until:name.
func parseLeases(text string) []portMapping {
	out := []portMapping{}
	for _, l := range strings.Split(text, "\n") {
		f := strings.SplitN(l, ":", 6)
		if len(f) != 6 {
			continue
		}
		var until int64
		for _, c := range f[4] {
			if c >= '0' && c <= '9' {
				until = until*10 + int64(c-'0')
			}
		}
		out = append(out, portMapping{f[0], f[1], f[2], f[3], until, f[5]})
	}
	return out
}

func (s *Server) upnpState(*http.Request) (any, error) {
	_, missing := lookProgram("miniupnpd")
	text, _ := os.ReadFile(compile.UPnPLeases)
	pid, _ := os.ReadFile("/run/aisense-upnp.pid")
	_, gone := os.Stat("/proc/" + strings.TrimSpace(string(pid)))
	return map[string]any{"installed": missing == nil, "running": len(pid) > 0 && gone == nil, "mappings": parseLeases(string(text))}, nil
}

func (s *Server) igmpState(*http.Request) (any, error) {
	_, missing := lookProgram("igmpproxy")
	err := exec.Command("systemctl", "is-active", "--quiet", "aisense-igmp").Run()
	routes, _ := os.ReadFile("/proc/net/ip_mr_cache")
	return map[string]any{"installed": missing == nil, "running": err == nil, "streams": parseStreams(string(routes))}, nil
}

type stream struct {
	Group   string `json:"group"`
	Source  string `json:"source"`
	Packets uint64 `json:"packets"`
	Bytes   uint64 `json:"bytes"`
}

// parseStreams reads /proc/net/ip_mr_cache: the multicast the kernel passes on.
// Addresses there are hexadecimal, lowest byte last in memory order.
func parseStreams(text string) []stream {
	out := []stream{}
	ip := func(s string) string {
		n, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return ""
		}
		var b [4]byte
		binary.NativeEndian.PutUint32(b[:], uint32(n))
		return netip.AddrFrom4(b).String()
	}
	for i, l := range strings.Split(text, "\n") {
		f := strings.Fields(l)
		if i == 0 || len(f) < 6 {
			continue
		}
		p, _ := strconv.ParseUint(f[3], 10, 64)
		b, _ := strconv.ParseUint(f[4], 10, 64)
		if g := ip(f[0]); g != "" {
			out = append(out, stream{g, ip(f[1]), p, b})
		}
	}
	return out
}
