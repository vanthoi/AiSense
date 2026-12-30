// Package secret encrypts passwords and API keys before they are written to
// disk.
//
// Each machine has a random key, stored in a file that systemd-creds encrypts
// with the machine's own key in /var/lib/systemd. A copy or backup of
// AiSense's files is therefore useless elsewhere. It does not stop root on the
// running machine: AiSense has to be able to use the secrets, so root can too.
package secret

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

const (
	prefix   = "enc:v1:"
	credName = "aisense-key"
)

// ErrLocked means the text was encrypted with a key this machine does not have.
var ErrLocked = errors.New("this secret was saved on another machine and cannot be decrypted here, enter it again")

type box struct {
	aead cipher.AEAD
	mac  []byte
}

var current atomic.Pointer[box]

// Use sets the key; nil turns encryption off.
func Use(key []byte) {
	if key == nil {
		current.Store(nil)
		return
	}
	b, err := aes.NewCipher(derive(key, "encrypt"))
	if err != nil {
		panic(err) // the derived key always has the right size
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		panic(err)
	}
	current.Store(&box{g, derive(key, "nonce")})
}

func derive(key []byte, parts ...string) []byte {
	h := hmac.New(sha256.New, key)
	for _, p := range parts {
		fmt.Fprintf(h, "%d:%s", len(p), p)
	}
	return h.Sum(nil)
}

// Ready reports whether secrets are encrypted.
func Ready() bool { return current.Load() != nil }

func Sealed(s string) bool { return strings.HasPrefix(s, prefix) }

// Seal encrypts s. purpose names what it is for; Open needs the same one, so
// one stored secret cannot be passed off as another. The same input gives the
// same output, which keeps unchanged files unchanged: the nonce is derived
// from the text, so it only repeats when the whole message does.
func Seal(purpose, s string) string {
	b := current.Load()
	if b == nil || s == "" || Sealed(s) {
		return s
	}
	nonce := derive(b.mac, purpose, s)[:b.aead.NonceSize()]
	return prefix + base64.RawStdEncoding.EncodeToString(b.aead.Seal(nonce, nonce, []byte(s), []byte(purpose)))
}

// Open decrypts s. Text that is not encrypted comes back as it is.
func Open(purpose, s string) (string, error) {
	if !Sealed(s) {
		return s, nil
	}
	b := current.Load()
	raw, err := base64.RawStdEncoding.DecodeString(s[len(prefix):])
	if b == nil || err != nil || len(raw) < b.aead.NonceSize() {
		return "", ErrLocked
	}
	n := b.aead.NonceSize()
	out, err := b.aead.Open(nil, raw[:n], raw[n:], []byte(purpose))
	if err != nil {
		return "", ErrLocked
	}
	return string(out), nil
}

// Path is where the key of the config in dir is kept.
func Path(dir string) string { return filepath.Join(dir, "secrets.cred") }

// Load reads the key and starts using it. With create, a missing key is made,
// and one from another machine is set aside and replaced.
func Load(path string, create bool) error {
	key, err := read(path)
	if err != nil && create {
		if !os.IsNotExist(err) {
			if err := os.Rename(path, path+"."+time.Now().UTC().Format("20060102-150405")); err != nil {
				return err
			}
		}
		key, err = newKey(path)
	}
	if err != nil {
		return err
	}
	Use(key)
	return nil
}

// Check says whether b is a key file this machine can use.
func Check(b []byte) error {
	_, err := decode(b)
	return err
}

func decode(b []byte) ([]byte, error) {
	out, err := command(b, "systemd-creds", "decrypt", "--name="+credName, "-", "-")
	if err != nil {
		return nil, err
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
	if err != nil || len(key) != 32 {
		return nil, errors.New("the encryption key file is damaged")
	}
	return key, nil
}

func read(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return decode(b)
}

func newKey(path string) ([]byte, error) {
	key := make([]byte, 32)
	rand.Read(key)
	text := []byte(base64.StdEncoding.EncodeToString(key))
	encrypt := func() ([]byte, error) {
		return command(text, "systemd-creds", "encrypt", "--with-key=host", "--name="+credName, "-", "-")
	}
	out, err := encrypt()
	if err != nil {
		// The machine has no key of its own yet. This service may not write to
		// /var/lib/systemd, so it is made outside the sandbox.
		if _, err := command(nil, "systemd-run", "--quiet", "--wait", "--collect", "--pipe", "systemd-creds", "setup"); err != nil {
			return nil, err
		}
		if out, err = encrypt(); err != nil {
			return nil, err
		}
	}
	// On disk for certain before anything is encrypted with it.
	f, err := os.OpenFile(path+".new", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	_, err = f.Write(out)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return nil, err
	}
	defer os.Remove(path + ".new")
	// Never depend on a key that cannot be read back.
	if back, err := read(path + ".new"); err != nil || !bytes.Equal(back, key) {
		return nil, errors.Join(errors.New("the new encryption key could not be read back"), err)
	}
	if err := os.Rename(path+".new", path); err != nil {
		return nil, err
	}
	d, err := os.Open(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer d.Close()
	return key, d.Sync()
}

func command(in []byte, name string, args ...string) ([]byte, error) {
	c := exec.Command(name, args...)
	c.Stdin = bytes.NewReader(in)
	var e bytes.Buffer
	c.Stderr = &e
	out, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %v %s", name, err, strings.TrimSpace(e.String()))
	}
	return out, nil
}
