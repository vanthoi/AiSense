package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestPortsThatCarryVLANs(t *testing.T) {
	d := t.TempDir()
	defer func(was string) { sysNet = was }(sysNet)
	sysNet = d
	os.MkdirAll(filepath.Join(d, "port1", "upper_wan0"), 0o755)
	os.MkdirAll(filepath.Join(d, "wan0"), 0o755)
	os.WriteFile(filepath.Join(d, "wan0", "uevent"), []byte("DEVTYPE=vlan\n"), 0o600)
	os.MkdirAll(filepath.Join(d, "lan0", "upper_br0"), 0o755)
	c := &config.Config{Interfaces: []config.Interface{{Device: "port1"}, {Device: "lan0"}, {Device: "wan0"}}}
	if got := carriers(c); len(got) != 1 || got[0] != "port1" {
		t.Fatal(got)
	}
	if s := countScript([]string{"port1"}); !strings.Contains(s, `iifname "port1" counter name "rx_port1"`) || strings.Contains(s, "delete table") {
		t.Error(s)
	}
	m := parseOwn([]byte(`{"nftables":[{"counter":{"name":"rx_port1","packets":2,"bytes":168}},{"counter":{"name":"tx_port1","packets":1,"bytes":84}}]}`), []string{"port1"})
	if o := m["port1"]; o.RxBytes != 168 || o.RxPackets != 2 || o.TxBytes != 84 {
		t.Error(m)
	}
}
