package web

import (
	"errors"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"aisense/internal/compile"
	"aisense/internal/sysinfo"
)

type ovpnClient struct {
	ID    string `json:"id"`
	From  string `json:"from"`
	IP    string `json:"ip"`
	Down  uint64 `json:"down"` // bytes sent to them
	Up    uint64 `json:"up"`
	Since int64  `json:"since"` // Unix seconds
}

// ovpnLink is a connection to another server; IP is "" while it is not up.
type ovpnLink struct {
	ID string `json:"id"`
	IP string `json:"ip"`
}

// parseStatus reads the status file of an OpenVPN server, version 2.
func parseStatus(text string) []ovpnClient {
	out := []ovpnClient{}
	for _, l := range strings.Split(text, "\n") {
		// CLIENT_LIST,name,real,virtual,virtual6,received,sent,since,since_t,...
		f := strings.Split(strings.TrimSpace(l), ",")
		if len(f) < 9 || f[0] != "CLIENT_LIST" || f[1] == "UNDEF" {
			continue
		}
		up, _ := strconv.ParseUint(f[5], 10, 64)
		down, _ := strconv.ParseUint(f[6], 10, 64)
		since, _ := strconv.ParseInt(f[8], 10, 64)
		out = append(out, ovpnClient{f[1], f[2], f[3], down, up, since})
	}
	return out
}

func (s *Server) openvpnState(*http.Request) (any, error) {
	_, missing := lookProgram("openvpn")
	on := exec.Command("systemctl", "is-active", "--quiet", "aisense-openvpn").Run() == nil
	b, _ := os.ReadFile(compile.OpenVPNStatus)
	clients := []ovpnClient{}
	if on {
		clients = parseStatus(string(b))
	}
	links := []ovpnLink{}
	for _, x := range s.live().OpenVPNClients {
		l := ovpnLink{ID: x.ID}
		if !x.Disabled {
			for _, p := range sysinfo.Prefixes(x.Device()) {
				if p.Addr().Is4() {
					l.IP = p.Addr().String()
				}
			}
		}
		links = append(links, l)
	}
	return map[string]any{"installed": missing == nil, "running": on, "clients": clients, "links": links}, nil
}

// openvpnProfile is the file one person imports. It holds their key.
func (s *Server) openvpnProfile(r *http.Request) (any, error) {
	c := s.Eng.Draft()
	u := c.OpenVPN.User(r.PathValue("id"))
	if u == nil {
		return nil, errors.New("there is no such user; save first")
	}
	// A file for someone the server does not know yet is refused when used.
	if now := s.live().OpenVPN.User(u.ID); now == nil || now.AskPassword != u.AskPassword {
		return nil, errors.New("press Apply first: the server does not know this user yet")
	}
	host := c.OpenVPN.Host
	if host == "" {
		host, _ = vpnHost(c)
	}
	if c.OpenVPN.Host6 == "" {
		n := *c
		n.OpenVPN.Host6 = compile.PublicHost(c, sysinfo.Prefixes, true)
		c = &n
	}
	text, err := compile.OpenVPNProfile(c, *u, host)
	if err != nil {
		return nil, err
	}
	return map[string]string{"name": u.ID + ".ovpn", "text": text}, nil
}
