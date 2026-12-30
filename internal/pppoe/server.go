package pppoe

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"aisense/internal/authsrv"
	"aisense/internal/trace"
)

// ServerConfig is what "aisense pppoe-server" reads.
type ServerConfig struct {
	Device  string          `json:"device"`
	Address string          `json:"address"` // of the server, with the network of the clients
	Methods []string        `json:"methods"`
	DNS     []string        `json:"dns"`
	Name    string          `json:"name"`
	Service string          `json:"service,omitempty"`
	Max     int             `json:"max"`
	Server  *authsrv.Server `json:"server,omitempty"` // nil: the accounts file
}

// Account is one who may dial in.
type Account struct {
	Name     string `json:"name"`
	Hash     string `json:"hash"`               // of the password, for PAP
	Password string `json:"password,omitempty"` // for CHAP and MS-CHAPv2
	IP       string `json:"ip,omitempty"`       // always this address
}

// Client is one who is connected, as the status file lists them.
type Client struct {
	User   string    `json:"user"`
	MAC    string    `json:"mac"`
	IP     string    `json:"ip"`
	Device string    `json:"device"`
	Since  time.Time `json:"since"`
}

// Accounts tells what the server may not know by itself.
type Accounts struct {
	// List reads the users, with passwords readable.
	List func() ([]Account, error)
	// Password reports whether password belongs to the hash.
	Password func(hash, password string) bool
}

type concentrator struct {
	cfg    ServerConfig
	users  Accounts
	status string
	ifi    *net.Interface
	disc   int
	local  netip.Addr
	net    netip.Prefix
	secret []byte // of the cookies
	wg     sync.WaitGroup

	mu       sync.Mutex
	sessions map[uint16]*link
	last     map[string]netip.Addr // the address each user had
	failed   map[string][]time.Time
}

// link is one session.
type link struct {
	sid    uint16
	mac    net.HardwareAddr
	stop   context.CancelFunc
	ip     netip.Addr
	user   string
	cred   string // what the account was when it signed in
	device string
	since  time.Time
}

// StatusPath lists who is connected.
const StatusPath = "/run/aisense-pppoed/status.json"

const (
	maxPerMAC  = 4
	maxFailed  = 5
	forget     = 5 * time.Minute
	checkEvery = 5 * time.Second
)

// Serve answers on cfg.Device until ctx ends. status is the file that lists who
// is connected.
func Serve(ctx context.Context, cfg ServerConfig, users Accounts, status string) error {
	p, err := netip.ParsePrefix(cfg.Address)
	if err != nil || len(cfg.Methods) == 0 {
		return errors.New("PPPoE server: the settings are incomplete")
	}
	ifi, err := net.InterfaceByName(cfg.Device)
	if err != nil {
		return fmt.Errorf("card %s not found", cfg.Device)
	}
	if err := ip("link", "set", "dev", cfg.Device, "up"); err != nil {
		return err
	}
	const etherDisc = 0x6388 // 0x8863 in network byte order
	disc, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, etherDisc)
	if err != nil {
		return err
	}
	defer unix.Close(disc)
	if err := unix.Bind(disc, &unix.SockaddrLinklayer{Protocol: etherDisc, Ifindex: ifi.Index}); err != nil {
		return err
	}
	s := &concentrator{cfg: cfg, users: users, status: status, ifi: ifi, disc: disc, local: p.Addr(), net: p.Masked(),
		secret: make([]byte, 32), sessions: map[uint16]*link{}, last: map[string]netip.Addr{}, failed: map[string][]time.Time{}}
	rand.Read(s.secret)
	s.writeStatus()
	log.Printf("PPPoE server: waiting on %s", cfg.Device)
	ctx, cancel := context.WithCancel(ctx)
	defer func() { cancel(); s.wg.Wait(); s.writeStatus() }()
	buf := make([]byte, 2048)
	checked := time.Now()
	for ctx.Err() == nil {
		ready, err := poll(disc)
		if err != nil {
			return err
		}
		if ready[disc] {
			if n, err := unix.Read(disc, buf); err == nil {
				if d, err := parseDiscovery(buf[:n]); err == nil {
					s.discovery(ctx, d, buf[:6])
				}
			}
		}
		if time.Since(checked) >= checkEvery {
			checked = time.Now()
			s.recheck()
		}
	}
	return nil
}

func (s *concentrator) write(b []byte) { unix.Write(s.disc, b) }

