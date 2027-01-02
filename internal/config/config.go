// Package config defines the AiSense configuration model and its validation.
// Every value that ends up in a generated file (nftables, dnsmasq, netplan)
// is validated here against a strict format, so the generators never have to
// quote or escape untrusted text.
package config

import (
	"aisense/internal/secret"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Version      int           `json:"version"`
	Hostname     string        `json:"hostname"`
	Admin        Admin         `json:"admin"`
	Web          Web           `json:"web"`
	Interfaces   []Interface   `json:"interfaces"`
	Aliases      []Alias       `json:"aliases"`
	Limited      []Limited     `json:"limited,omitempty"` // machines held to chosen places
	Guests       Guests        `json:"guests,omitzero"`   // new devices and guests
	Rules        []Rule        `json:"rules"`
	PortForwards []PortForward `json:"port_forwards"`
	NAT          NAT           `json:"nat,omitzero"`
	Offload      Offload       `json:"offload,omitzero"`
	DNS          DNS           `json:"dns"`
	Time         Time          `json:"time,omitzero"`
	Shaper       []Shaping     `json:"shaper,omitempty"`
	Wake         []WakeHost    `json:"wake,omitempty"`
	DDNS         []DynDNS      `json:"ddns,omitempty"`
	AuthServers  []AuthServer  `json:"auth_servers,omitempty"`
	Portal       Portal        `json:"portal,omitzero"`
	PPPoEServer  PPPoEServer   `json:"pppoe_server,omitzero"`
	HA           HA            `json:"ha,omitzero"`
	Site         SiteSync      `json:"site_sync,omitzero"`
	Schedules    []Schedule    `json:"schedules,omitempty"`
	Limits       []Limit       `json:"limits,omitempty"`
	VirtualIPs   []VirtualIP   `json:"virtual_ips,omitempty"`
	UPnP         UPnP          `json:"upnp,omitzero"`
	SNMP         SNMP          `json:"snmp,omitzero"`
	IGMP         IGMP          `json:"igmp,omitzero"`
	UPS          UPS           `json:"ups,omitzero"`
	ACME         ACME          `json:"acme,omitzero"`
	Offbox       Offbox        `json:"offbox,omitzero"`
	Cron         []CronJob     `json:"cron,omitempty"`
	Notify       Notify        `json:"notify,omitzero"`
	OpenVPN      OpenVPN       `json:"openvpn,omitzero"`
	// OpenVPNClients connect to servers elsewhere.
	OpenVPNClients []OpenVPNClient `json:"openvpn_clients,omitempty"`
	IPsec          IPsec           `json:"ipsec,omitzero"`
	Logs           LogSettings     `json:"logs,omitzero"`
	Advanced       Advanced        `json:"advanced,omitzero"`
	UpdateSource   string          `json:"update_source,omitempty"`  // "owner/repository" on GitHub, or an https address
	PluginCatalog  string          `json:"plugin_catalog,omitempty"` // the same forms
	MaxStates      int             `json:"max_states,omitempty"`     // open connections; 0 is what the system chooses
	LogDefault     bool            `json:"log_default_deny"`
	NoCount        bool            `json:"no_count,omitempty"`           // no daily sign of life to the author; see internal/ping
	NoCPUSleep     bool            `json:"no_cpu_sleep,omitempty"`       // no deep sleep of the processor
	UbuntuAll      bool            `json:"ubuntu_all_updates,omitempty"` // Ubuntu installs every update by itself, not only security fixes
	AutoBackup     AutoBackup      `json:"auto_backup,omitzero"`
	Protect        Protect         `json:"protect,omitzero"`
	Watchdog       Watchdog        `json:"watchdog,omitzero"`
	VPN            VPN             `json:"vpn,omitzero"`
	Relay          Relay           `json:"relay,omitzero"`
	Relay6         Relay           `json:"relay6,omitzero"`
	Cards          []Card          `json:"cards,omitempty"`
	VLANs          []VLAN          `json:"vlans,omitempty"`
	Bridges        []Bridge        `json:"bridges,omitempty"`
	Laggs          []Lagg          `json:"laggs,omitempty"`
	Tunnels        []Tunnel        `json:"tunnels,omitempty"`
	Wireless       []Wireless      `json:"wireless,omitempty"`
	Groups         []Group         `json:"groups,omitempty"`
	Routing        Routing         `json:"routing,omitzero"`
	SSH            *SSH            `json:"ssh,omitempty"`
	Blocklists     Blocklists      `json:"blocklists,omitzero"`
}

// Watchdog sets how often essential services are checked and restarted.
type Watchdog struct {
	Disabled bool `json:"disabled,omitempty"`
	Seconds  int  `json:"seconds,omitempty"` // between checks; 0 is 30
}

func (w Watchdog) Every() time.Duration {
	if w.Seconds == 0 {
		return 30 * time.Second
	}
	return time.Duration(w.Seconds) * time.Second
}

// AutoBackup sets when AiSense copies its settings on this machine.
type AutoBackup struct {
	Disabled bool `json:"disabled,omitempty"`
	Minutes  int  `json:"minutes,omitempty"` // between checks; 0 is 30
	Keep     int  `json:"keep,omitempty"`    // copies; 0 is 50
}

func (a AutoBackup) Every() time.Duration {
	if a.Minutes == 0 {
		return 30 * time.Minute
	}
	return time.Duration(a.Minutes) * time.Minute
}

func (a AutoBackup) Copies() int {
	if a.Keep == 0 {
		return 50
	}
	return a.Keep
}

type Admin struct {
	User         string `json:"user"`
	PasswordHash string `json:"password_hash"`
}

type Web struct {
	Port int `json:"port"`
	// WANAdmin opens SSH and the web UI on WAN. Off by default.
	WANAdmin bool `json:"wan_admin"`
	// Allow lists the only addresses and networks that may use SSH and the web
	// page, from any side. Empty: as the interfaces say.
	Allow []string `json:"allow,omitempty"`
	// Roam lets a session go on when its address changes.
	Roam bool `json:"roam,omitempty"`
}

