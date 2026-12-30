package config

import (
	"strings"
	"testing"
)

func TestCleanProfile(t *testing.T) {
	good := "client\r\ndev tun\nremote vpn.example.com 1194\nredirect-gateway def1\nsetenv opt x\n# note\n<ca>\nAAA\n</ca>\n"
	p, err := CleanProfile(good)
	if err != nil || p != "remote vpn.example.com 1194\n<ca>\nAAA\n</ca>\n" {
		t.Fatal(err, p)
	}
	for _, bad := range []string{"script-security 2\n" + good, good + "up /bin/sh\n", good + "plugin x.so\n", good + "--management 0.0.0.0 1\n",
		good + "log /etc/passwd\n", good + "<connection>\n</connection>\n", "remote x\nca ca.crt\n", "remote x\n", "<ca>\nA\n", good + "<key>\n<up>\n</key>\n"} {
		if _, err := CleanProfile(bad); err == nil {
			t.Error("accepted", strings.TrimPrefix(bad, good))
		}
	}
}
