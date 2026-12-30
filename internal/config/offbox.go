package config

import (
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"aisense/internal/secret"
)

// Offbox sends encrypted backups to a machine of the admin's own, so a dead
// disk does not take the settings with it.
type Offbox struct {
	Enabled bool   `json:"enabled,omitempty"`
	Kind    string `json:"kind,omitempty"`    // sftp | webdav | ftp | smb | cloud | email
	Address string `json:"address,omitempty"` // host or host:port; webdav: https address of the folder
	Cloud   string `json:"cloud,omitempty"`   // a section of an rclone configuration
	Plain   bool   `json:"plain,omitempty"`   // ftp without encryption
	User    string `json:"user,omitempty"`
	Path    string `json:"path,omitempty"`     // sftp: folder on that machine, the home folder when empty
	Passwd  string `json:"password,omitempty"` // webdav; sftp signs in with a key
	Encrypt string `json:"encrypt,omitempty"`  // every file is encrypted with it
	Daily   bool   `json:"daily,omitempty"`    // once a day, not after each change
	Keep    int    `json:"keep,omitempty"`
	OwnCert bool   `json:"own_cert,omitempty"` // webdav: accept the server's own certificate, the one seen first
}

const offboxPurpose = "offbox-backup"

var (
	offHost    = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,252})$`)
	reSFTPUser = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._\\-]{0,63}$`)
	// Goes into a line of commands for sftp: nothing that could end it.
	reSFTPPath = regexp.MustCompile(`^[\p{L}\p{N} ._/~-]{0,200}$`)
)

// HostPort splits the address of an SFTP destination.
func (o Offbox) HostPort() (string, int) {
	if h, p, err := net.SplitHostPort(o.Address); err == nil {
		n, _ := strconv.Atoi(p)
		return h, n
	}
	return strings.Trim(o.Address, "[]"), 22
}

// Kept is how many files stay at the destination.
func (o Offbox) Kept() int {
	if o.Keep == 0 {
		return 30
	}
	return o.Keep
}

func (o Offbox) validate() error {
	if !o.Enabled {
		return nil
	}
	switch o.Kind {
	case "sftp":
		host, port := o.HostPort()
		if !offHost.MatchString(host) && net.ParseIP(host) == nil || port < 1 || port > 65535 {
			return errors.New("backup elsewhere: enter a host name or address, with :port when it is not 22")
		}
		if !reSFTPUser.MatchString(o.User) {
			return errors.New("backup elsewhere: enter the user name of that machine")
		}
		if !reSFTPPath.MatchString(o.Path) || strings.HasPrefix(o.Path, "-") {
			return errors.New("backup elsewhere: the folder may hold letters, numbers, spaces and . _ / ~ -")
		}
	case "webdav":
		u, err := url.Parse(o.Address)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" {
			return errors.New("backup elsewhere: enter the https address of the folder")
		}
	case "ftp", "smb":
		host, port := o.HostPort()
		if !offHost.MatchString(host) && net.ParseIP(host) == nil || port < 1 || port > 65535 {
			return errors.New("backup elsewhere: enter a host name or address")
		}
		if o.User == "" || strings.ContainsAny(o.User+o.Address, "\r\n") || len(o.User) > 100 {
			return errors.New("backup elsewhere: enter the user name of that machine")
		}
		if !reSFTPPath.MatchString(o.Path) || strings.HasPrefix(o.Path, "-") || o.Kind == "smb" && strings.Trim(o.Path, "/") == "" {
			return errors.New("backup elsewhere: enter the shared folder, as share or share/folder")
		}
	case "email": // the address the file goes to; empty: those of the notifications
		if a, err := mail.ParseAddress(o.Address); o.Address != "" && (err != nil || a.Address != o.Address) {
			return errors.New("backup elsewhere: enter an address like name@example.com, or leave it empty")
		}
	case "cloud":
		if !secret.Sealed(o.Cloud) {
			if _, err := ParseRclone(o.Cloud); err != nil {
				return fmt.Errorf("backup elsewhere: %w", err)
			}
		}
		if !reSFTPPath.MatchString(o.Path) {
			return errors.New("backup elsewhere: the folder may hold letters, numbers, spaces and . _ / ~ -")
		}
	default:
		return errors.New("backup elsewhere: choose where the copies go")
	}
	if !secret.Sealed(o.Encrypt) && len(o.Encrypt) < 8 {
		return errors.New("backup elsewhere: the password that encrypts the files needs at least 8 characters")
	}
	if o.Keep < 0 || o.Keep > 500 {
		return errors.New("backup elsewhere: keep between 1 and 500 files")
	}
	return nil
}

func (o *Offbox) secrets() []*string { return []*string{&o.Passwd, &o.Encrypt, &o.Cloud} }

// OffboxSecrets names the saved secrets, for the page.
func (c *Config) OffboxSecrets() (l []string) {
	if c.Offbox.Passwd != "" {
		l = append(l, "offbox:password")
	}
	if c.Offbox.Encrypt != "" {
		l = append(l, "offbox:encrypt")
	}
	if c.Offbox.Cloud != "" {
		l = append(l, "offbox:cloud")
	}
	return l
}

// KeepOffboxSecrets takes over secrets left blank. The sign-in password of one
// server is not sent to another.
func (c *Config) KeepOffboxSecrets(old *Config) {
	n, o := &c.Offbox, old.Offbox
	if n.Passwd == "" && n.Kind == o.Kind && n.Address == o.Address && n.User == o.User {
		n.Passwd = o.Passwd
	}
	if n.Cloud == "" && n.Kind == o.Kind {
		n.Cloud = o.Cloud
	}
	if n.Encrypt == "" {
		n.Encrypt = o.Encrypt
	}
}

// HideOffboxSecrets blanks them before the settings go to the page.
func (c *Config) HideOffboxSecrets() {
	c.Offbox.Passwd, c.Offbox.Encrypt, c.Offbox.Cloud = "", "", ""
}
