// Package wg sets up WireGuard, which is part of the Linux kernel, over
// netlink. The keys go straight from memory into the kernel and never through a
// file, and a device can be added without disturbing those that are connected.
package wg

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

const keySize = 32

type Device struct {
	Name       string
	PrivateKey string // keys are base64, as in WireGuard's own files
	Port       int
	Address    netip.Prefix
	Address6   netip.Prefix // none when zero
	MTU        int
	Peers      []Peer
	Routes     []netip.Prefix // sent through the device
	Source     netip.Addr     // of what this machine itself sends there
}

type Peer struct {
	PublicKey, SharedKey string
	Nets                 []netip.Prefix // the only source addresses accepted from it
	Host                 string         // where to connect to; empty: it connects to us
	Port                 int
}

type Status struct {
	Endpoint  string    // where it was last seen
	Handshake time.Time // zero: never connected. Repeated every 2 minutes while in use
	Received  uint64
	Sent      uint64

	ips []netip.Prefix
}

func NewPrivateKey() string {
	b := make([]byte, keySize)
	rand.Read(b)
	// The form the kernel stores, so that setting it again changes nothing.
	b[0] &= 248
	b[31] = b[31]&127 | 64
	return base64.StdEncoding.EncodeToString(b)
}

func NewSharedKey() string {
	b := make([]byte, keySize)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

func ValidKey(s string) bool { _, err := decode(s); return err == nil }

func decode(s string) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != keySize {
		return nil, errors.New("invalid WireGuard key")
	}
	return b, nil
}

func PublicKey(private string) (string, error) {
	b, err := decode(private)
	if err != nil {
		return "", err
	}
	k, err := ecdh.X25519().NewPrivateKey(b)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(k.PublicKey().Bytes()), nil
}

func ip(args ...string) error {
	if out, err := exec.Command("ip", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("ip %s: %v %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func exists(name string) bool {
	_, err := net.InterfaceByName(name)
	return err == nil
}

// Remove deletes the device if it exists and is a WireGuard one.
func Remove(name string) error {
	if !exists(name) {
		return nil
	}
	return ip("link", "del", "dev", name, "type", "wireguard")
}

// Apply makes the kernel match d. What is right already is left alone, so open
// connections survive and it can be called at any time.
func Apply(d *Device) error {
	if !exists(d.Name) {
		if err := ip("link", "add", "dev", d.Name, "type", "wireguard"); err != nil {
			return err
		}
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.close()
	have, err := c.peers(d.Name)
	if err != nil {
		return err
	}
	if err := c.configure(d, have); err != nil {
		return err
	}
	i, err := net.InterfaceByName(d.Name)
	if err != nil {
		return err
	}
	addrs, err := i.Addrs()
	if err != nil {
		return err
	}
	want := []string{d.Address.String()}
	if d.Address6.IsValid() {
		want = append(want, d.Address6.String())
	}
	var has []string
	for _, a := range addrs {
		has = append(has, a.String())
	}
	slices.Sort(want)
	slices.Sort(has)
	if !slices.Equal(want, has) {
		if err := ip("addr", "flush", "dev", d.Name); err != nil {
			return err
		}
		for _, a := range want {
			args := []string{"addr", "add", a, "dev", d.Name}
			if strings.Contains(a, ":") {
				args = append(args, "nodad")
			}
			if err := ip(args...); err != nil {
				return err
			}
		}
	}
	if i.MTU != d.MTU {
		if err := ip("link", "set", "dev", d.Name, "mtu", strconv.Itoa(d.MTU)); err != nil {
			return err
		}
	}
	if i.Flags&net.FlagUp == 0 {
		if err := ip("link", "set", "dev", d.Name, "up"); err != nil {
			return err
		}
	}
	if err := routes(d); err != nil {
		return err
	}
	return c.locate(d, have)
}

// Peers reads the state of every peer, by public key.
func Peers(name string) (map[string]Status, error) {
	c, err := dial()
	if err != nil {
		return nil, err
	}
	defer c.close()
	return c.peers(name)
}
