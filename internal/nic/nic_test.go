package nic

import (
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
)

type fake struct{ name, mac, extra string }

// tree builds a fake /sys/class/net plus matching `ip -j addr` output.
func tree(t *testing.T, cards []fake) (string, []byte) {
	root := t.TempDir()
	js := `[{"ifname":"lo","address":"00:00:00:00:00:00"}`
	os.MkdirAll(filepath.Join(root, "net/lo"), 0o755)
	os.WriteFile(filepath.Join(root, "net/lo/type"), []byte("772\n"), 0o644)
	for i, c := range cards {
		d := filepath.Join(root, "net", c.name)
		pci := filepath.Join(root, "pci", fmt.Sprintf("%02d", i))
		os.MkdirAll(d, 0o755)
		os.MkdirAll(pci, 0o755)
		os.Symlink(pci, filepath.Join(d, "device"))
		os.WriteFile(filepath.Join(d, "type"), []byte("1\n"), 0o644)
		os.WriteFile(filepath.Join(d, "carrier"), []byte("1\n"), 0o644)
		js += fmt.Sprintf(`,{"ifname":%q,"address":%q%s}`, c.name, c.mac, c.extra)
	}
	// A bridge has no device link and must be ignored.
	br := filepath.Join(root, "net/br0")
	os.MkdirAll(br, 0o755)
	os.WriteFile(filepath.Join(br, "type"), []byte("1\n"), 0o644)
	js += `,{"ifname":"br0","address":"02:00:00:00:00:99"}]`
	return filepath.Join(root, "net"), []byte(js)
}

const dhcpAddr = `,"addr_info":[{"family":"inet","local":"192.168.102.128","prefixlen":24,"scope":"global","dynamic":true}]`

func TestDetectAndAuto(t *testing.T) {
	sys, js := tree(t, []fake{{"ens33", "00:0C:29:00:00:01", ""}, {"ens37", "00:0c:29:00:00:02", dhcpAddr}, {"ens38", "00:0c:29:00:00:03", ""}})
	cards, err := parse(sys, js, []byte(`[{"dst":"default","gateway":"192.168.102.2","dev":"ens37","metric":100}]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 3 || cards[0].MAC != "00:0c:29:00:00:01" {
		t.Fatalf("%+v", cards)
	}
	if _, err := Usable(cards); err != nil {
		t.Fatal(err)
	}
	wan, lan, _ := Auto(cards)
	if cards[wan].Name != "ens37" || cards[lan].Name != "ens33" || !cards[wan].Dynamic {
		t.Errorf("wan=%s lan=%s", cards[wan].Name, cards[lan].Name)
	}
	if i, err := Find(cards, "00:0C:29:00:00:03"); err != nil || i != 2 {
		t.Error("find by MAC", i, err)
	}
}

func TestMinimumTwoCards(t *testing.T) {
	sys, js := tree(t, []fake{{"ens33", "00:0c:29:00:00:01", dhcpAddr}})
	cards, _ := parse(sys, js, nil)
	if _, err := Usable(cards); err == nil {
		t.Error("one card accepted")
	}
	sys, js = tree(t, []fake{{"a0", "00:0c:29:00:00:01", ""}, {"a1", "00:0c:29:00:00:01", ""}})
	cards, _ = parse(sys, js, nil)
	if _, err := Usable(cards); err == nil {
		t.Error("duplicate MACs accepted")
	}
}

func TestFreeLAN(t *testing.T) {
	if a := FreeLAN(netip.MustParsePrefix("192.168.1.50/24")); a != "192.168.10.1/24" {
		t.Error(a)
	}
	if a := FreeLAN(netip.MustParsePrefix("192.168.0.9/16")); a != "10.99.0.1/24" {
		t.Error(a)
	}
}

func TestMarkSSH(t *testing.T) {
	c := []Card{{Name: "a", Addr: netip.MustParsePrefix("192.168.102.128/24")}, {Name: "b", Addr: netip.MustParsePrefix("172.19.124.96/20")}}
	markSSH(c, "0      0      [::ffff:192.168.102.128]:22   [::ffff:192.168.102.1]:50000\n")
	if !c[0].SSH || c[1].SSH {
		t.Errorf("%+v", c)
	}
	c[0].SSH = false
	markSSH(c, "0 0 172.19.124.96:22 172.19.112.1:50000\n")
	if c[0].SSH || !c[1].SSH {
		t.Errorf("%+v", c)
	}
}
