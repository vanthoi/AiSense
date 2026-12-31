package compile

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/config"
)

// An Auto is something the firewall does by itself, without a rule of the
// person: shown with their rules, read only.
type Auto struct {
	Where   string   `json:"where"`  // "in" to this machine, "through" it, or "redirect"
	Action  string   `json:"action"` // pass, block or redirect
	Devices []string `json:"-"`
	Ifaces  []string `json:"interfaces"` // IDs of the interfaces it holds for, empty for all
	Proto   string   `json:"proto"`
	Source  string   `json:"source"`
	Dest    string   `json:"dest"`
	Port    string   `json:"port"`
	To      string   `json:"to,omitempty"`
	Why     string   `json:"why"`            // what it is for, one of a fixed set
	Line    string   `json:"line,omitempty"` // the rule itself, when Why says nothing
}

var (
	autoIn      = regexp.MustCompile(`^iifname (\{[^}]*\}|"[^"]*") `)
	autoPort    = regexp.MustCompile(`\b(tcp|udp|th) dport (\{[^}]*\}|[\w-]+)`)
	autoSource  = regexp.MustCompile(`\bip6? saddr (\{[^}]*\}|@?[\w.:/-]+)`)
	autoDest    = regexp.MustCompile(`\bip6? daddr (\{[^}]*\}|@?[\w.:/-]+)`)
	autoTo      = regexp.MustCompile(`\b(?:dnat (?:ip6? )?to|redirect to) (\S+)`)
	autoComment = regexp.MustCompile(`\bcomment "([^"]*)"`)
	autoProto   = regexp.MustCompile(`\b(icmpv6|icmp|vrrp|esp|gre)\b`)
)

// Automatic reads what AiSense opens, closes and redirects by itself out of the
// ruleset it made. Read from the ruleset and not from the settings, so that
// nothing the firewall does can be missing from it.
func Automatic(ruleset string) []Auto {
	chains := map[string][]string{}
	name := ""
	table := ""
	for _, l := range strings.Split(ruleset, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "table "):
			table = l
		case !strings.HasPrefix(table, "table inet aisense {"):
		case strings.HasPrefix(l, "chain "):
			name = strings.Fields(l)[1]
		case l == "}":
			name = ""
		case name != "":
			chains[name] = append(chains[name], l)
		}
	}
	var out []Auto
	for _, c := range []struct{ chain, where string }{{"input", "in"}, {"forward", "through"}, {"prerouting", "redirect"}} {
		for _, line := range chains[c.chain] {
			if a, ok := autoLine(line, c.where); ok {
				out = append(out, a)
			}
		}
	}
	return out
}

func autoList(s string) []string {
	var out []string
	for _, f := range strings.Split(strings.Trim(s, "{ }"), ",") {
		if f = strings.Trim(strings.TrimSpace(f), `"`); f != "" {
			out = append(out, f)
		}
	}
	return out
}

func autoLine(line, where string) (Auto, bool) {
	a := Auto{Where: where}
	words := strings.Fields(autoComment.ReplaceAllString(line, ""))
	switch {
	case strings.HasPrefix(line, "type ") || strings.HasPrefix(line, "ct state ") || line == `iifname "lo" accept`:
		return a, false // answers to what was already let through
	case slices.Contains(words, "jump"):
		return a, false // the rules of the person, and counting
	case slices.Contains(words, "accept"):
		a.Action = "pass"
	case where == "redirect" && autoTo.MatchString(line):
		a.Action = "redirect"
	case slices.Contains(words, "drop") || slices.Contains(words, "reject"):
		a.Action = "block"
	default:
		return a, false
	}
	comment := ""
	if m := autoComment.FindStringSubmatch(line); m != nil {
		comment = m[1]
	}
	// The end of the chain, and what the person made: port forwards, 1:1 NAT.
	if comment == "default" || where == "redirect" && (strings.HasPrefix(comment, "f:") || strings.HasPrefix(comment, "o:")) {
		return a, false
	}
	if m := autoIn.FindStringSubmatch(line); m != nil {
		a.Devices = autoList(m[1])
	}
	if m := autoPort.FindStringSubmatch(line); m != nil {
		a.Proto, a.Port = m[1], strings.Join(autoList(m[2]), ", ")
		if m[1] == "th" {
			a.Proto = "tcp/udp"
		}
	} else if m := autoProto.FindString(line); m != "" {
		a.Proto = m
	}
	if m := autoSource.FindStringSubmatch(line); m != nil {
		a.Source = strings.Join(autoList(m[1]), ", ")
	}
	if m := autoDest.FindStringSubmatch(line); m != nil {
		a.Dest = strings.Join(autoList(m[1]), ", ")
	}
	if m := autoTo.FindStringSubmatch(line); m != nil {
		a.To = m[1]
	}
	switch {
	case comment == "ha" || strings.Contains(line, "vrrp"):
		a.Why = "ha"
	case comment == "admin only":
		a.Why = "adminonly"
	case comment == "anti-lockout":
		a.Why = "admin"
	case comment == "dns of dhcp":
		a.Why = "dns"
	case comment == "upnp" || a.Port == "1900" || a.Port == "5351" || a.Port == "2189":
		a.Why = "upnp"
	case a.Port == "67" && strings.Contains(line, "sport 68"):
		a.Why = "dhcp"
	case a.Port == "68" || a.Port == "546":
		a.Why = "provider"
	case a.Port == "123":
		a.Why = "time"
	case a.Port == "53":
		a.Why = "dns"
	case comment == "openvpn" || strings.Contains(line, `"ovpn`):
		a.Why = "openvpn"
	case comment == "only through the VPN" || comment == "ipsec down":
		a.Why = "vpnonly"
	case strings.HasPrefix(comment, "ipsec") || strings.Contains(line, "ipsec exists"):
		a.Why = "ipsec"
	case strings.HasPrefix(comment, "vpn") || strings.HasPrefix(comment, "site ") || strings.Contains(line, `"`+config.VPNDevice+`"`):
		a.Why = "vpn"
	case a.Port == "161":
		a.Why = "snmp"
	case strings.Contains(line, "vrrp") || strings.Contains(line, "dport "+strconv.Itoa(config.SyncPort)):
		a.Why = "ha"
	case strings.HasPrefix(line, "icmpv6 type"):
		a.Why = "ipv6"
	case comment == "tunnel" || a.Proto == "esp" || a.Proto == "gre":
		a.Why = "tunnel"
	case strings.Contains(line, "ct status dnat"):
		a.Why = "forward"
	case comment == "same interface":
		a.Why = "same"
	case comment == "off":
		a.Why = "off"
	default:
		a.Why, a.Line = "other", line
	}
	return a, true
}
