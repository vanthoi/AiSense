// Package backup makes files that restore AiSense on any machine. Everything
// in them, passwords included, is encrypted with a password the admin chooses
// for the backup; nothing depends on the machine that made it.
package backup

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"aisense/internal/activity"
	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/guests"
	"aisense/internal/plugin"
	"aisense/internal/users"
)

const (
	format     = "aisense-backup"
	version    = 1
	iterations = 600_000
	maxRounds  = 10_000_000 // a damaged file must not keep the CPU busy forever
	minLength  = 10
)

// Content is what a backup holds, with readable passwords.
type Content struct {
	Config    *config.Config `json:"config"`
	ClaudeKey string         `json:"claude_key"`
	// The assistant: its provider, and the keys and models of each.
	AIProvider string            `json:"ai_provider,omitempty"`
	AIKeys     map[string]string `json:"ai_keys,omitempty"`
	AIModels   map[string]string `json:"ai_models,omitempty"`
	Plugins    []plugin.Backup   `json:"plugins"`
	Users      []users.User      `json:"users"`
	// Vouchers of the captive portal, made and handed out by the admin.
	Vouchers []engine.Voucher `json:"vouchers,omitempty"`
	// Monitoring is what was set under Sites and apps and for the devices.
	Monitoring *activity.Kept `json:"monitoring,omitempty"`
	// Announced are the names machines gave when asked, by hardware address.
	Announced map[string]string `json:"announced,omitempty"`
	// Guests are the devices and what the admin made of each.
	Guests []guests.Device `json:"guests,omitempty"`
	// Sync is set on what the primary of a pair sends to the secondary.
	Sync *Sync `json:"sync,omitempty"`
}

// Sync says which request of the secondary this answers, so that an old one
// cannot be sent again, and what it carries.
type Sync struct {
	Nonce   []byte   `json:"nonce"`
	Version string   `json:"version"`
	Parts   []string `json:"parts"`
	// Force writes over what was changed on the secondary: the admin said so.
	Force bool `json:"force,omitempty"`
	// Base sums up what the secondary was given last, for merging.
	Base map[string][]byte `json:"base,omitempty"`
	// Now sums up the copied parts as they are in what is sent.
	Now []byte `json:"now,omitempty"`
}

// header is readable without the password, and protected against changes.
type header struct {
	Format  string    `json:"format"`
	Version int       `json:"version"`
	AiSense string    `json:"aisense"`
	Host    string    `json:"host"`
	Time    time.Time `json:"time"`
	KDF     string    `json:"kdf"`
	Rounds  int       `json:"rounds"`
	Salt    []byte    `json:"salt"`
	Nonce   []byte    `json:"nonce"`
}

type file struct {
	header
	Data []byte `json:"data"`
}

func aead(password string, h header) (cipher.AEAD, []byte, error) {
	key, err := pbkdf2.Key(sha256.New, password, h.Salt, h.Rounds, 32)
	if err != nil {
		return nil, nil, err
	}
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		return nil, nil, err
	}
	bound, err := json.Marshal(h)
	return g, bound, err
}

func Seal(c *Content, password, core string) ([]byte, error) {
	if len(password) < minLength {
		return nil, fmt.Errorf("the backup password needs at least %d characters", minLength)
	}
	h := header{format, version, core, c.Config.Hostname, time.Now().UTC().Truncate(time.Second), "pbkdf2-sha256", iterations, make([]byte, 16), make([]byte, 12)}
	rand.Read(h.Salt)
	rand.Read(h.Nonce)
	g, bound, err := aead(password, h)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	return json.Marshal(file{h, g.Seal(nil, h.Nonce, b, bound)})
}

func Open(b []byte, password string) (*Content, error) {
	var f file
	if err := json.Unmarshal(b, &f); err != nil || f.Format != format {
		return nil, errors.New("this is not an AiSense backup file")
	}
	if f.Version > version {
		return nil, fmt.Errorf("this backup was made by a newer version (AiSense %s), update this machine first", f.AiSense)
	}
	if f.KDF != "pbkdf2-sha256" || f.Rounds < 1 || f.Rounds > maxRounds || len(f.Nonce) != 12 {
		return nil, errors.New("the backup file is damaged")
	}
	g, bound, err := aead(password, f.header)
	if err != nil {
		return nil, err
	}
	out, err := g.Open(nil, f.Nonce, f.Data, bound)
	if err != nil {
		return nil, errors.New("wrong backup password, or the file is damaged")
	}
	var c Content
	if err := json.Unmarshal(out, &c); err != nil || c.Config == nil {
		return nil, errors.New("the backup file is damaged")
	}
	c.Config.Normalize()
	return &c, nil
}