// Interface maps a logical role (wan, lan, opt1...) to a Linux device.
type Interface struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Device       string `json:"device"`         // fixed name (wan0, lan0...) bound to MAC by a systemd .link file
	MAC          string `json:"mac"`            // of the card, or empty with Port
	Port         string `json:"port,omitempty"` // ID of the VLAN or bridge it sits on
	Type         string `json:"type"`           // wan | lan | mgmt (admin access only, never the default route)
	Mode         string `json:"mode"`           // external (AiSense does not touch addressing) | static | dhcp | pppoe (WAN only)
	Address      string `json:"address"`
	Gateway      string `json:"gateway"`
	BlockPrivate bool   `json:"block_private"`
	DHCP         DHCP   `json:"dhcp"`
	PPPoE        PPPoE  `json:"pppoe,omitzero"`
	// CloneMAC is shown to the network instead of the card's own MAC, for
	// providers that only accept a registered device. MAC still identifies the card.
	CloneMAC string `json:"clone_mac,omitempty"`
	MSS      int    `json:"mss,omitempty"` // largest IPv4 TCP segment through this interface; 0 is automatic
	MTU      int    `json:"mtu,omitempty"` // of the card; 0 is its default. PPPoE has its own
	// Disabled keeps the settings but takes the interface out of use: no
	// address, and nothing gets in or out.
	Disabled    bool `json:"disabled,omitempty"`
	BlockBogons bool `json:"block_bogons,omitempty"`
	IPv6        IPv6 `json:"ipv6,omitzero"`
	// Health applies to a WAN when there are several.
	Health Health `json:"health,omitzero"`
}

// WireMAC is the MAC address the card uses on the network.
func (n Interface) WireMAC() string {
	if n.CloneMAC != "" {
		return strings.ToLower(n.CloneMAC)
	}
	return strings.ToLower(n.MAC)
}

// EffectiveMSS returns the MSS limit, or 0 for none.
func (n Interface) EffectiveMSS() int {
	if n.MSS != 0 {
		return n.MSS
	}
	if m := n.L3MTU(); m < 1500 {
		return m - 40
	}
	return 0
}

// L3MTU is the largest IP packet the interface carries.
func (n Interface) L3MTU() int {
	switch {
	case n.Mode == "pppoe":
		return n.PPPoE.EffectiveMTU()
	case n.MTU != 0:
		return n.MTU
	}
	return 1500
}

// CardMTU is the MTU to set on the card itself, or 0 for its default. PPPoE
// adds 8 bytes to each packet, so more than 1492 needs a larger frame (RFC 4638).
func (n Interface) CardMTU() int {
	if n.Mode == "pppoe" {
		if m := n.PPPoE.EffectiveMTU(); m > 1492 {
			return m + 8
		}
		return 0
	}
	return n.MTU
}

func (n Interface) validateLink() error {
	if n.CloneMAC != "" {
		m, err := net.ParseMAC(n.CloneMAC)
		if !reMAC.MatchString(n.CloneMAC) || err != nil || m[0]&1 != 0 || m.String() == "00:00:00:00:00:00" {
			return fmt.Errorf("%q cannot be used as a card's MAC address", n.CloneMAC)
		}
		if n.MAC == "" && n.Port == "" || n.Mode == "external" {
			return errors.New("the MAC address can only be changed on a card AiSense manages")
		}
	}
	if n.MTU != 0 && (n.MTU < 576 || n.MTU > 9216) {
		return fmt.Errorf("MTU %d must be between 576 and 9216", n.MTU)
	}
	if n.MTU != 0 && (n.MAC == "" && n.Port == "" || n.Mode == "external") {
		return errors.New("the MTU can only be changed on a card AiSense manages")
	}
	limit := n.L3MTU() - 40
	if n.MSS != 0 && (n.MSS < 536 || n.MSS > limit) {
		return fmt.Errorf("MSS %d must be between 536 and %d", n.MSS, limit)
	}
	return nil
}

type PPPoE struct {
	User     string `json:"user"`
	Password string `json:"password"`
	Service  string `json:"service"`         // empty accepts any
	MTU      int    `json:"mtu"`             // 0 means 1492
	Retry    int    `json:"retry,omitempty"` // seconds before connecting again; 0 is 5

	Description string `json:"description,omitempty"`

	Reset    string `json:"reset,omitempty"`     // connect again on purpose: daily | weekly | monthly
	ResetAt  string `json:"reset_at,omitempty"`  // 04:00
	ResetDay int    `json:"reset_day,omitempty"` // weekday, 0 is Sunday; or day of the month
	Port     string `json:"port,omitempty"`      // card or VLAN chosen for it while WAN does not use it
	OnDemand bool   `json:"on_demand,omitempty"` // connect only when there is traffic
	Idle     int    `json:"idle,omitempty"`      // seconds without traffic before hanging up
	ForceMTU bool   `json:"force_mtu,omitempty"` // use MTU whatever the provider says
}

// PPPDevice is the network device created for PPPoE on the first WAN; see PPPName.
const PPPDevice = "pppoe0"

// L3 is the device that carries IP traffic: the card itself, or the PPP
// device on top of it.
func (n Interface) L3() string {
	if n.Mode == "pppoe" {
		return PPPName(n.ID)
	}
	return n.Device
}

func (p PPPoE) EffectiveMTU() int {
	if p.MTU == 0 {
		return 1492
	}
	return p.MTU
}

const pppoePurpose = "pppoe"

const geoPurpose = "geoip key"

