package authsrv

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"slices"
	"time"
)

// RADIUS of RFC 2865, with the password sent as PAP, and Message-Authenticator
// (RFC 3579) both ways: without it answers can be forged on the way.
const (
	accessRequest, accessAccept, accessReject, accessChallenge = 1, 2, 3, 11

	attrUser, attrPassword, attrFilterID, attrClass, attrNASID, attrMessageAuth = 1, 2, 11, 25, 32, 80
)

func attr(b []byte, kind byte, value []byte) []byte {
	return append(append(b, kind, byte(len(value)+2)), value...)
}

// hide scrambles the password with the shared secret, as the RFC says.
func hide(password, secret string, authenticator []byte) []byte {
	p := []byte(password)
	p = append(p, make([]byte, (16-len(p)%16)%16)...)
	last := authenticator
	for i := 0; i < len(p); i += 16 {
		h := md5.Sum(append([]byte(secret), last...))
		for j := range 16 {
			p[i+j] ^= h[j]
		}
		last = p[i : i+16]
	}
	return p
}

func request(id byte, authenticator []byte, secret, name, password string) []byte {
	return packet(id, authenticator, secret, name, attr(nil, attrPassword, hide(password, secret, authenticator)))
}

// packet is an Access-Request with the attributes that prove who asks.
func packet(id byte, authenticator []byte, secret, name string, proof []byte) []byte {
	b := append([]byte{accessRequest, id, 0, 0}, authenticator...)
	b = attr(b, attrMessageAuth, make([]byte, 16))
	b = attr(b, attrUser, []byte(name))
	b = append(b, proof...)
	b = attr(b, attrNASID, []byte("aisense"))
	binary.BigEndian.PutUint16(b[2:], uint16(len(b)))
	m := hmac.New(md5.New, []byte(secret))
	m.Write(b)
	copy(b[22:38], m.Sum(nil))
	return b
}

// reply checks that an answer is from who knows the secret, and reads it.
func reply(b []byte, id byte, authenticator []byte, secret string) (code byte, groups []string, err error) {
	bad := errors.New("the answer is not signed with the shared secret")
	if len(b) < 20 || b[1] != id {
		return 0, nil, bad
	}
	n := int(binary.BigEndian.Uint16(b[2:]))
	if n < 20 || n > len(b) {
		return 0, nil, bad
	}
	b = slices.Clone(b[:n])
	sum := md5.Sum(slices.Concat(b[:4], authenticator, b[20:], []byte(secret)))
	if !hmac.Equal(sum[:], b[4:20]) {
		return 0, nil, bad
	}
	signed := false
	for i := 20; i+2 <= n; {
		l := int(b[i+1])
		if l < 2 || i+l > n {
			return 0, nil, bad
		}
		v := b[i+2 : i+l]
		switch b[i] {
		case attrClass, attrFilterID:
			groups = append(groups, string(v))
		case attrMessageAuth:
			if len(v) != 16 {
				return 0, nil, bad
			}
			got := bytes.Clone(v)
			clear(v)
			copy(b[4:20], authenticator)
			m := hmac.New(md5.New, []byte(secret))
			m.Write(b)
			if signed = hmac.Equal(got, m.Sum(nil)); !signed {
				return 0, nil, bad
			}
			copy(v, got)
		}
		i += l
	}
	if !signed {
		return 0, nil, errors.New("the server does not sign its answers (Message-Authenticator): update it")
	}
	return b[0], groups, nil
}

func (s Server) radius(ctx context.Context, name, password string) error {
	random := make([]byte, 17)
	rand.Read(random)
	id, authenticator := random[0], random[1:]
	_, err := s.exchange(ctx, id, authenticator, request(id, authenticator, s.Secret, name, password))
	return err
}