func (s *concentrator) cookie(mac []byte) []byte {
	h := hmac.New(sha256.New, s.secret)
	h.Write(mac)
	return h.Sum(nil)[:16]
}

// tooMany reports whether a device guessed too often of late.
func (s *concentrator) tooMany(mac string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := slices.DeleteFunc(s.failed[mac], func(t time.Time) bool { return time.Since(t) > forget })
	if len(l) == 0 {
		delete(s.failed, mac)
		return false
	}
	s.failed[mac] = l
	return len(l) >= maxFailed
}

func (s *concentrator) discovery(ctx context.Context, d discovery, dst []byte) {
	mac := net.HardwareAddr(d.src)
	if len(mac) != 6 || mac[0]&1 != 0 || bytes.Equal(mac, s.ifi.HardwareAddr) {
		return
	}
	mine := bytes.Equal(dst, s.ifi.HardwareAddr)
	if d.code == padt {
		s.mu.Lock()
		if l := s.sessions[d.sid]; l != nil && mine && bytes.Equal(l.mac, mac) {
			l.stop()
		}
		s.mu.Unlock()
		return
	}
	if d.code != padi && !(d.code == padr && mine) {
		return
	}
	service, _ := d.get(tagService)
	if len(service) > 0 && s.cfg.Service != "" && string(service) != s.cfg.Service {
		return
	}
	tags := []tag{{tagAC, []byte(s.cfg.Name)}, {tagService, service}}
	if len(service) == 0 {
		tags[1].data = []byte(s.cfg.Service)
	}
	for _, k := range []uint16{tagHostUniq, tagRelay} {
		if v, ok := d.get(k); ok {
			tags = append(tags, tag{k, v})
		}
	}
	if s.tooMany(mac.String()) {
		return
	}
	if d.code == padi {
		tags = append(tags, tag{tagCookie, s.cookie(mac)})
		s.write(buildDiscovery(mac, s.ifi.HardwareAddr, pado, 0, tags))
		return
	}
	// The cookie shows the request comes from where the offer went.
	if c, _ := d.get(tagCookie); !hmac.Equal(c, s.cookie(mac)) {
		return
	}
	sid, err := s.open(ctx, mac)
	if err != nil {
		trace.Detail("PPPoE server: %s: %v", mac, err)
		s.write(buildDiscovery(mac, s.ifi.HardwareAddr, pads, 0, append(tags, tag{tagSystemErr, []byte(err.Error())})))
		return
	}
	s.write(buildDiscovery(mac, s.ifi.HardwareAddr, pads, sid, tags))
}

// open makes the kernel side of a session, so that the client's first packet
// finds it, and starts talking PPP.
func (s *concentrator) open(ctx context.Context, mac net.HardwareAddr) (uint16, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	same := 0
	for _, l := range s.sessions {
		if bytes.Equal(l.mac, mac) {
			same++
		}
	}
	// Some more than are allowed to be signed in may be signing in.
	if same >= maxPerMAC || len(s.sessions) >= s.cfg.Max+8 {
		return 0, errors.New("too many connections")
	}
	var sid uint16
	for sid == 0 || sid == 0xffff || s.sessions[sid] != nil {
		var b [2]byte
		rand.Read(b[:])
		sid = be.Uint16(b[:])
	}
	sock, ch, err := channel(sid, mac, s.cfg.Device)
	if err != nil {
		return 0, err
	}
	run, stop := context.WithCancel(ctx)
	l := &link{sid: sid, mac: slices.Clone(mac), stop: stop}
	s.sessions[sid] = l
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		err := s.serve(run, l, ch)
		stop()
		s.write(buildDiscovery(l.mac, s.ifi.HardwareAddr, padt, sid, nil))
		unix.Close(ch)
		unix.Close(sock)
		s.mu.Lock()
		delete(s.sessions, sid)
		s.mu.Unlock()
		switch {
		case l.ip.IsValid():
			log.Printf("PPPoE server: %s (%s, %s) disconnected after %s%s", l.user, l.ip, l.mac, time.Since(l.since).Round(time.Second), why(err))
			s.writeStatus()
		case err != nil:
			trace.Warnf("PPPoE server: %s: %v", l.mac, err)
		}
	}()
	return sid, nil
}

func why(err error) string {
	if err == nil {
		return ""
	}
	return ": " + err.Error()
}

