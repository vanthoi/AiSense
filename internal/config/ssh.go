package config

import (
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/ssh"
)

// SSH is the remote command line of this machine. A nil *SSH leaves the
// settings of Ubuntu alone, which is how every installation starts.
type SSH struct {
	Enabled  bool     `json:"enabled"`
	Port     int      `json:"port,omitempty"` // 0 is 22
	Password bool     `json:"password,omitempty"`
	Keys     []SSHKey `json:"keys,omitempty"`
	// Only refuses every key that is not in Keys. It is set once the keys found
	// in home directories have been taken into the list.
	Only bool `json:"only,omitempty"`
}

// SSHKey lets its owner sign in to an account of Ubuntu.
type SSHKey struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Account string `json:"account"`
	Key     string `json:"key"` // "ssh-ed25519 AAAA..."
}

// SSHPort is the port to open for administration, 0 when SSH is off.
func (c *Config) SSHPort() int {
	switch {
	case c.SSH == nil:
		return 22
	case !c.SSH.Enabled:
		return 0
	case c.SSH.Port == 0:
		return 22
	}
	return c.SSH.Port
}

var reAccount = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// ParseSSHKey reads one public key and returns it without its comment. Options
// in front, such as command="...", are refused: they can run programs.
func ParseSSHKey(s string) (string, error) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "PRIVATE KEY") {
		return "", errors.New("this is the private key. Keep it to yourself and paste the public one, from the file that ends in .pub")
	}
	if strings.ContainsAny(s, "\r\n") {
		return "", errors.New("paste one public key, on a single line")
	}
	k, _, options, _, err := ssh.ParseAuthorizedKey([]byte(s))
	if err != nil {
		return "", errors.New("this is not an SSH public key. It starts with ssh-ed25519, ecdsa- or ssh-rsa")
	}
	if len(options) > 0 {
		return "", errors.New("the key has options in front of it, which are not allowed here. Paste it from ssh-ed25519, ecdsa- or ssh-rsa on")
	}
	switch k.Type() {
	case ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256, ssh.KeyAlgoECDSA384, ssh.KeyAlgoECDSA521, ssh.KeyAlgoSKED25519, ssh.KeyAlgoSKECDSA256:
	case ssh.KeyAlgoRSA:
		if p, ok := k.(ssh.CryptoPublicKey); ok {
			if r, ok := p.CryptoPublicKey().(*rsa.PublicKey); ok && r.N.BitLen() < 2048 {
				return "", fmt.Errorf("this RSA key has only %d bits and can be broken. Use at least 2048, or better an ssh-ed25519 key", r.N.BitLen())
			}
		}
	default:
		return "", fmt.Errorf("keys of the type %s are not safe any more. Use an ssh-ed25519 key", k.Type())
	}
	return k.Type() + " " + base64.StdEncoding.EncodeToString(k.Marshal()), nil
}

func (c *Config) validateSSH() error {
	s := c.SSH
	if s == nil {
		return nil
	}
	if s.Port < 0 || s.Port > 65535 {
		return fmt.Errorf("invalid SSH port %d", s.Port)
	}
	if p := c.SSHPort(); p == c.Web.Port || p == 53 {
		return fmt.Errorf("port %d is already used by AiSense, choose another one for SSH", p)
	}
	ids, keys := map[string]bool{}, map[string]string{}
	for i := range s.Keys {
		k := &s.Keys[i]
		if !reID.MatchString(k.ID) || ids[k.ID] {
			return fmt.Errorf("invalid or repeated ID %q", k.ID)
		}
		ids[k.ID] = true
		if k.Name = strings.TrimSpace(k.Name); k.Name == "" || len(k.Name) > 60 || strings.ContainsFunc(k.Name, func(r rune) bool { return r < ' ' || r == 127 }) {
			return errors.New("a key needs a name of at most 60 characters, such as the computer it is on")
		}
		if !reAccount.MatchString(k.Account) || k.Account == "root" {
			return fmt.Errorf("key %s: %q is not an account that can use SSH", k.Name, k.Account)
		}
		n, err := ParseSSHKey(k.Key)
		if err != nil {
			return fmt.Errorf("key %s: %w", k.Name, err)
		}
		k.Key = n
		if o := keys[k.Account+" "+n]; o != "" {
			return fmt.Errorf("%s and %s are the same key", o, k.Name)
		}
		keys[k.Account+" "+n] = k.Name
	}
	return nil
}
