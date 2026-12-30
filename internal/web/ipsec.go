package web

import (
	"aisense/internal/compile"
	"aisense/internal/sysinfo"
	"context"
	"errors"
	"net/http"
	"net/netip"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type ipsecSA struct {
	Name     string `json:"name"` // of the connection: t-ID or mobile
	State    string `json:"state"`
	Remote   string `json:"remote"`
	User     string `json:"user,omitempty"`
	Children int    `json:"children"` // networks that are joined now
	In       uint64 `json:"in"`
	Out      uint64 `json:"out"`
	Seconds  int    `json:"seconds"`
}

// parseSAs reads "swanctl --list-sas --raw": nested "name {key=value ...}".
func parseSAs(text string) []ipsecSA {
	out := []ipsecSA{}
	var path []string
	var sa *ipsecSA
	child := map[string]string{}
	text = strings.NewReplacer("{", " { ", "}", " } ").Replace(text)
	last := ""
	for _, f := range strings.Fields(text) {
		switch {
		case f == "{":
			path = append(path, last)
			if len(path) == 2 && path[0] == "event" { // list-sa event { NAME {
				out = append(out, ipsecSA{Name: path[1]})
				sa = &out[len(out)-1]
			}
			if len(path) == 4 && path[2] == "child-sas" {
				child = map[string]string{}
			}
		case f == "}":
			if len(path) == 4 && path[2] == "child-sas" && sa != nil && child["state"] == "INSTALLED" {
				sa.Children++
				in, _ := strconv.ParseUint(child["bytes-in"], 10, 64)
				o, _ := strconv.ParseUint(child["bytes-out"], 10, 64)
				sa.In, sa.Out = sa.In+in, sa.Out+o
			}
			if len(path) > 0 {
				path = path[:len(path)-1]
			}
		default:
			k, v, ok := strings.Cut(f, "=")
			if !ok {
				last = f
				continue
			}
			if len(path) == 4 {
				child[k] = v
				continue
			}
			if len(path) != 2 || sa == nil {
				continue
			}
			switch k {
			case "state":
				sa.State = v
			case "remote-host":
				sa.Remote = v
			case "remote-eap-id":
				sa.User = v
			case "established":
				sa.Seconds, _ = strconv.Atoi(v)
			}
		}
	}
	return out
}

func maskedPrefix(s string) (string, error) {
	p, err := netip.ParsePrefix(s)
	if err != nil {
		return "", err
	}
	return p.Masked().String(), nil
}

func (s *Server) ipsecState(r *http.Request) (any, error) {
	_, missing := lookProgram("swanctl")
	on := exec.Command("systemctl", "is-active", "--quiet", "aisense-ipsec").Run() == nil
	sas := []ipsecSA{}
	if on {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if b, err := exec.CommandContext(ctx, "swanctl", "--list-sas", "--raw").Output(); err == nil {
			sas = parseSAs(string(b))
		}
	}
	return map[string]any{"installed": missing == nil, "running": on, "sas": sas}, nil
}

// ipsecClient is what a phone or computer needs to connect: the certificate of
// the authority, and for Windows a script that sets the connection up.
func (s *Server) ipsecClient(*http.Request) (any, error) {
	c := s.Eng.Draft()
	m := c.IPsec.Mobile
	if m.Host == "" {
		m.Host = compile.PublicHost(c, sysinfo.Prefixes, false)
	}
	if !m.Enabled || c.IPsec.CA == "" {
		return nil, errors.New("turn mobile clients on and save first")
	}
	name := c.Hostname + " VPN"
	lines := []string{
		"# " + name + ": run this file in PowerShell as administrator, in the folder that holds aisense-ca.crt.",
		"$ErrorActionPreference = 'Stop'",
		"Import-Certificate -FilePath \"$PSScriptRoot\\aisense-ca.crt\" -CertStoreLocation Cert:\\LocalMachine\\Root | Out-Null",
		"Add-VpnConnection -AllUserConnection -Name '" + name + "' -ServerAddress '" + m.Host + "' -TunnelType Ikev2 -AuthenticationMethod Eap -EncryptionLevel Required -RememberCredential -Force",
	}
	// Windows is told to use what the server was set to.
	cipher, auth, integrity, group := "AES256", "SHA256128", "SHA256", "Group14"
	switch m.Enc {
	case "aes128":
		cipher = "AES128"
	case "aes256gcm16":
		cipher, auth = "GCMAES256", "GCMAES256"
	case "aes128gcm16":
		cipher, auth = "GCMAES128", "GCMAES128"
	}
	if m.Hash == "sha384" { // of the key exchange
		integrity = "SHA384"
	}
	if m.DH == "ecp256" || m.DH == "ecp384" {
		group = strings.ToUpper(m.DH)
	}
	lines = append(lines, "Set-VpnConnectionIPsecConfiguration -AllUserConnection -ConnectionName '"+name+"' -AuthenticationTransformConstants "+auth+" -CipherTransformConstants "+cipher+" -EncryptionMethod "+cipher+" -IntegrityCheckMethod "+integrity+" -DHGroup "+group+" -PfsGroup None -Force")
	if m.Access != "all" {
		lines = append(lines, "Set-VpnConnection -AllUserConnection -Name '"+name+"' -SplitTunneling $true")
		for _, i := range c.Interfaces {
			if i.Type == "lan" && !i.Disabled && i.Address != "" {
				if p, err := maskedPrefix(i.Address); err == nil {
					lines = append(lines, "Add-VpnConnectionRoute -AllUserConnection -ConnectionName '"+name+"' -DestinationPrefix "+p)
				}
			}
		}
	}
	lines = append(lines, "Write-Host 'Done. Connect from Windows network settings.'")
	return map[string]string{"ca": c.IPsec.CA, "windows": strings.Join(lines, "\r\n") + "\r\n"}, nil
}