// channel is the PPPoE socket of a session and its PPP channel.
func channel(sid uint16, peer []byte, dev string) (sock, ch int, err error) {
	sock, err = unix.Socket(unix.AF_PPPOX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return -1, -1, fmt.Errorf("the kernel does not support PPPoE: %w", err)
	}
	var n int32
	ch = -1
	if err = unix.Connect(sock, &unix.SockaddrPPPoE{SID: sid, Remote: peer, Dev: dev}); err == nil {
		if err = ioctl(sock, pppiocgchan, &n); err == nil {
			if ch, err = openPPP(); err == nil {
				err = ioctl(ch, pppiocattchan, &n)
			}
		}
	}
	if err != nil {
		if ch >= 0 {
			unix.Close(ch)
		}
		unix.Close(sock)
		return -1, -1, fmt.Errorf("opening the session: %w", err)
	}
	return sock, ch, nil
}

func (s *concentrator) serve(ctx context.Context, l *link, ch int) error {
	unit := -1
	defer func() {
		if unit >= 0 {
			unix.Close(unit) // the network device goes with it
		}
	}()
	var (
		sess  *serverSession
		cred  string
		fixed netip.Addr
	)
	var dns []netip.Addr
	for _, d := range s.cfg.DNS {
		if a, err := netip.ParseAddr(d); err == nil {
			dns = append(dns, a)
		}
	}
	send := func(c control) { unix.Write(ch, c.bytes()) }
	check := func(a Attempt) Verdict {
		v, c, ip := s.check(ctx, a)
		if !v.OK {
			s.mu.Lock()
			s.failed[l.mac.String()] = append(s.failed[l.mac.String()], time.Now())
			s.mu.Unlock()
			return v
		}
		cred, fixed = c, ip
		// The address is known before IPCP asks for it.
		addr, err := s.assign(l, plain(a.User), fixed)
		if err != nil {
			return Verdict{Why: err.Error()}
		}
		sess.client, l.cred = addr, cred
		return v
	}
	create := func() error {
		fd, err := openPPP()
		if err != nil {
			return err
		}
		unit = fd
		n := int32(-1)
		if err := ioctl(fd, pppiocnewunit, &n); err != nil {
			return fmt.Errorf("creating the PPP device: %w", err)
		}
		if err := ioctl(ch, pppiocconnect, &n); err != nil {
			return fmt.Errorf("PPPIOCCONNECT: %w", err)
		}
		name := "pppoes" + strconv.Itoa(int(n))
		if err := ip("link", "set", "ppp"+strconv.Itoa(int(n)), "name", name); err != nil {
			return err
		}
		l.device = name
		return nil
	}
	up := func() error {
		// Only the client's own address may come in here, and nothing of IPv6.
		for f, v := range map[string]string{"ipv4/conf/" + l.device + "/rp_filter": "1", "ipv6/conf/" + l.device + "/disable_ipv6": "1"} {
			if err := os.WriteFile("/proc/sys/net/"+f, []byte(v), 0o644); err != nil && f[:4] == "ipv4" {
				return err
			}
		}
		for _, a := range [][]string{
			{"link", "set", l.device, "mtu", strconv.Itoa(sess.mtu()), "up"},
			{"addr", "add", s.local.String(), "peer", l.ip.String(), "dev", l.device},
		} {
			if err := ip(a...); err != nil {
				return err
			}
		}
		l.since = time.Now()
		log.Printf("PPPoE server: %s signed in from %s, address %s", l.user, l.mac, l.ip)
		s.writeStatus()
		return nil
	}
	sess = newServerSession(serverSession{methods: s.cfg.Methods, local: s.local, dns: dns, name: s.cfg.Name, mtuMax: stdMTU,
		send: send, check: check, net: create, up: up})
	sess.start(time.Now())
	buf := make([]byte, 2048)
	for {
		if ctx.Err() != nil {
			send(control{protoLCP, termReq, sess.lcp.id + 1, nil})
			return nil
		}
		fds := []int{ch}
		if unit >= 0 {
			fds = append(fds, unit)
		}
		ready, err := poll(fds...)
		if err != nil {
			return err
		}
		for _, fd := range fds {
			if !ready[fd] {
				continue
			}
			n, err := unix.Read(fd, buf)
			if err == unix.EAGAIN || err == unix.EINTR {
				continue
			}
			if err != nil || n == 0 {
				return errors.New("the connection closed")
			}
			if err := sess.recv(buf[:n], time.Now()); err != nil {
				return err
			}
		}
		if err := sess.tick(time.Now()); err != nil {
			return err
		}
	}
}