// Seal returns a copy whose passwords are encrypted, for writing to disk.
func (c *Config) Seal() *Config {
	n := c.Clone()
	for i := range n.Interfaces {
		p := &n.Interfaces[i].PPPoE
		p.Password = secret.Seal(pppoePurpose, p.Password)
	}
	for i := range n.Wireless {
		n.Wireless[i].Password = secret.Seal(wifiPurpose, n.Wireless[i].Password)
	}
	for _, s := range n.VPN.secrets() {
		*s = secret.Seal(vpnPurpose, *s)
	}
	n.Blocklists.GeoKey = secret.Seal(geoPurpose, n.Blocklists.GeoKey)
	n.sealDDNS()
	n.sealAuthServers()
	n.HA.Password = "" // no longer used
	n.sealACME()
	for i := range n.OpenVPNClients {
		x := &n.OpenVPNClients[i]
		x.Profile, x.Password = secret.Seal(openvpnPurpose, x.Profile), secret.Seal(openvpnPurpose, x.Password)
	}
	for _, s := range n.IPsec.secrets() {
		*s = secret.Seal(ipsecPurpose, *s)
	}
	for _, s := range n.OpenVPN.secrets() {
		*s = secret.Seal(openvpnPurpose, *s)
	}
	for _, s := range n.Offbox.secrets() {
		*s = secret.Seal(offboxPurpose, *s)
	}
	for _, s := range n.SNMP.secrets() {
		*s = secret.Seal(snmpPurpose, *s)
	}
	for _, s := range n.Notify.secrets() {
		*s = secret.Seal(notifyPurpose, *s)
	}
	return n
}

// Unseal decrypts the passwords in place. One that cannot be decrypted is left
// as it is, so the firewall still starts; Locked reports it.
func (c *Config) Unseal() {
	c.unsealDDNS()
	c.unsealAuthServers()
	c.HA.Password = ""
	c.unsealACME()
	for i := range c.OpenVPNClients {
		x := &c.OpenVPNClients[i]
		for _, k := range []*string{&x.Profile, &x.Password} {
			if s, err := secret.Open(openvpnPurpose, *k); err == nil {
				*k = s
			}
		}
	}
	for _, k := range c.IPsec.secrets() {
		if s, err := secret.Open(ipsecPurpose, *k); err == nil {
			*k = s
		}
	}
	for _, k := range c.OpenVPN.secrets() {
		if s, err := secret.Open(openvpnPurpose, *k); err == nil {
			*k = s
		}
	}
	for _, k := range c.Offbox.secrets() {
		if s, err := secret.Open(offboxPurpose, *k); err == nil {
			*k = s
		}
	}
	for _, k := range c.SNMP.secrets() {
		if s, err := secret.Open(snmpPurpose, *k); err == nil {
			*k = s
		}
	}
	for _, k := range c.Notify.secrets() {
		if s, err := secret.Open(notifyPurpose, *k); err == nil {
			*k = s
		}
	}
	if s, err := secret.Open(geoPurpose, c.Blocklists.GeoKey); err == nil {
		c.Blocklists.GeoKey = s
	}
	for i := range c.Interfaces {
		p := &c.Interfaces[i].PPPoE
		if s, err := OpenPPPoE(p.Password); err == nil {
			p.Password = s
		}
	}
	for i := range c.Wireless {
		if s, err := secret.Open(wifiPurpose, c.Wireless[i].Password); err == nil {
			c.Wireless[i].Password = s
		}
	}
	for _, k := range c.VPN.secrets() {
		if s, err := secret.Open(vpnPurpose, *k); err == nil {
			*k = s
		}
	}
}

func OpenPPPoE(s string) (string, error) { return secret.Open(pppoePurpose, s) }

// Locked reports whether a password or key could not be decrypted.
func (c *Config) Locked() bool {
	return c.PPPoELocked() || c.WiFiLocked() || c.VPN.Locked() || c.OpenVPN.Locked() || c.IPsec.Locked()
}

const wifiPurpose = "wifi password"

func (c *Config) WiFiLocked() bool {
	return slices.ContainsFunc(c.Wireless, func(w Wireless) bool { return secret.Sealed(w.Password) })
}

// FromWAN reports whether a rule on this interface or group sees the Internet.
func (c *Config) FromWAN(id string) bool {
	if g := c.Group(id); g != nil {
		return slices.ContainsFunc(g.Members, c.FromWAN)
	}
	i := c.Iface(id)
	return i != nil && i.Type == "wan"
}

func (c *Config) PPPoELocked() bool {
	return slices.ContainsFunc(c.Interfaces, func(i Interface) bool { return secret.Sealed(i.PPPoE.Password) })
}

func (p PPPoE) validate() error {
	switch p.Reset {
	case "":
	case "daily", "weekly", "monthly":
		if !reClock.MatchString(p.ResetAt) {
			return fmt.Errorf("PPPoE: the time %q must look like 04:00", p.ResetAt)
		}
		if p.Reset == "weekly" && (p.ResetDay < 0 || p.ResetDay > 6) || p.Reset == "monthly" && (p.ResetDay < 1 || p.ResetDay > 28) {
			return errors.New("PPPoE: choose the day for connecting again; of a month, 1 to 28")
		}
	default:
		return fmt.Errorf("PPPoE: invalid schedule %q", p.Reset)
	}
	if p.OnDemand && (p.Idle < 30 || p.Idle > 86400) {
		return fmt.Errorf("PPPoE: the time without traffic must be between 30 and 86400 seconds, not %d", p.Idle)
	}
	if err := plainText("description", p.Description); err != nil {
		return err
	}
	if p.Retry != 0 && (p.Retry < 2 || p.Retry > 3600) {
		return fmt.Errorf("PPPoE: the time before connecting again must be between 2 and 3600 seconds, not %d", p.Retry)
	}
	for _, f := range []struct {
		name, v  string
		optional bool
	}{{"user name", p.User, false}, {"password", p.Password, false}, {"service name", p.Service, true}} {
		if f.v == "" && !f.optional {
			return fmt.Errorf("PPPoE is missing the %s", f.name)
		}
		if len(f.v) > 128 && !secret.Sealed(f.v) {
			return fmt.Errorf("PPPoE: the %s is longer than 128 characters", f.name)
		}
		for _, r := range f.v {
			if r < 0x20 || r == 0x7f {
				return fmt.Errorf("PPPoE: the %s contains control characters", f.name)
			}
		}
	}
	if m := p.EffectiveMTU(); m < 576 || m > 1500 {
		return fmt.Errorf("PPPoE: MTU %d must be between 576 and 1500", m)
	}
	return nil
}

