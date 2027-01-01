package engine

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
)

// Guest is a device that signed in at the captive portal.
type Guest struct {
	MAC   string    `json:"mac"`
	IP    string    `json:"ip"`
	Name  string    `json:"name"` // who signed in, or the voucher
	How   string    `json:"how"`  // accept | account | voucher
	Since time.Time `json:"since"`
	Until time.Time `json:"until"`
}

// Voucher lets one device in for some hours, counted from its first use.
type Voucher struct {
	Code  string    `json:"code"`
	Hours int       `json:"hours"`
	Note  string    `json:"note"`
	Made  time.Time `json:"made"`
	MAC   string    `json:"mac,omitempty"`
	Until time.Time `json:"until,omitzero"`
}

const (
	maxVouchers = 2000
	maxGuests   = 5000
	usedKept    = 7 * 24 * time.Hour
)

// Seen finds a device of a held network by the address it asks from.
func (e *Engine) Seen(ip string) (mac string, i config.Interface, ok bool) {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return "", i, false
	}
	a = a.Unmap().WithZone("")
	c, _ := e.Live()
	ctx, end := context.WithTimeout(context.Background(), 5*time.Second)
	defer end()
	list, err := neighbors(ctx)
	if err != nil {
		e.logIf(err)
		return "", i, false
	}
	for _, n := range list {
		x, err := netip.ParseAddr(n.IP)
		if err != nil || x.Unmap() != a {
			continue
		}
		for _, p := range c.PortalInterfaces() {
			if p.L3() == n.Device {
				return strings.ToLower(n.MAC), p, true
			}
		}
	}
	return "", i, false
}

func (h *holder) fillPortal(b *strings.Builder) {
	for _, g := range h.Guests {
		if s := int(time.Until(g.Until).Seconds()); s > 0 {
			fmt.Fprintf(b, "add element %s %s { %s timeout %ds }\n", compile.Table, compile.PortalSet, g.MAC, s)
		}
	}
}

// tidy forgets what is over.
func (h *holder) tidy(now time.Time) {
	h.Guests = slices.DeleteFunc(h.Guests, func(g Guest) bool { return !now.Before(g.Until) })
	h.Vouchers = slices.DeleteFunc(h.Vouchers, func(v Voucher) bool { return !v.Until.IsZero() && now.Sub(v.Until) > usedKept })
}

// Admit opens the way for a device until g.Until.
func (e *Engine) Admit(g Guest) error {
	h := e.open()
	defer h.Unlock()
	return e.admit(h, g)
}

func (e *Engine) admit(h *holder, g Guest) error {
	s := int(time.Until(g.Until).Seconds())
	if s <= 0 {
		return errors.New("this sign-in has run out")
	}
	h.tidy(time.Now())
	h.Guests = slices.DeleteFunc(h.Guests, func(o Guest) bool { return o.MAC == g.MAC })
	if len(h.Guests) >= maxGuests {
		return errors.New("too many devices are signed in")
	}
	// Adding and removing first works whether or not it is in the set already.
	x := fmt.Sprintf("add element %s %s { %s }\ndelete element %[1]s %[2]s { %[3]s }\n", compile.Table, compile.PortalSet, g.MAC)
	x += fmt.Sprintf("add element %s %s { %s timeout %ds }\n", compile.Table, compile.PortalSet, g.MAC, s)
	if err := e.run(x, "nft", "-f", "-"); err != nil {
		return err
	}
	h.Guests = append(h.Guests, g)
	e.keepHeld(h)
	return nil
}

// Dismiss signs a device out.
func (e *Engine) Dismiss(mac string) error {
	h := e.open()
	defer h.Unlock()
	k := slices.IndexFunc(h.Guests, func(g Guest) bool { return g.MAC == mac })
	if k < 0 {
		return errors.New("this device is not signed in")
	}
	x := fmt.Sprintf("add element %s %s { %s }\ndelete element %[1]s %[2]s { %[3]s }\n", compile.Table, compile.PortalSet, mac)
	err := e.run(x, "nft", "-f", "-") // the set is gone when the portal is off
	e.logIf(err)
	h.Guests = slices.Delete(h.Guests, k, k+1)
	e.keepHeld(h)
	return nil
}

