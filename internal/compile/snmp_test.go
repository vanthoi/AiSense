package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestSNMP(t *testing.T) {
	c := &config.Config{Hostname: "fw"}
	if SNMPConf(c) != "" {
		t.Error("off")
	}
	c.SNMP = config.SNMP{Enabled: true, User: "mon", Password: "auth pass 1", Privacy: "priv pass 2", Community: "left-over"}
	s := SNMPConf(c)
	if !strings.Contains(s, `createUser mon SHA-256 "auth pass 1" AES "priv pass 2"`) || !strings.Contains(s, "rouser mon priv") || strings.Contains(s, "community") {
		t.Error(s)
	}
	c.SNMP.Version = "2c"
	if s = SNMPConf(c); !strings.Contains(s, "rocommunity left-over\n") || strings.Contains(s, "createUser") {
		t.Error(s)
	}
}
