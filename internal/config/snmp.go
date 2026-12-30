package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"aisense/internal/secret"
)

// SNMP lets monitoring software read the state of this machine, with snmpd.
// It only reads: nothing can be changed through it.
type SNMP struct {
	Enabled bool   `json:"enabled,omitempty"`
	Version string `json:"version,omitempty"` // "" is version 3 | "2c"
	// Version 3: the account, its password, and the one that encrypts.
	User     string `json:"user,omitempty"`
	Password string `json:"password,omitempty"`
	Privacy  string `json:"privacy,omitempty"`
	// Version 2c: the word monitoring software has to know. Sent unencrypted.
	Community  string   `json:"community,omitempty"`
	Location   string   `json:"location,omitempty"`
	Contact    string   `json:"contact,omitempty"`
	Interfaces []string `json:"interfaces,omitempty"` // where it answers, never a WAN
}

var (
	reSNMPUser = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)
	// Printable, and nothing that could end a quoted word of snmpd.conf.
	reSNMPSecret    = regexp.MustCompile(`^[ !#-\[\]-~]{8,64}$`)
	reSNMPCommunity = regexp.MustCompile(`^[!$-&(-\[\]-~]{1,32}$`)
)

func (c *Config) validateSNMP() error {
	m := c.SNMP
	for _, x := range []string{m.Location, m.Contact} {
		if len(x) > 120 || strings.ContainsFunc(x, func(r rune) bool { return r < ' ' || r == 0x7f }) || strings.HasSuffix(x, `\`) {
			return errors.New("SNMP: the location and the contact are one short line each")
		}
	}
	if !m.Enabled {
		return nil
	}
	switch m.Version {
	case "":
		if !reSNMPUser.MatchString(m.User) {
			return errors.New("SNMP: enter a user name of letters, digits, dots and dashes")
		}
		for _, p := range []string{m.Password, m.Privacy} {
			if !reSNMPSecret.MatchString(p) && !secret.Sealed(p) {
				return errors.New("SNMP: both passwords need 8 to 64 letters, digits or signs, without quotes and backslashes")
			}
		}
	case "2c":
		if !secret.Sealed(m.Community) {
			if !reSNMPCommunity.MatchString(m.Community) {
				return errors.New("SNMP: enter a community of up to 32 characters, without spaces, quotes and #")
			}
			if m.Community == "public" || m.Community == "private" {
				return fmt.Errorf("SNMP: everyone tries %q, choose another community", m.Community)
			}
		}
	default:
		return fmt.Errorf("SNMP: there is no version %q", m.Version)
	}
	if len(m.Interfaces) == 0 {
		return errors.New("SNMP: choose at least one network the monitoring software is in")
	}
	for _, id := range m.Interfaces {
		if n := c.Iface(id); n == nil || n.Disabled || n.Type == "wan" {
			return errors.New("SNMP: choose local interfaces that are switched on")
		}
	}
	if slices.Contains(m.Interfaces, "") {
		return errors.New("SNMP: choose local interfaces that are switched on")
	}
	return nil
}

const snmpPurpose = "snmp"

func (m *SNMP) secrets() []*string { return []*string{&m.Password, &m.Privacy, &m.Community} }

// HideSecrets blanks what the pages only show as dots.
func (m *SNMP) HideSecrets() { m.Password, m.Privacy, m.Community = "", "", "" }

// KeepSecrets takes over from old what was left blank.
func (m *SNMP) KeepSecrets(old *SNMP) {
	kept := old.secrets()
	for i, k := range m.secrets() {
		if *k == "" {
			*k = *kept[i]
		}
	}
}