type DHCP struct {
	Enabled bool          `json:"enabled"`
	Start   string        `json:"start"`
	End     string        `json:"end"`
	Lease   string        `json:"lease"`
	Static  []StaticLease `json:"static"`
	// KnownOnly answers only the machines with a fixed address; Blocked are
	// the hardware addresses that never get one.
	KnownOnly bool `json:"known_only,omitempty"`
	// Enforce lets nothing through from the others either, so that an address
	// typed in by hand, or a changed hardware address, does not help.
	Enforce bool     `json:"enforce,omitempty"`
	Blocked []string `json:"blocked,omitempty"`
	// BlockedIPs are addresses of this LAN that nothing goes through from.
	BlockedIPs []string `json:"blocked_ips,omitempty"`

	// Empty: this firewall is the gateway and answers DNS.
	Gateway string   `json:"gateway,omitempty"`
	DNS     []string `json:"dns,omitempty"`
	Domain  string   `json:"domain,omitempty"` // empty: that of the DNS settings
}

type StaticLease struct {
	MAC  string `json:"mac"`
	IP   string `json:"ip"`
	Name string `json:"name"`
}

type Alias struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // address | port
	Values      []string `json:"values"`
	Description string   `json:"description"`
}

// Rule is evaluated on traffic entering Interface, first match wins.
// Src/Dst accept: any | self | <iface>:net | <iface>:addr | IP | CIDR | @alias
// Ports accept:   "" | 443 | 8000-8100 | 80,443 | @alias
type Rule struct {
	Limits
	ID        string `json:"id"`
	Enabled   bool   `json:"enabled"`
	Interface string `json:"interface"`
	Action    string `json:"action"`           // pass | block | reject
	Proto     string `json:"proto"`            // any | tcp | udp | tcp/udp | icmp
	Family    string `json:"family,omitempty"` // 4 | 6; "" is both, as far as the addresses allow
	Src       string `json:"src"`
	SrcPort   string `json:"src_port"`
	Dst       string `json:"dst"`
	DstPort   string `json:"dst_port"`
	// SrcNot and DstNot turn an end round: everyone or everything but it.
	SrcNot      bool   `json:"src_not,omitempty"`
	DstNot      bool   `json:"dst_not,omitempty"`
	Log         bool   `json:"log"`
	Description string `json:"description"`
	// Gateway sends what a "pass" rule lets through by one WAN or gateway group
	// (its ID) instead of the default way. If that does not work, the default
	// way is used after all, unless GatewayStrict is set.
	Gateway       string `json:"gateway,omitempty"`
	GatewayStrict bool   `json:"gateway_strict,omitempty"`
	Schedule      string `json:"schedule,omitempty"` // counts only then
	// Cut ends the open connections a block or reject rule speaks of, when the
	// rule is put in. Without it they go on until they are closed.
	Cut bool `json:"cut,omitempty"`
	// A floating rule (Interface "float") counts on several interfaces, all
	// when none is named, before their own rules. Out turns it around: it
	// counts for what leaves through them, AiSense's own traffic included.
	Ifaces []string `json:"ifaces,omitempty"`
	Out    bool     `json:"out,omitempty"`
	// Shared marks a rule that other places take, see SiteSync.
	Shared bool `json:"shared,omitempty"`
}

// Offload turns off work the network cards do themselves; some do it wrong.
type Offload struct {
	Checksum bool `json:"no_checksum,omitempty"`
	TSO      bool `json:"no_tso,omitempty"`
	LRO      bool `json:"no_lro,omitempty"`
}

// Floating is the Interface of a floating rule.
const Floating = "float"

// RuleFromWAN tells whether a rule speaks of traffic coming in from a WAN.
func (c *Config) RuleFromWAN(r Rule) bool {
	if r.Interface != Floating {
		return c.FromWAN(r.Interface)
	}
	return !r.Out && (len(r.Ifaces) == 0 || slices.ContainsFunc(r.Ifaces, c.FromWAN))
}

// Limits cap what one rule or port forward lets in; 0 is no cap.
type Limits struct {
	MaxConn   int `json:"max_conn,omitempty"`     // connections at once, all together
	PerSource int `json:"max_src_conn,omitempty"` // connections at once from one address
	PerMinute int `json:"max_src_rate,omitempty"` // new ones a minute from one address
}

func (l Limits) check() error {
	for _, n := range []int{l.MaxConn, l.PerSource, l.PerMinute} {
		if n < 0 || n > 1000000 {
			return errors.New("a limit on connections is 0 to 1000000")
		}
	}
	return nil
}

type PortForward struct {
	Limits
	ID         string `json:"id"`
	Enabled    bool   `json:"enabled"`
	Interface  string `json:"interface"`
	Proto      string `json:"proto"` // tcp | udp | tcp/udp
	Src        string `json:"src"`
	Port       string `json:"port"`
	Target     string `json:"target"`
	TargetPort string `json:"target_port"`
	// To is the virtual IP the forward is for; "" is every address of the interface.
	To string `json:"to,omitempty"`
	// Reflection lets the machines inside use the outside address too.
	Reflection  bool   `json:"reflection,omitempty"`
	Description string `json:"description"`
}

