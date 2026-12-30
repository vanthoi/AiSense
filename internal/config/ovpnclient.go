package config

import (
	"fmt"
	"slices"
	"strings"

	"aisense/internal/secret"
)

// OpenVPNClient connects this machine to an OpenVPN server elsewhere, so that
// the LANs reach what is behind it.
type OpenVPNClient struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Disabled bool   `json:"disabled,omitempty"`
	Profile  string `json:"profile,omitempty"` // the .ovpn file; it holds keys, encrypted on disk
	User     string `json:"user,omitempty"`
	Password string `json:"password,omitempty"` // encrypted on disk
}

// Device is the network device of the connection.
func (c OpenVPNClient) Device() string { return "ovc-" + c.ID }

// What a profile may say. Everything else is refused: a profile comes from
// elsewhere, and OpenVPN can be told to run programs and to write files.
var (
	profileKeep = []string{"proto", "remote", "remote-random", "port", "cipher", "data-ciphers", "data-ciphers-fallback", "auth", "key-direction",
		"remote-cert-tls", "verify-x509-name", "tls-version-min", "tls-version-max", "tls-cipher", "tls-ciphersuites", "tun-mtu", "mssfix", "fragment",
		"float", "keepalive", "ping", "ping-restart", "reneg-sec", "explicit-exit-notify", "peer-fingerprint", "compress", "comp-lzo", "server-poll-timeout", "connect-retry"}
	// Said by AiSense itself, or without meaning here.
	profileDrop = []string{"client", "dev", "dev-type", "nobind", "resolv-retry", "persist-key", "persist-tun", "auth-user-pass", "auth-nocache", "verb", "mute",
		"setenv", "block-outside-dns", "redirect-gateway", "dhcp-option", "register-dns", "sndbuf", "rcvbuf", "pull", "tls-client", "ignore-unknown-option", "mute-replay-warnings", "auth-retry"}
	profileBlocks = []string{"ca", "cert", "key", "tls-auth", "tls-crypt", "tls-crypt-v2", "extra-certs", "peer-fingerprint"}
)

// CleanProfile keeps what a profile may say, and tells what it may not.
func CleanProfile(text string) (string, error) {
	var out strings.Builder
	block, remote, ca := "", false, false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		s := strings.TrimSpace(line)
		if block != "" {
			out.WriteString(s + "\n")
			if s == "</"+block+">" {
				block = ""
			} else if strings.HasPrefix(s, "<") {
				return "", fmt.Errorf("the profile is damaged near %q", s)
			}
			continue
		}
		if s == "" || s[0] == '#' || s[0] == ';' {
			continue
		}
		if name, ok := strings.CutPrefix(s, "<"); ok {
			name, ok = strings.CutSuffix(name, ">")
			if !ok || !slices.Contains(profileBlocks, name) {
				return "", fmt.Errorf("the profile uses %q, which is not accepted", s)
			}
			block, ca = name, ca || name == "ca" || name == "peer-fingerprint"
			out.WriteString(s + "\n")
			continue
		}
		f := strings.Fields(strings.TrimPrefix(s, "--"))
		switch name := f[0]; {
		case slices.Contains(profileDrop, name):
		case slices.Contains(profileKeep, name):
			remote = remote || name == "remote"
			out.WriteString(strings.Join(f, " ") + "\n")
		case name == "ca" || name == "cert" || name == "key" || name == "tls-auth" || name == "tls-crypt" || name == "pkcs12":
			return "", fmt.Errorf("the profile points at another file for %q; use a profile with everything inside", name)
		default:
			return "", fmt.Errorf("the profile uses %q, which is not accepted", name)
		}
	}
	if block != "" || !remote || !ca {
		return "", fmt.Errorf("this is not a complete profile: it needs a server (remote) and its certificate (ca)")
	}
	return out.String(), nil
}

func (c *Config) validateOpenVPNClients() error {
	if len(c.OpenVPNClients) > 10 {
		return fmt.Errorf("OpenVPN: at most 10 connections to other servers")
	}
	seen := map[string]bool{}
	for _, x := range c.OpenVPNClients {
		if !reIfaceID.MatchString(x.ID) || len(x.ID) > 11 || seen[x.ID] {
			return fmt.Errorf("OpenVPN: bad or repeated ID of a connection")
		}
		seen[x.ID] = true
		if strings.TrimSpace(x.Name) == "" || len(x.Name) > 64 || strings.ContainsAny(x.Name, "\r\n") {
			return fmt.Errorf("OpenVPN: every connection needs a name")
		}
		if len(x.User) > 200 || len(x.Password) > 1000 || strings.ContainsAny(x.User+x.Password, "\r\n") {
			return fmt.Errorf("OpenVPN of %s: the user name or password is not usable", x.Name)
		}
		if secret.Sealed(x.Profile) {
			continue
		}
		if len(x.Profile) > 64<<10 {
			return fmt.Errorf("OpenVPN of %s: the profile is too large", x.Name)
		}
		if _, err := CleanProfile(x.Profile); err != nil {
			return fmt.Errorf("OpenVPN of %s: %w", x.Name, err)
		}
	}
	return nil
}