// assign gives the session an address and ends the other session of its user:
// one who dials again, after a power cut, has not hung up.
func (s *concentrator) assign(l *link, user string, fixed netip.Addr) (netip.Addr, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	used := map[netip.Addr]bool{s.local: true}
	n := 0
	for _, o := range s.sessions {
		switch {
		case o == l || !o.ip.IsValid():
		case o.user == user:
			o.stop()
		default:
			used[o.ip] = true
			n++
		}
	}
	if n >= s.cfg.Max {
		return netip.Addr{}, fmt.Errorf("already %d connections, the most allowed", n)
	}
	// Addresses reserved for others stay free for them.
	if l, err := s.users.List(); err == nil {
		for _, u := range l {
			if a, err := netip.ParseAddr(u.IP); err == nil && u.Name != user {
				used[a] = true
			}
		}
	}
	free := func(a netip.Addr) bool {
		return a.IsValid() && s.net.Contains(a) && !used[a] && a != s.net.Addr() && s.net.Contains(a.Next())
	}
	ip := fixed
	if !ip.IsValid() {
		ip = s.last[user]
		for a := s.net.Addr().Next(); !free(ip) && s.net.Contains(a); a = a.Next() {
			ip = a
		}
	}
	if !free(ip) {
		return netip.Addr{}, errors.New("no free address: enlarge the network, or check the fixed address of the user")
	}
	l.ip, l.user, l.since = ip, user, time.Now()
	s.last[user] = ip
	return ip, nil
}

// credential changes when the password or the fixed address does.
func credential(a Account) string {
	h := sha256.Sum256([]byte(a.Hash + "\x00" + a.IP))
	return string(h[:])
}

// plain is a name without the domain Windows may put in front.
func plain(name string) string { return name[strings.LastIndexByte(name, '\\')+1:] }

// check judges an attempt, against the accounts or the server.
func (s *concentrator) check(ctx context.Context, a Attempt) (v Verdict, cred string, fixed netip.Addr) {
	if x := s.cfg.Server; x != nil {
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		var err error
		if a.Method == PAP {
			err = x.Check(ctx, a.User, a.Password)
		} else {
			v.Proof, err = x.CheckChallenge(ctx, a.User, authsrv.Challenge{MSCHAP: a.Method == MSCHAP, ID: a.ID,
				Challenge: a.Challenge, Peer: a.Peer, Response: a.Response})
		}
		if err == nil {
			v.OK = true
		} else if !errors.Is(err, authsrv.ErrRefused) {
			v.Why = err.Error()
		}
		return v, "", fixed
	}
	list, err := s.users.List()
	if err != nil {
		return Verdict{Why: "the accounts cannot be read: " + err.Error()}, "", fixed
	}
	name := plain(a.User)
	for _, u := range list {
		if u.Name != name {
			continue
		}
		switch {
		case a.Method == PAP:
			v.OK = s.users.Password(u.Hash, a.Password)
		case u.Password == "":
			v.Why = "the password is kept only for PAP; type it again on the Users page to allow CHAP and MS-CHAPv2"
		default:
			v = Verify(a, u.Password)
		}
		fixed, _ = netip.ParseAddr(u.IP)
		return v, credential(u), fixed
	}
	if a.Method == PAP { // as slow as a wrong password
		s.users.Password("", a.Password)
	}
	return Verdict{}, "", fixed
}

// recheck ends the sessions of accounts that were removed or changed.
func (s *concentrator) recheck() {
	if s.cfg.Server != nil {
		return
	}
	list, err := s.users.List()
	if err != nil {
		return
	}
	now := map[string]string{}
	for _, u := range list {
		now[u.Name] = credential(u)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.sessions {
		if l.ip.IsValid() && now[l.user] != l.cred {
			log.Printf("PPPoE server: the account of %s was changed or removed, ending its connection", l.user)
			l.stop()
		}
	}
}

func (s *concentrator) writeStatus() {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Client{}
	for _, l := range s.sessions {
		if l.ip.IsValid() {
			out = append(out, Client{l.user, l.mac.String(), l.ip.String(), l.device, l.since})
		}
	}
	slices.SortFunc(out, func(a, b Client) int { return a.Since.Compare(b.Since) })
	b, _ := json.Marshal(out)
	os.MkdirAll(filepath.Dir(s.status), 0o755)
	if err := os.WriteFile(s.status+".tmp", b, 0o644); err == nil {
		os.Rename(s.status+".tmp", s.status)
	}
}
