package pppoe

import (
	"crypto/des"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"math/bits"
	"slices"
	"strings"
	"unicode/utf16"
)

// MS-CHAPv2 (RFC 2759), which Windows dials with. It rests on MD4 and DES: old,
// but what such clients speak.

// md4 of RFC 1320.
func md4(data []byte) []byte {
	msg := append(slices.Clone(data), 0x80)
	for len(msg)%64 != 56 {
		msg = append(msg, 0)
	}
	msg = binary.LittleEndian.AppendUint64(msg, uint64(len(data))*8)
	h := [4]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476}
	for ; len(msg) > 0; msg = msg[64:] {
		var x [16]uint32
		for i := range x {
			x[i] = binary.LittleEndian.Uint32(msg[4*i:])
		}
		a, b, c, d := h[0], h[1], h[2], h[3]
		for i := range 16 {
			s := [4]int{3, 7, 11, 19}[i%4]
			a = bits.RotateLeft32(a+(b&c|^b&d)+x[i], s)
			a, b, c, d = d, a, b, c
		}
		for i := range 16 {
			s := [4]int{3, 5, 9, 13}[i%4]
			a = bits.RotateLeft32(a+(b&c|b&d|c&d)+x[i%4*4+i/4]+0x5a827999, s)
			a, b, c, d = d, a, b, c
		}
		for i := range 16 {
			s := [4]int{3, 9, 11, 15}[i%4]
			k := [16]int{0, 8, 4, 12, 2, 10, 6, 14, 1, 9, 5, 13, 3, 11, 7, 15}[i]
			a = bits.RotateLeft32(a+(b^c^d)+x[k]+0x6ed9eba1, s)
			a, b, c, d = d, a, b, c
		}
		h[0], h[1], h[2], h[3] = h[0]+a, h[1]+b, h[2]+c, h[3]+d
	}
	var out []byte
	for _, v := range h {
		out = binary.LittleEndian.AppendUint32(out, v)
	}
	return out
}

func ntHash(password string) []byte {
	var b []byte
	for _, r := range utf16.Encode([]rune(password)) {
		b = binary.LittleEndian.AppendUint16(b, r)
	}
	return md4(b)
}

func msChallenge(peer, ours []byte, user string) []byte {
	// Without the domain Windows may put in front.
	if i := strings.LastIndexByte(user, '\\'); i >= 0 {
		user = user[i+1:]
	}
	h := sha1.Sum(slices.Concat(peer, ours, []byte(user)))
	return h[:8]
}

// desKey spreads 7 bytes over the 8 DES takes, parity bits unused.
func desKey(k []byte) []byte {
	v := uint64(0)
	for _, b := range k {
		v = v<<8 | uint64(b)
	}
	out := make([]byte, 8)
	for i := range out {
		out[i] = byte(v>>(49-7*i)) << 1
	}
	return out
}

// ntResponse is what the client must send for the password.
func ntResponse(ours, peer []byte, user, password string) []byte {
	challenge := msChallenge(peer, ours, user)
	key := append(ntHash(password), make([]byte, 5)...)
	var out []byte
	for i := range 3 {
		c, _ := des.NewCipher(desKey(key[i*7 : i*7+7]))
		block := make([]byte, 8)
		c.Encrypt(block, challenge)
		out = append(out, block...)
	}
	return out
}

// msSuccess proves to the client that the server knows the password too.
func msSuccess(ours, peer, response []byte, user, password string) string {
	h := sha1.Sum(slices.Concat(md4(ntHash(password)), response, []byte("Magic server to client signing constant")))
	d := sha1.Sum(slices.Concat(h[:], msChallenge(peer, ours, user), []byte("Pad to make it do more than one iteration")))
	return "S=" + strings.ToUpper(hex.EncodeToString(d[:]))
}
