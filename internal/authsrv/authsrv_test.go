package authsrv

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"encoding/binary"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"
)

// A small RADIUS server: it unscrambles the password on its own and signs.
func serve(t *testing.T, secret string, sign bool) string {
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	go func() {
		buf := make([]byte, 4096)
		for {
			n, from, err := c.ReadFrom(buf)
			if err != nil {
				return
			}
			q := slices.Clone(buf[:n])
			auth := q[4:20]
			var name, pass []byte
			for i := 20; i < n; i += int(q[i+1]) {
				v := q[i+2 : i+int(q[i+1])]
				switch q[i] {
				case attrUser:
					name = v
				case attrPassword:
					last := auth
					for j := 0; j < len(v); j += 16 {
						h := md5.Sum(append([]byte(secret), last...))
						for k := range 16 {
							pass = append(pass, v[j+k]^h[k])
						}
						last = v[j : j+16]
					}
				}
			}
			code := byte(accessReject)
			if string(name) == "an" && strings.TrimRight(string(pass), "\x00") == "a long pass of 19ch" {
				code = accessAccept
			}
			r := append([]byte{code, q[1], 0, 0}, auth...)
			r = attr(r, attrClass, []byte("staff"))
			if sign {
				r = attr(r, attrMessageAuth, make([]byte, 16))
			}
			binary.BigEndian.PutUint16(r[2:], uint16(len(r)))
			if sign {
				m := hmac.New(md5.New, []byte(secret))
				m.Write(r)
				copy(r[len(r)-16:], m.Sum(nil))
			}
			sum := md5.Sum(append(slices.Clone(r), secret...))
			copy(r[4:20], sum[:])
			c.WriteTo(r, from)
		}
	}()
	return c.LocalAddr().String()
}

func TestRadius(t *testing.T) {
	ctx, end := context.WithTimeout(context.Background(), 20*time.Second)
	defer end()
	s := Server{Kind: "radius", Address: serve(t, "s3cret", true), Secret: "s3cret"}
	if err := s.Check(ctx, "an", "a long pass of 19ch"); err != nil {
		t.Fatal(err)
	}
	if err := s.Check(ctx, "an", "wrong"); !errors.Is(err, ErrRefused) {
		t.Error("wrong password:", err)
	}
	s.Group = "staff"
	if err := s.Check(ctx, "an", "a long pass of 19ch"); err != nil {
		t.Error("in the group:", err)
	}
	s.Group = "admins"
	if err := s.Check(ctx, "an", "a long pass of 19ch"); !errors.Is(err, ErrRefused) {
		t.Error("not in the group:", err)
	}
	s.Group, s.Secret = "", "other"
	if err := s.Check(ctx, "an", "a long pass of 19ch"); err == nil {
		t.Error("an answer signed with another secret was believed")
	}
	old := Server{Kind: "radius", Address: serve(t, "s3cret", false), Secret: "s3cret"}
	if err := old.Check(ctx, "an", "a long pass of 19ch"); err == nil {
		t.Error("an unsigned answer was believed")
	}
}

func TestLDAPParts(t *testing.T) {
	if got := escape(`a*)(uid=*\`); got != `a\2a\29\28uid=\2a\5c` {
		t.Error(got)
	}
	dns, groups := parse("dn: uid=an,ou=people,dc=ex,\n dc=com\nmemberOf: cn=vpn,dc=ex\nmemberOf:: Y249dnBuMixkYz1leA==\n\n")
	if !slices.Equal(dns, []string{"uid=an,ou=people,dc=ex,dc=com"}) || !slices.Equal(groups, []string{"cn=vpn,dc=ex", "cn=vpn2,dc=ex"}) {
		t.Error(dns, groups)
	}
	if err := (Server{Kind: "ldap"}).Check(context.Background(), "an", ""); !errors.Is(err, ErrRefused) {
		t.Error("an empty password was let through")
	}
}