// Attributes of CHAP (RFC 2865) and of Microsoft (RFC 2548).
const (
	attrCHAPPassword, attrVendor, attrCHAPChallenge = 3, 26, 60

	vendorMicrosoft                       = 311
	msChallenge, msResponse, msSuccessTag = 11, 25, 26
)

func vendor(b []byte, kind byte, value []byte) []byte {
	v := binary.BigEndian.AppendUint32(nil, vendorMicrosoft)
	return attr(b, attrVendor, attr(v, kind, value))
}

// Challenge is what a client of CHAP or MS-CHAPv2 answered.
type Challenge struct {
	MSCHAP    bool
	ID        byte
	Challenge []byte // sent to the client
	Peer      []byte // of the client, MS-CHAPv2
	Response  []byte
}

// CheckChallenge asks a RADIUS server about an answer to a challenge. With
// MS-CHAPv2 proof is what the client expects back.
func (s Server) CheckChallenge(ctx context.Context, name string, c Challenge) (proof string, err error) {
	if s.Kind != "radius" {
		return "", errors.New("only a RADIUS server can check CHAP and MS-CHAPv2")
	}
	var a []byte
	if c.MSCHAP {
		a = vendor(a, msChallenge, c.Challenge)
		a = vendor(a, msResponse, slices.Concat([]byte{c.ID, 0}, c.Peer, make([]byte, 8), c.Response))
	} else {
		a = attr(a, attrCHAPPassword, append([]byte{c.ID}, c.Response...))
		a = attr(a, attrCHAPChallenge, c.Challenge)
	}
	random := make([]byte, 17)
	rand.Read(random)
	id, authenticator := random[0], random[1:]
	answer, err := s.exchange(ctx, id, authenticator, packet(id, authenticator, s.Secret, name, a))
	if err != nil || !c.MSCHAP {
		return "", err
	}
	if proof = success(answer); proof == "" {
		return "", errors.New("the RADIUS server let the user in without the MS-CHAPv2 proof: turn on MS-CHAPv2 for this firewall there")
	}
	return proof, nil
}

// success is the "S=…" of MS-CHAP2-Success in an answer that was checked.
func success(b []byte) string {
	n := int(binary.BigEndian.Uint16(b[2:]))
	for i := 20; i+2 <= n; i += int(b[i+1]) {
		v := b[i+2 : i+int(b[i+1])]
		if b[i] == attrVendor && len(v) >= 6+43 && binary.BigEndian.Uint32(v) == vendorMicrosoft && v[4] == msSuccessTag {
			return string(v[7 : 7+42]) // after the identifier
		}
	}
	return ""
}

// exchange sends one request and returns the answer that lets the user in.
func (s Server) exchange(ctx context.Context, id byte, authenticator, ask []byte) ([]byte, error) {
	address := s.Address
	if _, _, err := net.SplitHostPort(address); err != nil {
		address = net.JoinHostPort(address, "1812")
	}
	c, err := (&net.Dialer{}).DialContext(ctx, "udp", address)
	if err != nil {
		return nil, errors.New("the RADIUS server cannot be reached")
	}
	defer c.Close()
	buf := make([]byte, 4096)
	var last error
	// A datagram may be lost: ask three times.
	for range 3 {
		if _, err := c.Write(ask); err != nil {
			return nil, errors.New("the RADIUS server cannot be reached")
		}
		deadline := time.Now().Add(2 * time.Second)
		if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
			deadline = d
		}
		c.SetReadDeadline(deadline)
		n, err := c.Read(buf)
		if err != nil {
			last = errors.New("the RADIUS server does not answer: check the address, the shared secret and that this firewall is one of its clients")
			continue
		}
		code, groups, err := reply(buf[:n], id, authenticator, s.Secret)
		if err != nil {
			return nil, err
		}
		if code != accessAccept || s.Group != "" && !slices.Contains(groups, s.Group) {
			return nil, ErrRefused // a challenge, for a second factor, is not supported
		}
		return buf[:n], nil
	}
	return nil, last
}