// Guest is what is known of a signed-in device.
func (e *Engine) Guest(mac string) (Guest, bool) {
	h := e.open()
	defer h.Unlock()
	for _, g := range h.Guests {
		if g.MAC == mac && time.Now().Before(g.Until) {
			return g, true
		}
	}
	return Guest{}, false
}

// Portal lists who is signed in and the vouchers.
func (e *Engine) Portal() (guests []Guest, vouchers []Voucher) {
	h := e.open()
	defer h.Unlock()
	h.tidy(time.Now())
	return append([]Guest{}, h.Guests...), append([]Voucher{}, h.Vouchers...)
}

// Without letters and digits that look alike.
const voucherLetters = "abcdefghjkmnpqrstuvwxyz23456789"

func voucherCode() string {
	var b [8]byte
	var out []byte
	for len(out) < 10 {
		rand.Read(b[:])
		for _, c := range b {
			// 248 is the largest multiple of the 31 letters: no letter is likelier.
			if int(c) < 248 && len(out) < 10 {
				out = append(out, voucherLetters[int(c)%len(voucherLetters)])
			}
		}
	}
	return string(out[:5]) + "-" + string(out[5:])
}

// MakeVouchers adds n new codes.
func (e *Engine) MakeVouchers(n, hours int, note string) error {
	if n < 1 || n > 500 || hours < 1 || hours > 24*365 || len(note) > 100 {
		return errors.New("make 1 to 500 vouchers, each for 1 hour to 365 days")
	}
	h := e.open()
	defer h.Unlock()
	now := time.Now()
	h.tidy(now)
	if len(h.Vouchers)+n > maxVouchers {
		return fmt.Errorf("there can be at most %d vouchers; delete some first", maxVouchers)
	}
	for range n {
		h.Vouchers = append(h.Vouchers, Voucher{Code: voucherCode(), Hours: hours, Note: note, Made: now})
	}
	e.keepHeld(h)
	return nil
}

// RestoreVouchers adds the codes of a backup that are not here. What is known
// here stays: a code may have been used since the backup was made.
func (e *Engine) RestoreVouchers(list []Voucher) {
	h := e.open()
	defer h.Unlock()
	for _, v := range list {
		if len(h.Vouchers) < maxVouchers && !slices.ContainsFunc(h.Vouchers, func(o Voucher) bool { return o.Code == v.Code }) {
			h.Vouchers = append(h.Vouchers, v)
		}
	}
	e.keepHeld(h)
}

// RemoveVoucher deletes a code; the device that used it is signed out.
func (e *Engine) RemoveVoucher(code string) error {
	h := e.open()
	k := slices.IndexFunc(h.Vouchers, func(v Voucher) bool { return v.Code == code })
	if k < 0 {
		h.Unlock()
		return errors.New("there is no such voucher")
	}
	mac := h.Vouchers[k].MAC
	h.Vouchers = slices.Delete(h.Vouchers, k, k+1)
	e.keepHeld(h)
	h.Unlock()
	if g, ok := e.Guest(mac); ok && g.Name == code {
		return e.Dismiss(mac)
	}
	return nil
}

// ErrVoucher is returned for a code that lets nobody in.
var ErrVoucher = errors.New("this code is unknown, used up or in use on another device")

// UseVoucher admits g with a code. The same device may enter it again until its
// time is up.
func (e *Engine) UseVoucher(code string, g Guest) error {
	code = strings.ToLower(strings.NewReplacer("-", "", " ", "").Replace(code))
	if len(code) == 10 {
		code = code[:5] + "-" + code[5:]
	}
	h := e.open()
	defer h.Unlock()
	now := time.Now()
	k := slices.IndexFunc(h.Vouchers, func(v Voucher) bool { return v.Code == code })
	if k < 0 {
		return ErrVoucher
	}
	v := h.Vouchers[k]
	if v.MAC != "" && (v.MAC != g.MAC || !now.Before(v.Until)) {
		return ErrVoucher
	}
	if v.MAC == "" {
		v.MAC, v.Until = g.MAC, now.Add(time.Duration(v.Hours)*time.Hour)
	}
	g.Name, g.How, g.Until = v.Code, "voucher", v.Until
	h.Vouchers[k] = v
	if err := e.admit(h, g); err != nil {
		return err
	}
	e.keepHeld(h)
	return nil
}
