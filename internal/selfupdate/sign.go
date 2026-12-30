package selfupdate

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// PublicKey is the key releases of AiSense are signed with. Whoever builds
// their own releases puts their own here: "aisense release-key" prints it.
var PublicKey = "IOIWoBwPb3QKAuGSSpjiBBIZwW7r+jWOTFHPzxcKXrE="

// Key returns the public half of the signing key in a file, making the key
// first when the file does not exist.
func Key(file string) (string, error) {
	k, err := readKey(file)
	if errors.Is(err, fs.ErrNotExist) {
		_, k, err = ed25519.GenerateKey(rand.Reader)
		if err == nil {
			err = os.MkdirAll(filepath.Dir(file), 0o700)
		}
		if err == nil {
			err = os.WriteFile(file, []byte(base64.StdEncoding.EncodeToString(k.Seed())+"\n"), 0o600)
		}
	}
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey)), nil
}

func readKey(file string) (ed25519.PrivateKey, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s is not a signing key", file)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// Sign writes file+".sig".
func Sign(keyFile, file string) error {
	k, err := readKey(keyFile)
	if err != nil {
		return err
	}
	if base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey)) != PublicKey {
		return errors.New("this key is not the one built into AiSense: machines would refuse the package")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return os.WriteFile(file+".sig", []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(k, b))+"\n"), 0o644)
}

func verify(data, sig []byte) bool {
	key, err := base64.StdEncoding.DecodeString(PublicKey)
	s, err2 := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	return err == nil && err2 == nil && len(key) == ed25519.PublicKeySize && ed25519.Verify(key, data, s)
}
