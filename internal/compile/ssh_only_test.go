package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestSSHOnlyListedKeys(t *testing.T) {
	c := &config.Config{SSH: &config.SSH{Enabled: true}}
	if s := SSHD(c); !strings.Contains(s, "AuthorizedKeysFile .ssh/authorized_keys ") {
		t.Error(s)
	}
	c.SSH.Only = true
	if s := SSHD(c); strings.Contains(s, ".ssh/") || !strings.Contains(s, "AuthorizedKeysCommand none\n") {
		t.Error(s)
	}
}
