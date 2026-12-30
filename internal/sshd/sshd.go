// Package sshd looks at the SSH server of Ubuntu.
package sshd

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"aisense/internal/trace"
)

// Account can sign in by SSH.
type Account struct {
	Name string `json:"name"`
	Home string `json:"-"`
	Keys int    `json:"keys"` // set up outside AiSense, in the home directory
	// Found lists those keys, so that none of them stays unseen.
	Found []Found `json:"found"`
}

// Found is one line of an authorized_keys file in a home directory.
type Found struct {
	Key         string `json:"key"` // "ssh-ed25519 AAAA...", empty when the line cannot be read
	Name        string `json:"name"`
	Fingerprint string `json:"fingerprint"`
	// Options is set for a line that starts with options such as command=.
	Options bool `json:"options"`
}

// State is what the SSH server really does now.
type State struct {
	Installed bool      `json:"installed"`
	Running   bool      `json:"running"`
	Port      int       `json:"port"`
	Password  bool      `json:"password"`
	Accounts  []Account `json:"accounts"`
}

// accounts reads /etc/passwd: people, not services.
func accounts(passwd string) []Account {
	l := []Account{}
	for _, s := range strings.Split(passwd, "\n") {
		f := strings.Split(s, ":")
		if len(f) != 7 {
			continue
		}
		uid, err := strconv.Atoi(f[2])
		if err != nil || uid < 1000 || uid >= 60000 || strings.HasSuffix(f[6], "/nologin") || strings.HasSuffix(f[6], "/false") || !strings.HasPrefix(f[5], "/") {
			continue
		}
		l = append(l, Account{Name: f[0], Home: f[5]})
	}
	return l
}

// Outside the sandbox of AiSense, which cannot see home directories. Prints
// settings and the public keys, which are no secret.
const look = `mkdir -p /run/sshd
/usr/sbin/sshd -T 2>/dev/null | grep -E '^(port|passwordauthentication) '
systemctl is-active -q ssh.socket || systemctl is-active -q ssh.service && echo running
n=0; for h; do cat "$h/.ssh/authorized_keys" "$h/.ssh/authorized_keys2" 2>/dev/null | awk -v n=$n '!/^[ \t]*(#|\r?$)/ { print "key " n " " $0 }'; n=$((n+1)); done
true`

// Read asks the system.
func Read() State {
	b, _ := os.ReadFile("/etc/passwd")
	s := State{Accounts: accounts(string(b))}
	if _, err := os.Stat("/usr/sbin/sshd"); err != nil {
		return s
	}
	s.Installed = true
	args := []string{"--quiet", "--wait", "--collect", "--pipe", "--expand-environment=no", "/bin/sh", "-c", look, "sh"}
	for _, a := range s.Accounts {
		args = append(args, a.Home)
	}
	ctx, end := context.WithTimeout(context.Background(), 15*time.Second)
	defer end()
	out, err := exec.CommandContext(ctx, "systemd-run", args...).Output()
	if err != nil {
		trace.Errorf("looking at the SSH server: %v", err)
	}
	s.parse(string(out))
	return s
}

func (s *State) parse(out string) {
	for _, l := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(l, " ")
		switch k {
		case "port":
			if s.Port == 0 {
				s.Port, _ = strconv.Atoi(v)
			}
		case "passwordauthentication":
			s.Password = v == "yes"
		case "running":
			s.Running = true
		case "key":
			i, line, _ := strings.Cut(v, " ")
			if n, err := strconv.Atoi(i); err == nil && n >= 0 && n < len(s.Accounts) {
				// The same key on two lines is one key.
				same := func(k Found) func(Found) bool {
					return func(o Found) bool { return o.Key == k.Key && o.Options == k.Options }
				}
				if k, ok := found(line); ok && !slices.ContainsFunc(s.Accounts[n].Found, same(k)) {
					s.Accounts[n].Found = append(s.Accounts[n].Found, k)
					s.Accounts[n].Keys++
				}
			}
		}
	}
}

// found reads one line; ok is false for a line the server does not take as a key.
func found(line string) (Found, bool) {
	k, comment, options, _, err := ssh.ParseAuthorizedKey([]byte(line))
	if err != nil {
		return Found{}, false
	}
	return Found{Key: k.Type() + " " + base64.StdEncoding.EncodeToString(k.Marshal()), Name: comment,
		Fingerprint: ssh.FingerprintSHA256(k), Options: len(options) > 0}, true
}

// Usable counts the keys somebody can sign in with; own are the accounts the
// keys kept by AiSense are for.
// With only set, the keys in home directories are not accepted and do not count.
func (s State) Usable(own []string, only bool) (n int) {
	for _, a := range s.Accounts {
		if !only {
			n += a.Keys
		}
		if slices.Contains(own, a.Name) {
			n++
		}
	}
	return n
}

// Takes the lines with the key out of the files; written in place, so that
// owner and rights stay as they are.
const drop = `for f in "$2/.ssh/authorized_keys" "$2/.ssh/authorized_keys2"; do
[ -f "$f" ] || continue; rest=$(grep -vF -- "$1" "$f"); [ $? -le 1 ] || exit 1
if [ -n "$rest" ]; then printf '%s\n' "$rest" >"$f"; else : >"$f"; fi || exit 1; done`

// Remove takes a key, "ssh-ed25519 AAAA...", out of the account's files. It
// runs as that account: a link planted in its home reaches no further.
func Remove(account, key string) error {
	b, _ := os.ReadFile("/etc/passwd")
	for _, a := range accounts(string(b)) {
		_, blob, ok := strings.Cut(key, " ")
		if a.Name != account || !ok || blob == "" {
			continue
		}
		ctx, end := context.WithTimeout(context.Background(), 15*time.Second)
		defer end()
		return exec.CommandContext(ctx, "systemd-run", "--quiet", "--wait", "--collect", "--pipe", "--expand-environment=no", "--uid="+a.Name, "/bin/sh", "-c", drop, "sh", blob, a.Home).Run()
	}
	return errors.New("there is no such account on this machine")
}

// NewKey makes a key pair. The private half is returned once and kept nowhere.
func NewKey(comment string) (private, public string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	b, err := ssh.MarshalPrivateKey(priv, comment)
	if err != nil {
		return "", "", err
	}
	k, err := ssh.NewPublicKey(pub)
	if err != nil {
		return "", "", err
	}
	return string(pem.EncodeToMemory(b)), k.Type() + " " + base64.StdEncoding.EncodeToString(k.Marshal()), nil
}
