package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/password"
)

const (
	ovpnTries = 10
	ovpnWait  = 10 * time.Minute
)

// ovpnAuth is what OpenVPN runs when somebody connects: exit status 0 lets
// them in. list holds the password hashes by certificate name, given is the
// file OpenVPN wrote with what was typed. Only those in list need a password.
func ovpnAuth(list, given, cn, counters string) error {
	b, err := os.ReadFile(list)
	if err != nil {
		return err
	}
	hash := ""
	for _, l := range strings.Split(string(b), "\n") {
		if name, h, ok := strings.Cut(l, "\t"); ok && name == cn {
			hash = h
		}
	}
	if hash == "" {
		return nil
	}
	typed, err := os.ReadFile(given)
	if err != nil {
		return err
	}
	lines := strings.Split(string(typed), "\n")
	if len(lines) < 2 || lines[1] == "" {
		return fmt.Errorf("%s: no password was given; download the file again", cn)
	}
	// Somebody who holds the file does not get to guess without end.
	count := filepath.Join(counters, fmt.Sprintf("fail-%x", sha256.Sum256([]byte(cn)))[:21])
	n := 0
	if f, err := os.Stat(count); err == nil && time.Since(f.ModTime()) < ovpnWait {
		c, _ := os.ReadFile(count)
		n, _ = strconv.Atoi(string(c))
	}
	if n >= ovpnTries {
		return fmt.Errorf("%s: too many wrong passwords, try again later", cn)
	}
	if !password.Matches(hash, lines[1]) {
		os.WriteFile(count, []byte(strconv.Itoa(n+1)), 0o600)
		return fmt.Errorf("%s: wrong password", cn)
	}
	os.Remove(count)
	return nil
}

func ovpnAuthCommand(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: aisense ovpn-auth LIST GIVEN")
	}
	return ovpnAuth(args[0], args[1], os.Getenv("common_name"), filepath.Dir(compile.OpenVPNStatus))
}
