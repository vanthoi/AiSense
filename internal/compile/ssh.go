package compile

import (
	"fmt"
	"strings"

	"aisense/internal/config"
)

// SSHKeys is where sshd finds the keys of an account, below its own directory.
// Not in the home directory: AiSense has no access to those.
const SSHKeys = "aisense"

// SSHD renders the settings of the SSH server, or "" when AiSense leaves them
// alone. sshd takes the first value it reads, so the file must sort before
// 50-cloud-init.conf, which allows passwords.
func SSHD(c *config.Config) string {
	s := c.SSH
	if s == nil {
		return ""
	}
	yes := map[bool]string{true: "yes", false: "no"}
	port := s.Port
	if port == 0 {
		port = 22
	}
	// The first value the server reads wins, and this file is read first.
	files := ".ssh/authorized_keys .ssh/authorized_keys2 /etc/ssh/" + SSHKeys + "/%u"
	if s.Only {
		files = "/etc/ssh/" + SSHKeys + "/%u\nAuthorizedKeysCommand none\nTrustedUserCAKeys none"
	}
	return fmt.Sprintf(`# Written by AiSense (System, General settings, SSH). Changes here are lost.
Port %d
PubkeyAuthentication yes
PasswordAuthentication %s
KbdInteractiveAuthentication no
PermitRootLogin no
AuthorizedKeysFile %s
`, port, yes[s.Password && s.Enabled], files)
}

// AuthorizedKeys renders the key file of every account that has keys.
func AuthorizedKeys(c *config.Config) map[string]string {
	out := map[string]string{}
	if c.SSH == nil {
		return out
	}
	for _, k := range c.SSH.Keys {
		// The name only helps a person who reads the file; it holds no line break.
		out[k.Account] += k.Key + " " + strings.TrimSpace(k.Name) + "\n"
	}
	return out
}

// adminPorts is the set of ports for administration.
func adminPorts(c *config.Config) string {
	if p := c.SSHPort(); p != 0 {
		return fmt.Sprintf("{ %d, %d }", p, c.Web.Port)
	}
	return fmt.Sprintf("{ %d }", c.Web.Port)
}