var (
	reSource  = regexp.MustCompile(`^([a-zA-Z0-9\-]{1,39}/[a-zA-Z0-9._\-]{1,100}|https://[a-zA-Z0-9._\-]+(:[0-9]{1,5})?/[a-zA-Z0-9._~/?=&%\-]*)$`)
	reClock   = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	reIfaceID = regexp.MustCompile(`^[a-z][a-z0-9]{0,11}$`)
	reDevice  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.\-]{0,14}$`)
	reAlias   = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{0,30}$`)
	reID      = regexp.MustCompile(`^[a-z0-9]{1,16}$`)
	reHost    = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?$`)
	reMAC     = regexp.MustCompile(`^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$`)
	reLease   = regexp.MustCompile(`^[1-9][0-9]{0,4}[mh]$`)
)

func NewID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Default builds the first configuration from the interfaces chosen in setup.
func Default(ifaces []Interface) *Config {
	c := &Config{
		Version: 1, Hostname: "aisense",
		Admin: Admin{User: "admin"}, Web: Web{Port: 8443},
		DNS:          DNS{Upstreams: []string{"1.1.1.1", "9.9.9.9"}},
		LogDefault:   true,
		UpdateSource: OfficialSource,        // new versions are told of, and installed on request
		Logs:         LogSettings{Days: 30}, // nobody comes to a firewall to clear them out
		Interfaces:   ifaces,
		Rules: []Rule{{ID: NewID(), Enabled: true, Interface: "lan", Action: "pass", Proto: "any",
			Src: "lan:net", Dst: "any", Description: "Default: LAN can go anywhere"}},
	}
	c.Normalize()
	return c
}

// Normalize replaces nil slices so that JSON never contains null lists.
func (c *Config) Normalize() {
	if c.Interfaces == nil {
		c.Interfaces = []Interface{}
	}
	if c.Aliases == nil {
		c.Aliases = []Alias{}
	}
	if c.Rules == nil {
		c.Rules = []Rule{}
	}
	if c.PortForwards == nil {
		c.PortForwards = []PortForward{}
	}
	if c.DNS.Upstreams == nil {
		c.DNS.Upstreams = []string{}
	}
	for i := range c.Interfaces {
		c.Interfaces[i].IPv6.convert()
		if c.Interfaces[i].DHCP.Static == nil {
			c.Interfaces[i].DHCP.Static = []StaticLease{}
		}
	}
	c.nameCards()
	for i := range c.Aliases {
		if c.Aliases[i].Values == nil {
			c.Aliases[i].Values = []string{}
		}
	}
}

func (c *Config) Clone() *Config {
	b, _ := json.Marshal(c)
	var n Config
	json.Unmarshal(b, &n)
	return &n
}

func (c *Config) Equal(o *Config) bool {
	// Through a copy, as saved settings are read: an empty list in a part that is
	// otherwise empty says the same as no part at all.
	a, _ := json.Marshal(c.Clone().Clone())
	b, _ := json.Marshal(o.Clone().Clone())
	return bytes.Equal(a, b)
}

func Parse(b []byte) (*Config, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var c Config
	if err := d.Decode(&c); err != nil {
		return nil, fmt.Errorf("the configuration could not be read: %w", err)
	}
	c.Normalize()
	c.moveLists()
	if c.NAT.OldReflection {
		c.NAT.OldReflection = false
		for i := range c.PortForwards {
			c.PortForwards[i].Reflection = true
		}
		for i := range c.NAT.OneToOne {
			c.NAT.OneToOne[i].Reflection = true
		}
	}
	return &c, nil
}

func (c *Config) Iface(id string) *Interface {
	if c == nil {
		return nil
	}
	for i := range c.Interfaces {
		if c.Interfaces[i].ID == id {
			return &c.Interfaces[i]
		}
	}
	return nil
}

func (c *Config) Alias(name string) *Alias {
	for i := range c.Aliases {
		if c.Aliases[i].Name == name {
			return &c.Aliases[i]
		}
	}
	return nil
}

// AdminInterfaces returns the interfaces on which SSH and the web UI are
// always reachable, whatever the rules say (anti-lockout).
func (c *Config) AdminInterfaces() []Interface {
	var out []Interface
	for _, i := range c.Interfaces {
		if i.ID == "lan" || i.Type == "mgmt" || (i.Type == "wan" && c.Web.WANAdmin) {
			out = append(out, i)
		}
	}
	return out
}

func plainText(field, s string) error {
	if len(s) > 200 {
		return fmt.Errorf("%s is longer than 200 characters", field)
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%s contains control characters", field)
		}
	}
	return nil
}

func (c *Config) Validate() error {
	if m := c.AutoBackup.Minutes; m != 0 && (m < 5 || m > 10080) {
		return fmt.Errorf("the time between automatic backups must be between 5 minutes and 7 days, not %d minutes", m)
	}
	if n := c.Watchdog.Seconds; n != 0 && (n < 10 || n > 3600) {
		return fmt.Errorf("the time between service checks must be between 10 and 3600 seconds, not %d", n)
	}
	if len(c.Web.Allow) > 100 {
		return errors.New("too many addresses that may administer: use networks")
	}
	for _, a := range c.Web.Allow {
		if _, err := ParseAddress(a); err != nil {
			return fmt.Errorf("addresses that may administer: %w", err)
		}
	}
	if err := c.validateSSH(); err != nil {
		return err
	}
	if err := c.Protect.validate(); err != nil {
		return err
	}
	if c.Blocklists.Page {
		for _, x := range c.Interfaces {
			if n, err := netip.ParsePrefix(x.Address); err == nil && n.Masked().Contains(netip.MustParseAddr(BlockIP)) {
				return fmt.Errorf("the block page uses %s, which is inside the network of %s", BlockIP, x.Name)
			}
		}
	}
	if err := c.validateACME(); err != nil {
		return err
	}
	if err := c.validateUPS(); err != nil {
		return err
	}
	if err := c.validateIGMP(); err != nil {
		return err
	}
	if err := c.validateOpenVPNClients(); err != nil {
		return err
	}
	if c.MaxStates != 0 && (c.MaxStates < 4096 || c.MaxStates > 16<<20) {
		return fmt.Errorf("open connections: between 4096 and 16777216, or empty")
	}
	if err := c.validateLogs(); err != nil {
		return err
	}
	if err := c.validateIPsec(); err != nil {
		return err
	}
	if err := c.Offbox.validate(); err != nil {
		return err
	}
	if err := c.validateOpenVPN(); err != nil {
		return err
	}
	if err := c.validateNotify(); err != nil {
		return err
	}
	if err := c.validateCron(); err != nil {
		return err
	}
	if err := c.validateSNMP(); err != nil {
		return err
	}
	if err := c.validateUPnP(); err != nil {
		return err
	}
	if err := c.validateVirtualIPs(); err != nil {
		return err
	}
	if err := c.validateLimits(); err != nil {
		return err
	}
	if err := c.validateSchedules(); err != nil {
		return err
	}
	if err := c.Site.validate(); err != nil {
		return err
	}
	if err := c.validateHA(); err != nil {
		return err
	}
	if err := c.validatePPPoEServer(); err != nil {
		return err
	}
	if err := c.validatePortal(); err != nil {
		return err
	}
	if err := c.validateAuthServers(); err != nil {
		return err
	}
	if err := c.validateDDNS(); err != nil {
		return err
	}
	if err := c.validateGuests(); err != nil {
		return err
	}
	if err := c.validateLimited(); err != nil {
		return err
	}
	if err := c.validateWake(); err != nil {
		return err
	}
	if err := c.validateShaper(); err != nil {
		return err
	}
	if err := c.Time.validate(); err != nil {
		return err
	}
	if err := c.Blocklists.validate(); err != nil {
		return err
	}
	if k := c.AutoBackup.Keep; k != 0 && (k < 5 || k > 500) {
		return fmt.Errorf("the number of automatic backups to keep must be between 5 and 500, not %d", k)
	}
	if !reHost.MatchString(c.Hostname) {
		return fmt.Errorf("invalid hostname %q", c.Hostname)
	}
	if c.Admin.User == "" || !reAlias.MatchString(c.Admin.User) {
		return fmt.Errorf("invalid admin name")
	}
	if c.Web.Port < 1 || c.Web.Port > 65535 || c.Web.Port == 22 {
		return fmt.Errorf("invalid web port %d", c.Web.Port)
	}
	if w, l := c.Iface("wan"), c.Iface("lan"); w == nil || l == nil || w.Type != "wan" || l.Type != "lan" {
		return fmt.Errorf("both a wan and a lan interface are required")
	}
	ids, devs, macs, ruleIDs := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for i := range c.Interfaces {
		n := &c.Interfaces[i]
		if !reIfaceID.MatchString(n.ID) || ids[n.ID] {
			return fmt.Errorf("interface ID %q is invalid or duplicated", n.ID)
		}
		if !reDevice.MatchString(n.Device) || n.Device == "lo" || slices.Contains(PPPNames(), n.Device) || n.Device == VPNDevice || devs[n.Device] {
			return fmt.Errorf("interface %s: device %q is invalid or duplicated", n.ID, n.Device)
		}
		if n.MAC != "" && (!reMAC.MatchString(n.MAC) || macs[strings.ToLower(n.MAC)]) {
			return fmt.Errorf("interface %s: MAC %q is invalid or duplicated", n.ID, n.MAC)
		}
		ids[n.ID], devs[n.Device] = true, true
		if n.MAC != "" {
			macs[strings.ToLower(n.MAC)] = true
		}
		if err := n.validate(); err != nil {
			return fmt.Errorf("interface %s: %w", n.ID, err)
		}
		if err := n.validateLink(); err != nil {
			return fmt.Errorf("interface %s: %w", n.ID, err)
		}
	}
	if !slices.ContainsFunc(c.Interfaces, func(n Interface) bool { return !n.Disabled && n.Type != "wan" }) {
		return errors.New("at least one LAN or management interface must stay on, or nobody could reach this page")
	}
	for _, n := range c.Interfaces {
		for _, o := range c.Interfaces {
			if n.CloneMAC != "" && n.ID != o.ID && (strings.EqualFold(n.CloneMAC, o.MAC) || n.WireMAC() == o.WireMAC()) {
				return fmt.Errorf("interface %s: MAC %q is already used by interface %s", n.ID, n.CloneMAC, o.ID)
			}
		}
	}
	for i := range c.Interfaces {
		if err := c.Interfaces[i].validateIPv6(); err != nil {
			return fmt.Errorf("interface %s: %w", c.Interfaces[i].ID, err)
		}
	}
	if err := c.validateRouting(); err != nil {
		return err
	}
	if err := c.validateNetworks6(); err != nil {
		return err
	}
	if err := c.validateRelays(); err != nil {
		return err
	}
	if err := c.validatePorts(); err != nil {
		return err
	}
	if err := c.DNS.validate(); err != nil {
		return err
	}
	names := map[string]bool{}
	for _, a := range c.Aliases {
		if !reAlias.MatchString(a.Name) || names[a.Name] {
			return fmt.Errorf("alias name %q is invalid or duplicated", a.Name)
		}
		names[a.Name] = true
		if err := plainText("alias description", a.Description); err != nil {
			return err
		}
		for _, v := range a.Values {
			switch a.Type {
			case "address":
				if _, err := ParseAddress(v); err != nil && !IsHostName(v) {
					return fmt.Errorf("alias %s: %w", a.Name, err)
				}
			case "port":
				if err := checkPortItem(v); err != nil {
					return fmt.Errorf("alias %s: %w", a.Name, err)
				}
			default:
				return fmt.Errorf("alias %s: invalid type %q", a.Name, a.Type)
			}
		}
		if a.Type != "address" && a.Type != "port" {
			return fmt.Errorf("alias %s: invalid type %q", a.Name, a.Type)
		}
	}
	for _, r := range c.Rules {
		if !reID.MatchString(r.ID) || ruleIDs[r.ID] {
			return fmt.Errorf("rule ID %q is invalid or duplicated", r.ID)
		}
		ruleIDs[r.ID] = true
		err := r.Limits.check()
		if err == nil {
			err = c.validateRule(r)
		}
		if err != nil {
			return fmt.Errorf("rule %q (%s): %w", r.Description, r.ID, err)
		}
	}
	for _, p := range c.PortForwards {
		if !reID.MatchString(p.ID) || ruleIDs[p.ID] {
			return fmt.Errorf("port forward ID %q is invalid or duplicated", p.ID)
		}
		ruleIDs[p.ID] = true
		if err := p.Limits.check(); err != nil {
			return fmt.Errorf("port forward %q: %w", p.Description, err)
		}
		if err := c.validateForward(p); err != nil {
			return fmt.Errorf("port forward %q (%s): %w", p.Description, p.ID, err)
		}
	}
	if s := c.UpdateSource; s != "" && !reSource.MatchString(s) {
		return fmt.Errorf("update server: %q is neither owner/repository nor an https address", s)
	}
	if s := c.PluginCatalog; s != "" && !reSource.MatchString(s) {
		return errors.New("plugin list: enter owner/repository of GitHub or an https address")
	}
	if err := c.validateAdvanced(); err != nil {
		return err
	}
	if err := c.validateNAT(); err != nil {
		return err
	}
	return c.validateVPN()
}

func (n *Interface) validate() error {
	if err := plainText("name", n.Name); err != nil {
		return err
	}
	if n.Type != "wan" && n.Type != "lan" && n.Type != "mgmt" {
		return fmt.Errorf("invalid type %q", n.Type)
	}
	var pfx netip.Prefix
	switch n.Mode {
	case "external", "dhcp":
	case "pppoe":
		if n.Type != "wan" {
			return fmt.Errorf("PPPoE can only be used on WAN")
		}
		if err := n.PPPoE.validate(); err != nil {
			return err
		}
	case "static":
		p, err := netip.ParsePrefix(n.Address)
		if err != nil || !p.Addr().Is4() {
			return fmt.Errorf("static address %q must look like 192.168.1.1/24", n.Address)
		}
		pfx = p
	default:
		return fmt.Errorf("invalid address mode %q", n.Mode)
	}
	if n.Gateway != "" && !isAddr(n.Gateway) {
		return fmt.Errorf("invalid gateway %q", n.Gateway)
	}
	if !n.DHCP.Enabled {
		return nil
	}
	if n.Type != "lan" {
		return fmt.Errorf("the DHCP server can only be turned on for a LAN")
	}
	if n.Mode != "static" {
		return fmt.Errorf("the DHCP server needs an interface with a static address")
	}
	s, e1 := netip.ParseAddr(n.DHCP.Start)
	e, e2 := netip.ParseAddr(n.DHCP.End)
	if e1 != nil || e2 != nil || !pfx.Contains(s) || !pfx.Contains(e) || e.Less(s) {
		return fmt.Errorf("the DHCP range %s–%s is not inside %s", n.DHCP.Start, n.DHCP.End, pfx.Masked())
	}
	if !reLease.MatchString(n.DHCP.Lease) {
		return fmt.Errorf("invalid lease time %q (for example 12h or 30m)", n.DHCP.Lease)
	}
	d := n.DHCP
	if a, err := netip.ParseAddr(d.Gateway); d.Gateway != "" && (err != nil || !pfx.Contains(a)) {
		return fmt.Errorf("DHCP gateway %q is not an address in %s", d.Gateway, pfx.Masked())
	}
	if len(d.DNS) > 4 {
		return errors.New("DHCP can hand out at most 4 DNS servers")
	}
	for _, x := range d.DNS {
		if a, err := netip.ParseAddr(x); x != "" && (err != nil || !a.Is4()) {
			return fmt.Errorf("DHCP: %q is not an IPv4 address", x)
		}
	}
	if slices.Contains(d.DNS, "") {
		return errors.New("DHCP: an empty DNS server")
	}
	if d.Domain != "" && !isName(d.Domain) {
		return fmt.Errorf("DHCP: %q is not a domain name", d.Domain)
	}
	for _, m := range d.Blocked {
		if !reMAC.MatchString(m) {
			return fmt.Errorf("DHCP: %q is not a MAC address", m)
		}
	}
	for _, a := range d.BlockedIPs {
		if ip, err := netip.ParseAddr(a); err != nil || !ip.Is4() {
			return fmt.Errorf("DHCP: blocked address %q is not an IPv4 address", a)
		}
	}
	// With nobody listed this would cut off the whole network.
	if d.Enforce && len(n.DHCP.Static) == 0 {
		return errors.New("DHCP: give a machine a fixed IP first, or nobody gets through")
	}
	for _, l := range n.DHCP.Static {
		ip, err := netip.ParseAddr(l.IP)
		if err != nil || !pfx.Contains(ip) || !reMAC.MatchString(l.MAC) || (l.Name != "" && !reHost.MatchString(l.Name)) {
			return fmt.Errorf("invalid fixed IP entry %s/%s/%s", l.MAC, l.IP, l.Name)
		}
	}
	return nil
}

func (c *Config) validateRule(r Rule) error {
	if err := plainText("description", r.Description); err != nil {
		return err
	}
	switch {
	case r.Interface == Floating:
		for _, id := range r.Ifaces {
			if c.Iface(id) == nil {
				return fmt.Errorf("interface %q does not exist", id)
			}
		}
		if r.Gateway != "" {
			return errors.New("a floating rule cannot choose a gateway")
		}
	case r.Interface != PPPoERules && c.Iface(r.Interface) == nil && c.Group(r.Interface) == nil:
		return fmt.Errorf("interface %q does not exist", r.Interface)
	case len(r.Ifaces) > 0 || r.Out:
		return errors.New("only a floating rule has several interfaces or a direction")
	}
	if r.Cut && (r.Action == "pass" || r.Out) {
		return errors.New("only a block or reject rule for incoming traffic can cut open connections")
	}
	if err := c.checkGateway(r.Gateway); err != nil {
		return err
	}
	if r.Gateway != "" && (r.Action != "pass" || r.Interface == PPPoERules || c.isWAN(r.Interface)) {
		return errors.New("a gateway can only be chosen for a rule that lets traffic from a local network through")
	}
	if r.Gateway == "" && r.GatewayStrict {
		return errors.New("choose the gateway that must be used")
	}
	switch r.Action {
	case "pass", "block", "reject":
	default:
		return fmt.Errorf("invalid action %q", r.Action)
	}
	switch r.Proto {
	case "any", "icmp":
		if r.SrcPort != "" || r.DstPort != "" {
			return fmt.Errorf("ports can only be used with tcp, udp or tcp/udp")
		}
	case "tcp", "udp", "tcp/udp":
	default:
		return fmt.Errorf("invalid protocol %q", r.Proto)
	}
	ends := []string{r.Src, r.Dst}
	if _, byMAC := ParseMACs(r.Src); byMAC {
		// The address of a card is known only where its frames come in.
		if r.Out || r.Interface == PPPoERules || c.isWAN(r.Interface) {
			return errors.New("a source given by MAC address works only for traffic coming in from a local network")
		}
		ends = ends[1:]
	}
	for _, e := range ends {
		if err := c.checkEndpoint(e); err != nil {
			return err
		}
	}
	if r.Src == "self" && !r.Out {
		return fmt.Errorf("the source cannot be this firewall, because rules apply to incoming traffic")
	}
	if r.SrcNot && r.Src == "any" || r.DstNot && r.Dst == "any" {
		return fmt.Errorf("\"everything but\" needs a machine or a network to leave out")
	}
	sf, df := c.families(r.Src), c.families(r.Dst)
	if r.SrcNot {
		sf = V4 | V6
	}
	if r.DstNot {
		df = V4 | V6
	}
	if sf&df == 0 {
		return fmt.Errorf("source and destination are not both IPv4 or both IPv6")
	}
	switch r.Family {
	case "":
	case "4", "6":
		want := V4
		if r.Family == "6" {
			want = V6
		}
		if sf&df&want == 0 {
			return fmt.Errorf("the source or destination has no IPv%s address", r.Family)
		}
	default:
		return fmt.Errorf("invalid address family %q", r.Family)
	}
	for _, p := range []string{r.SrcPort, r.DstPort} {
		if err := c.checkPorts(p); err != nil {
			return err
		}
	}
	return nil
}

func (c *Config) validateForward(p PortForward) error {
	if err := plainText("description", p.Description); err != nil {
		return err
	}
	if c.Iface(p.Interface) == nil {
		return fmt.Errorf("interface %q does not exist", p.Interface)
	}
	if p.Proto != "tcp" && p.Proto != "udp" && p.Proto != "tcp/udp" {
		return fmt.Errorf("invalid protocol %q", p.Proto)
	}
	if err := c.checkEndpoint(p.Src); err != nil {
		return err
	}
	if p.Src == "self" || c.families(p.Src)&V4 == 0 {
		return fmt.Errorf("source %q is not valid for an IPv4 port forward", p.Src)
	}
	t, err := netip.ParseAddr(p.Target)
	if err != nil || !t.Is4() {
		return fmt.Errorf("target %q must be an IPv4 address", p.Target)
	}
	if err := checkPortItem(p.Port); err != nil {
		return err
	}
	if p.TargetPort == "" {
		return nil
	}
	if strings.Contains(p.Port, "-") {
		return fmt.Errorf("with a port range, leave the target port empty (ports stay the same)")
	}
	if _, err := parsePort(p.TargetPort); err != nil {
		return err
	}
	return nil
}

func isAddr(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Zone() == ""
}

// ParseAddress parses an IP or CIDR into a masked prefix.
func ParseAddress(s string) (netip.Prefix, error) {
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Masked(), nil
	}
	if a, err := netip.ParseAddr(s); err == nil && a.Zone() == "" && !a.Is4In6() {
		return netip.PrefixFrom(a, a.BitLen()), nil
	}
	return netip.Prefix{}, fmt.Errorf("%q is not a valid IP address or network", s)
}

// SplitIfaceRef splits "lan:net" / "wan:addr".
func SplitIfaceRef(s string) (id, kind string, ok bool) {
	id, kind, ok = strings.Cut(s, ":")
	if !ok || (kind != "net" && kind != "addr") {
		return "", "", false
	}
	return id, kind, true
}

func (c *Config) checkEndpoint(s string) error {
	if s == "any" || s == "self" {
		return nil
	}
	if n, ok := strings.CutPrefix(s, "@"); ok {
		if a := c.Alias(n); a == nil || a.Type != "address" {
			return fmt.Errorf("address alias %q does not exist", n)
		}
		return nil
	}
	if id, _, ok := SplitIfaceRef(s); ok && (c.Iface(id) != nil || c.Group(id) != nil) {
		return nil
	}
	_, err := ParseAddress(s)
	return err
}

const (
	V4 = 1
	V6 = 2
)

// families reports which IP versions an endpoint can match.
func (c *Config) families(s string) int {
	if p, err := ParseAddress(s); err == nil {
		if p.Addr().Is4() {
			return V4
		}
		return V6
	}
	return V4 | V6
}

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != s {
		return 0, fmt.Errorf("invalid port %q", s)
	}
	return n, nil
}

func checkPortItem(s string) error {
	a, b, isRange := strings.Cut(s, "-")
	x, err := parsePort(a)
	if err != nil || !isRange {
		return err
	}
	y, err := parsePort(b)
	if err != nil {
		return err
	}
	if y <= x {
		return fmt.Errorf("port range %q is reversed", s)
	}
	return nil
}

func (c *Config) checkPorts(s string) error {
	if s == "" {
		return nil
	}
	if n, ok := strings.CutPrefix(s, "@"); ok {
		if a := c.Alias(n); a == nil || a.Type != "port" {
			return fmt.Errorf("port alias %q does not exist", n)
		}
		return nil
	}
	for _, p := range strings.Split(s, ",") {
		if err := checkPortItem(p); err != nil {
			return err
		}
	}
	return nil
}

// Warnings lists risky but legal settings. It is deterministic, so the UI can
// show it next to an AI proposal without relying on the model's own judgement.
func (c *Config) Warnings() []string {
	var out []string
	for _, r := range c.Rules {
		if !r.Enabled || !c.RuleFromWAN(r) || r.Action != "pass" {
			continue
		}
		if r.Src == "any" && (r.Dst == "any" || r.DstPort == "") && r.Proto != "icmp" {
			out = append(out, fmt.Sprintf("Rule %q opens WAN to every source without limiting destination or port.", r.Description))
		} else if r.Src == "any" && r.Proto != "icmp" {
			out = append(out, fmt.Sprintf("Rule %q lets the whole Internet reach port %s.", r.Description, r.DstPort))
		}
	}
	for _, p := range c.PortForwards {
		if i := c.Iface(p.Interface); p.Enabled && p.Src == "any" && i != nil && i.Type == "wan" {
			out = append(out, fmt.Sprintf("Port forward %q exposes %s:%s to the whole Internet.", p.Description, p.Target, p.Port))
		}
	}
	if c.Web.WANAdmin {
		out = append(out, "SSH and the admin page are open on WAN.")
	}
	return out
}

// OfficialSource is where new versions of AiSense are published.
const OfficialSource = "vanthoi/AiSense"

// ReleaseSource is where to ask for new versions. The page has no setting for
// it, so a configuration from before it existed asks the official place too.
func (c *Config) ReleaseSource() string {
	if c.UpdateSource == "" {
		return OfficialSource
	}
	return c.UpdateSource
}
