// Package pppoe is a PPPoE client (RFC 2516, 1661, 1334, 1994, 1332) that
// needs nothing but the kernel's pppoe driver: no pppd, no extra packages.
// It negotiates in user space; the kernel then carries the traffic.
package pppoe

import (
	"encoding/binary"
	"errors"
	"slices"
)

var be = binary.BigEndian

// Discovery codes and tags (RFC 2516).
const (
	padi, pado, padr, pads, padt = 0x09, 0x07, 0x19, 0x65, 0xa7

	tagService, tagAC, tagHostUniq, tagCookie, tagRelay = 0x0101, 0x0102, 0x0103, 0x0104, 0x0110
	tagMaxPayload                                       = 0x0120 // RFC 4638
	tagServiceErr, tagSystemErr, tagGenericErr          = 0x0201, 0x0202, 0x0203
)

type tag struct {
	typ  uint16
	data []byte
}

var errMalformed = errors.New("malformed packet")

func buildDiscovery(dst, src []byte, code byte, sid uint16, tags []tag) []byte {
	b := slices.Concat(dst, src, []byte{0x88, 0x63, 0x11, code, 0, 0, 0, 0})
	be.PutUint16(b[16:], sid)
	for _, t := range tags {
		b = be.AppendUint16(b, t.typ)
		b = be.AppendUint16(b, uint16(len(t.data)))
		b = append(b, t.data...)
	}
	be.PutUint16(b[18:], uint16(len(b)-20))
	return b
}

type discovery struct {
	src  []byte
	code byte
	sid  uint16
	tags []tag
}

func (d discovery) get(typ uint16) ([]byte, bool) {
	for _, t := range d.tags {
		if t.typ == typ {
			return t.data, true
		}
	}
	return nil, false
}

func parseDiscovery(b []byte) (d discovery, err error) {
	if len(b) < 20 || be.Uint16(b[12:]) != 0x8863 || b[14] != 0x11 {
		return d, errMalformed
	}
	d = discovery{src: slices.Clone(b[6:12]), code: b[15], sid: be.Uint16(b[16:])}
	n := int(be.Uint16(b[18:]))
	if n > len(b)-20 {
		return d, errMalformed
	}
	for p := b[20 : 20+n]; len(p) >= 4; {
		typ, l := be.Uint16(p), int(be.Uint16(p[2:]))
		if typ == 0 { // End-Of-List
			break
		}
		if l > len(p)-4 {
			return d, errMalformed
		}
		d.tags = append(d.tags, tag{typ, slices.Clone(p[4 : 4+l])})
		p = p[4+l:]
	}
	return d, nil
}

// PPP protocols and control codes.
const (
	protoLCP, protoPAP, protoCHAP, protoIPCP = 0xc021, 0xc023, 0xc223, 0x8021

	confReq, confAck, confNak, confRej, termReq, termAck, codeRej, protoRej, echoReq, echoRep = 1, 2, 3, 4, 5, 6, 7, 8, 9, 10
)

type opt struct {
	typ  byte
	data []byte
}

func buildOpts(os []opt) []byte {
	var b []byte
	for _, o := range os {
		b = append(b, o.typ, byte(len(o.data)+2))
		b = append(b, o.data...)
	}
	return b
}

func parseOpts(b []byte) ([]opt, error) {
	var out []opt
	for len(b) > 0 {
		if len(b) < 2 || b[1] < 2 || int(b[1]) > len(b) {
			return nil, errMalformed
		}
		out = append(out, opt{b[0], slices.Clone(b[2:b[1]])})
		b = b[b[1]:]
	}
	return out, nil
}

// control is the code/id/length packet shared by LCP, IPCP, PAP and CHAP.
type control struct {
	proto    uint16
	code, id byte
	data     []byte
}

func (c control) bytes() []byte {
	b := be.AppendUint16(nil, c.proto)
	b = append(b, c.code, c.id)
	b = be.AppendUint16(b, uint16(len(c.data)+4))
	return append(b, c.data...)
}

func parseControl(b []byte) (c control, err error) {
	if len(b) < 6 {
		return c, errMalformed
	}
	n := int(be.Uint16(b[4:]))
	if n < 4 || n > len(b)-2 {
		return c, errMalformed
	}
	return control{be.Uint16(b), b[2], b[3], slices.Clone(b[6 : 2+n])}, nil
}
