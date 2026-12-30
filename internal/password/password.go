// Package password makes and checks one-way hashes of passwords.
package password

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// Iterations is what a new hash costs.
const Iterations = 600_000

// Hash makes a one-way hash of a password.
func Hash(pw string) (string, error) {
	if len(pw) < 10 {
		return "", errors.New("the password needs at least 10 characters")
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	k, err := pbkdf2.Key(sha256.New, pw, salt, Iterations, 32)
	if err != nil {
		return "", err
	}
	e := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", Iterations, e(salt), e(k)), nil
}

func Matches(hash, pw string) bool {
	p := strings.Split(hash, "$")
	var n int
	if len(p) != 4 || p[0] != "pbkdf2-sha256" {
		return false
	}
	if _, err := fmt.Sscanf(p[1], "%d", &n); err != nil || n < 1 {
		return false
	}
	salt, e1 := base64.RawStdEncoding.DecodeString(p[2])
	want, e2 := base64.RawStdEncoding.DecodeString(p[3])
	if e1 != nil || e2 != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pw, salt, n, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}
