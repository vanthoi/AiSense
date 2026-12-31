// Command aisense is the AiSense firewall daemon and its setup tool.
package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"aisense/internal/activity"
	"aisense/internal/ai"
	"aisense/internal/announce"
	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/cron"
	"aisense/internal/ddns"
	"aisense/internal/deps"
	"aisense/internal/diag"
	"aisense/internal/dnslog"
	"aisense/internal/engine"
	"aisense/internal/gateway"
	"aisense/internal/guard"
	"aisense/internal/heartbeat"
	"aisense/internal/i18n"
	"aisense/internal/letsencrypt"
	"aisense/internal/linktime"
	"aisense/internal/metrics"
	"aisense/internal/netlog"
	"aisense/internal/nic"
	"aisense/internal/notify"
	"aisense/internal/ping"
	"aisense/internal/plugin"
	"aisense/internal/pppoe"
	"aisense/internal/relay"
	"aisense/internal/rescue"
	"aisense/internal/secret"
	"aisense/internal/selfupdate"
	"aisense/internal/sysinfo"
	"aisense/internal/syslog"
	"aisense/internal/trace"
	"aisense/internal/update"
	devuse "aisense/internal/usage"
	"aisense/internal/users"
	"aisense/internal/web"
)

var version = "dev"

const coreSocket = "/run/aisense/core.sock"

const usage = `AiSense %s - a firewall for Ubuntu

  aisense setup [flags]   Assign network cards, tie their names to MAC addresses, write the configuration (see: aisense setup -h)
  aisense nics            List network cards and check that there are at least 2
  aisense check           Check the packages and system components AiSense needs
  aisense serve           Run the service (started by systemd)
  aisense web             Run the admin page without root (started by systemd)
  aisense log [-h]        Show the log of all parts, with the place in the source each line comes from
  aisense plugin check|pack <directory|file>   Check or package a plugin by the plugin standard
  aisense passwd          Reset the admin password
  aisense admin-any       Let every address administer again (empties the list)
  aisense version

Set AISENSE_LANG=vi for Vietnamese.
`

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		fmt.Printf(usage, version)
		os.Exit(2)
	}
	var err error
	switch args := os.Args[2:]; os.Args[1] {
	case "serve":
		trace.Setup()
		err = serve(args)
	case "log":
		err = showLog(args)
	case "web": // the admin page, as a user without rights
		trace.Setup()
		err = page(args)
	case "firewall": // run by systemd before the network comes up
		trace.Setup()
		p := engine.DefaultPaths()
		fs := flag.NewFlagSet("firewall", flag.ContinueOnError)
		fs.StringVar(&p.Config, "config", p.Config, "configuration file")
		fs.StringVar(&p.State, "state", p.State, "state directory")
		if err = fs.Parse(args); err == nil {
			err = engine.Boot(p, engine.Exec)
		}
	case "setup":
		err = setup(args)
	case "access":
		err = access()
	case "nics":
		err = nics()
	case "check":
		err = check(args)
	case "pppoe":
		trace.Setup()
		err = dial(args)
	case "ha-state":
		err = haState(args)
	case "pppoe-server":
		trace.Setup()
		err = dialIn(args)
	case "plugin":
		err = pluginTool(args)
	case "ovpn-auth": // run by OpenVPN for a user with a password
		err = ovpnAuthCommand(args)
	case "passwd":
		err = passwd()
	case "admin-any": // at the screen of the machine, when the list shut everybody out
		err = adminAny()
	case "translate": // for the install scripts
		fmt.Println(i18n.T(strings.Join(os.Args[2:], " ")))
	case "health": // for update.sh
		err = health(args)
	case "release-key": // for "make release"
		var pub string
		if len(args) != 1 {
			err = errors.New("usage: aisense release-key FILE")
		} else if pub, err = selfupdate.Key(args[0]); err == nil {
			fmt.Println(pub)
		}
	case "release-sign":
		if len(args) != 2 {
			err = errors.New("usage: aisense release-sign KEYFILE PACKAGE")
		} else {
			err = selfupdate.Sign(args[0], args[1])
		}
	case "version":
		fmt.Println(version)
	default:
		fmt.Printf(usage, version)
		os.Exit(2)
	}
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		// Not by the journal: it may lose the last line of a program that ends.
		fmt.Fprintln(os.Stderr, i18n.T(fmt.Sprintf("Error: %v", err)))
		os.Exit(1)
	}
}

// say prints in the user's language.
func say(format string, args ...any) { fmt.Print(i18n.T(fmt.Sprintf(format, args...))) }

func sayln(s string) { fmt.Println(i18n.T(s)) }

func nics() error {
	cards, err := nic.Detect()
	if err != nil {
		return err
	}
	printCards(cards)
	_, err = nic.Usable(cards)
	return err
}

// check reports missing system components. The installer uses "--missing" and
// "--packages", which print bare package names.
func check(args []string) error {
	if slices.Contains(args, "--apt-busy") { // the installer waits for it
		if rescue.Busy() {
			fmt.Println("busy")
		}
		return nil
	}
	missing := deps.Check()
	if slices.Contains(args, "--available") { // after "apt-get update"
		missing = deps.Unavailable()
	}
	switch {
	case slices.Contains(args, "--packages"):
		fmt.Println(strings.Join(deps.Packages(), "\n"))
		return nil
	case slices.Contains(args, "--missing"):
		var p []string
		for _, m := range missing {
			if !slices.Contains(p, m.Package) {
				p = append(p, m.Package)
			}
		}
		if len(p) > 0 {
			fmt.Println(strings.Join(p, "\n"))
		}
		return nil
	}
	for _, m := range missing {
		say("  MISSING  %s (package %s)\n", m.What, m.Package)
	}
	if !deps.PPPoE() {
		sayln("  Note: the kernel has no PPPoE driver. Only needed if WAN uses PPPoE: sudo apt install linux-modules-extra-$(uname -r)")
	}
	if len(missing) > 0 {
		return fmt.Errorf("%d system components are missing", len(missing))
	}
	sayln("  All system components are present.")
	return nil
}

// dial runs the PPPoE client. It is a separate service so that restarting the
// web UI does not drop the Internet connection.
func dial(args []string) error {
	path := engine.DefaultPaths().PPPoE
	if len(args) > 0 {
		path = args[0]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	hup, again := make(chan os.Signal, 1), make(chan struct{}, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			again <- struct{}{}
		}
	}()
	go heartbeat.Run(ctx, func() bool { return true })
	return pppoe.RunAll(ctx, func() ([]pppoe.Config, error) { return connections(path) }, again)
}

// dialIn runs the PPPoE server, a service of its own like the client.
func dialIn(args []string) error {
	dir := filepath.Join(filepath.Dir(engine.DefaultPaths().Config), "pppoe-server")
	if len(args) > 0 {
		dir = args[0]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	b, err := os.ReadFile(filepath.Join(dir, "server.json"))
	if err != nil {
		return err
	}
	var cfg pppoe.ServerConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return err
	}
	if err := secret.Load(secret.Path(filepath.Dir(dir)), false); err != nil {
		return err
	}
	if x := cfg.Server; x != nil {
		for _, s := range []*string{&x.Secret, &x.BindPass} {
			if *s, err = secret.Open(config.AuthSecretPurpose, *s); err != nil {
				return err
			}
		}
	}
	accounts := pppoe.Accounts{Password: users.Matches, List: func() ([]pppoe.Account, error) {
		var l []pppoe.Account
		b, err := os.ReadFile(filepath.Join(dir, "accounts.json"))
		if err == nil {
			err = json.Unmarshal(b, &l)
		}
		for i := range l {
			if err == nil {
				l[i].Password, err = secret.Open(users.PPPoEPurpose, l[i].Password)
			}
		}
		return l, err
	}}
	go heartbeat.Run(ctx, func() bool { return true })
	return pppoe.Serve(ctx, cfg, accounts, pppoe.StatusPath)
}

func connections(path string) ([]pppoe.Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	l, err := pppoe.Parse(b)
	if err != nil {
		return nil, err
	}
	loaded := false
	for k := range l {
		c := &l[k]
		if secret.Sealed(c.Password) {
			if !loaded {
				if err := secret.Load(secret.Path(filepath.Dir(path)), false); err != nil {
					return nil, err
				}
				loaded = true
			}
			if c.Password, err = config.OpenPPPoE(c.Password); err != nil {
				return nil, err
			}
		}
		if d := os.Getenv("STATE_DIRECTORY"); d != "" { // set by systemd
			c.Memory = filepath.Join(d, "session.json")
			if c.Name != config.PPPDevice {
				c.Memory = filepath.Join(d, "session-"+c.Name+".json")
			}
		}
	}
	return l, nil
}

// pluginTool is for plugin authors: the same checks as at install time.
func pluginTool(args []string) error {
	if len(args) == 3 && args[0] == "catalog" {
		n, err := plugin.WriteCatalog(args[1], args[2])
		if err == nil {
			say("Wrote %s with %d plugins\n", filepath.Join(args[1], plugin.CatalogFile), n)
		}
		return err
	}
	arch := ""
	if len(args) == 4 && args[2] == "--arch" {
		arch, args = args[3], args[:2]
	}
	if len(args) != 2 || (args[0] != "check" && args[0] != "pack") {
		return errors.New("usage: aisense plugin check <directory|file>, or aisense plugin pack <directory> [--arch amd64], or aisense plugin catalog <directory of packages> <their https address>")
	}
	i, err := os.Stat(args[1])
	if err != nil {
		return err
	}
	var name string
	var b []byte
	var m *plugin.Manifest
	if i.IsDir() {
		name, b, m, err = plugin.Pack(args[1], arch)
	} else if b, err = os.ReadFile(args[1]); err == nil {
		m, err = plugin.Check(b)
	}
	if err != nil {
		return err
	}
	say("Meets the standard: %s %s, API %d\n", m.ID, m.Version, m.API)
	for _, p := range m.Permissions {
		say("  Permission %s: %s\n", p, plugin.Permissions[p])
	}
	if err := m.Compatible(version); err != nil {
		say("  Note: it cannot run on this version: %v\n", err)
	}
	if args[0] == "check" {
		return nil
	}
	if name == "" {
		return errors.New("pack needs a directory")
	}
	if err := errors.Join(os.WriteFile(name, b, 0o644), os.WriteFile(name+".sha256", []byte(plugin.Sum(b)+"  "+name+"\n"), 0o644)); err != nil {
		return err
	}
	say("Created %s and %s.sha256. Upload both to the release page.\n", name, name)
	return nil
}

// showLog prints what all services of AiSense wrote, as one story.
func showLog(args []string) error {
	fs := flag.NewFlagSet("log", flag.ContinueOnError)
	since := fs.Duration("since", time.Hour, "how far back, such as 30m or 48h")
	level := fs.String("level", "normal", "warning, normal or detail")
	module := fs.String("module", "", "only this module, such as engine, pppoe or gateway")
	if err := fs.Parse(args); err != nil {
		return err
	}
	q := []string{trace.Priority(*level), "--since=@" + strconv.FormatInt(time.Now().Add(-*since).Unix(), 10)}
	for _, u := range trace.Units {
		q = append(q, "-u", u)
	}
	l, err := trace.Read(q...)
	if err != nil {
		return err
	}
	for _, x := range l {
		if *module == "" || x.Module == *module {
			fmt.Println(x)
		}
	}
	return nil
}

func passwd() error {
	p := engine.DefaultPaths()
	b, err := os.ReadFile(p.Config)
	if err != nil {
		return err
	}
	c, err := config.Parse(b)
	if err != nil {
		return err
	}
	if c.Admin.PasswordHash, err = askPassword(); err != nil {
		return err
	}
	if err := writeJSON(p.Config, c); err != nil {
		return err
	}
	sayln("Password changed. Run: sudo systemctl restart aisense")
	return nil
}

// adminAny empties the list of addresses that may administer.
func adminAny() error {
	p := engine.DefaultPaths()
	b, err := os.ReadFile(p.Config)
	if err != nil {
		return err
	}
	c, err := config.Parse(b)
	if err != nil {
		return err
	}
	c.Web.Allow = nil
	if err := writeJSON(p.Config, c); err != nil {
		return err
	}
	sayln("Every address may administer again. Run: sudo systemctl restart aisense")
	return nil
}

func serve(args []string) error {
	p := engine.DefaultPaths()
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.StringVar(&p.Config, "config", p.Config, "configuration file")
	fs.StringVar(&p.State, "state", p.State, "state directory")
	fs.StringVar(&p.Dnsmasq, "dnsmasq", p.Dnsmasq, "dnsmasq configuration file")
	fs.StringVar(&p.Netplan, "netplan", p.Netplan, "file netplan")
	fs.StringVar(&p.PPPoE, "pppoe", p.PPPoE, "PPPoE configuration file")
	fs.StringVar(&p.Resolved, "resolved", p.Resolved, "systemd-resolved configuration file")
	fs.StringVar(&p.SSH, "ssh", p.SSH, "directory of the SSH server")
	fs.StringVar(&p.DNSBlock, "dns-block", p.DNSBlock, "file of blocked names")
	fs.StringVar(&p.Journald, "journald", p.Journald, "file for how long logs are kept")
	fs.StringVar(&p.Chrony, "chrony", p.Chrony, "directory of the time service")
	fs.StringVar(&p.Localtime, "localtime", p.Localtime, "the link that says the time zone")
	fs.StringVar(&p.Networkd, "networkd", p.Networkd, "directory of systemd-networkd")
	tlsDir := fs.String("tls", "/etc/aisense/tls", "certificate directory")
	plugins := fs.String("plugins", "/var/lib/aisense-plugins", "plugin directory")
	pluginRun := fs.String("plugin-run", "/run/aisense-plugins", "plugin socket directory")
	leases := fs.String("leases", "/var/lib/misc/dnsmasq.leases", "dnsmasq lease file")
	socket := fs.String("socket", coreSocket, "socket for the admin page")
	webUser := fs.String("web-user", "aisense-web", "user of the admin page")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir := filepath.Dir(p.Config)
	// Before anything reads them: a power cut may have damaged a settings file.
	if err := engine.Repair(p); err != nil {
		trace.Errorf("checking the settings files: %v", err)
	}
	// Without a key AiSense still runs, and the page warns about it.
	if err := secret.Load(secret.Path(dir), true); err != nil {
		trace.Errorf("encryption of passwords: %v", err)
	}
	rescue.Setup(p.State)
	eng, err := engine.New(p, engine.Exec, sysinfo.Prefixes, engine.NFT{})
	if err != nil {
		return err
	}
	eng.Holder = nic.Holder
	watch := guard.New(eng)
	watch.Restore(filepath.Join(p.State, "attacks.json"), time.Now())
	eng.BeforeLoad = watch.BeforeLoad
	// Keep serving the UI on failure: it is how the admin sees and fixes it.
	if err := eng.Start(); err != nil {
		trace.Errorf("could not load the configuration: %v", err)
		eng.Report(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logs := &netlog.Store{Log: &netlog.File{Dir: filepath.Join(p.State, "log"), Keep: func() (int64, int) {
		c, _ := eng.Live()
		if c.Logs.MaxMB > 0 {
			return int64(c.Logs.MaxMB) << 20, c.Logs.Days
		}
		return netlog.DefaultLimit, c.Logs.Days
	}, Every: func() time.Duration {
		c, _ := eng.Live()
		return c.Logs.FlushEvery()
	}}}
	go logs.Follow(ctx)
	defer logs.Log.Flush() // what is still in memory when the service stops
	go syslog.Loop(ctx, logs, func() *config.Config { c, _ := eng.Live(); return c })
	go web.NewWatchdog(eng).Loop(ctx)
	for _, m := range deps.Check() { // after an update by hand
		trace.Errorf("AiSense needs the package %s: %s. Run install.sh of this version again", m.Package, m.What)
	}
	packages := rescue.NewPackages(version, filepath.Join(p.State, "rescue", "packages"), p.Ruleset(), p.Dnsmasq, engine.ExecFor, eng.Note)
	go packages.Loop(ctx)
	go watch.Loop(ctx)
	go eng.NamesLoop(ctx)
	go eng.HoldsLoop(ctx)
	go eng.WatchRules(ctx)
	sysinfo.OwnTraffic = eng.OwnTraffic
	go eng.Lists.Loop(ctx, func() *config.Config { c, _ := eng.Live(); return c }) // after the rules are loaded
	// The saved log of DNS and DHCP comes back first: the reports read it.
	dnsLog := dnslog.New(p.State)
	if err := dnsLog.Restore(); err != nil {
		trace.Warnf("the saved log of DNS and DHCP could not be brought back: %v", err)
	}
	go eng.Lists.Follow(ctx)
	go func() { // the database for the countries in reports
		for t := time.NewTicker(10 * time.Second); ; {
			c, _ := eng.Live()
			eng.Geo.Refresh(ctx, c.Blocklists.GeoAccount, c.Blocklists.GeoKey, time.Now())
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	diag.Count()
	names, nameNow := ddns.New(), make(chan string, 4)
	go names.Loop(ctx, func() *config.Config {
		c, _ := eng.Live()
		if c.HA.Enabled && !compile.InCharge() {
			return c.Standby()
		}
		return c
	}, nameNow)
	ways := gateway.New(func() *config.Config { c, _ := eng.Live(); return c })
	go ways.Loop(ctx)
	go relay.Loop(ctx, func() *config.Config { c, _ := eng.Live(); return c })
	logins := &guard.Logins{Eng: eng}
	go logins.Follow(ctx)
	go guard.Record(ctx, filepath.Join(p.State, "log", "logins.log"))
	go func() {
		n := 0
		for t := time.NewTicker(15 * time.Second); ; {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				eng.Refresh()
				eng.Reopen()
				eng.BackupIfDue()
				eng.WireGuardLog()
				if n++; n%4 == 0 { // once a minute
					eng.Audit()
					eng.JournalToDisk()
					c, _ := eng.Live()
					eng.Tidy(c.Logs.Days)
				}
			}
		}
	}()
	pm := plugin.New(*plugins, *pluginRun, filepath.Join(p.State, "plugins.json"), version, eng, logs, engine.Exec)
	pm.Published = "vanthoi/AiSense-Plugins"
	eng.Overlays = pm.Overlays
	go pm.Start()
	c, _ := eng.Live()
	accounts, err := users.Open(filepath.Join(dir, "users.json"), func() string { return eng.Admin().User })
	if err != nil {
		return fmt.Errorf("could not read the user list: %w", err)
	}
	eng.SetPPPoEUsers(func() (l []pppoe.Account) {
		for _, u := range accounts.List(true) {
			if u.Can(users.PPPoE) {
				l = append(l, pppoe.Account{Name: u.Name, Hash: u.Hash, Password: u.PPPoEPass, IP: u.PPPoEIP})
			}
		}
		return l
	})
	assistant := ai.New(eng, logs, filepath.Join(dir, "assistant.json"))
	assistant.Plugins = pm
	if err := assistant.ImportKey(filepath.Join(dir, "aisense.env")); err != nil {
		trace.Errorf("Claude API key: %v", err)
	}
	tasks := cron.New()
	go tasks.Loop(ctx, func() *config.Config { c, _ := eng.Live(); return c }, eng.Time)
	history := metrics.Open(filepath.Join(dir, "metrics.gob"))
	go history.Loop(ctx, func() *config.Config { c, _ := eng.Live(); return c }, func() map[string]float64 {
		v := map[string]float64{}
		for _, w := range ways.View().WANs {
			if w.V4.Pinged {
				v["lat:"+w.ID], v["loss:"+w.ID] = w.V4.Delay, float64(w.V4.Loss)
			}
		}
		return v
	})
	cert, key, err := web.Certificate(*tlsDir, c.Hostname)
	if err != nil {
		return err
	}
	front := func() web.FrontInfo {
		c, _ := eng.Live()
		// Read each time: the admin may install another certificate.
		if crt, k, err := web.Certificate(*tlsDir, c.Hostname); err == nil {
			cert, key = crt, k
		}
		return web.FrontInfo{Port: c.Web.Port, Cert: cert, Key: key, Program: web.Program()}
	}
	l, err := web.ListenCore(*socket, *webUser)
	if err != nil {
		return err
	}
	eng.LeaseFile = *leases
	go eng.WatchHA(ctx)
	updater := selfupdate.New(version, p.State, func(name string, args ...string) error { return engine.Exec("", name, args...) })
	go func() { // told once the old version runs again, also after a restart of the machine
		for t := time.NewTicker(20 * time.Second); ; {
			if r := updater.Failed(); r != nil {
				eng.Note("An update of AiSense did not work, the previous version is back", r.Why, errors.New("see the update log"))
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	server := &web.Server{Watch: true, SeenFile: filepath.Join(p.State, "alerts-seen"), Updater: updater, Eng: eng, Logs: logs, AI: assistant, Plugins: pm, Users: accounts, LeaseFile: *leases, Guard: watch, Logins: logins, Gateways: ways, Packages: packages, DDNS: names, DDNSNow: nameNow, TLSDir: *tlsDir, Metrics: history, Cron: tasks, Reporter: notify.NewReporter(), Offbox: web.NewOffbox(filepath.Join(p.State, "offbox"))}
	clean := server.BootEvents(filepath.Join(p.State, "running"), "/proc/sys/kernel/random/boot_id", "/run/aisense-boot-fallback")
	defer clean()
	go server.HASync(ctx)
	go server.SiteSync(ctx)
	go server.MeasureTraffic(ctx)
	server.Usage = devuse.Open(filepath.Join(dir, "usage.gob"))
	counted := make(chan struct{})
	go func() {
		defer close(counted)
		server.Usage.Loop(ctx, func() *config.Config { c, _ := eng.Live(); return c }, eng.Time, server.Who)
	}()
	defer func() { // what was counted last is written before the program ends
		select {
		case <-counted:
		case <-time.After(6 * time.Second):
		}
	}()
	server.Activity = activity.Open(filepath.Join(dir, "activity.json"))
	listened := make(chan struct{})
	go func() {
		defer close(listened)
		ports := func(kind string) func() []string {
			return func() (l []string) {
				c, _ := eng.Live()
				for _, i := range c.Interfaces {
					if i.Type == kind && !i.Disabled {
						l = append(l, i.L3())
					}
				}
				return l
			}
		}
		server.Activity.Run(ctx, ports("lan"), ports("wan"), eng.Time)
	}()
	defer func() {
		select {
		case <-listened:
		case <-time.After(3 * time.Second):
		}
	}()
	kept := make(chan struct{})
	go func() {
		defer close(kept)
		dnsLog.Loop(ctx)
	}()
	defer func() { // the log of DNS and DHCP is saved before the program ends
		select {
		case <-kept:
		case <-time.After(10 * time.Second):
		}
	}()
	server.Announced = announce.Open(filepath.Join(dir, "announced.json"), *leases)
	go server.Announced.Loop(ctx)
	server.LetsEncrypt = letsencrypt.Open(dir, func(cert, key []byte) error { return web.InstallCertificate(*tlsDir, cert, key) })
	go server.LetsEncrypt.Loop(ctx, func() *config.Config { c, _ := eng.Live(); return c })
	boot, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	server.LinkTimes = linktime.Open(filepath.Join(dir, "linktime.json"), strings.TrimSpace(string(boot)))
	go server.LinkTimes.Loop(ctx, func() *config.Config { c, _ := eng.Live(); return c }, func() map[string]bool {
		down := map[string]bool{} // WANs the gateway monitor has no Internet on
		for _, w := range ways.View().WANs {
			down[w.ID] = w.V4.State == "down" && w.V6.State != "up"
		}
		return down
	}, func() time.Duration { return time.Duration(sysinfo.Read(&config.Config{}).Uptime) * time.Second })
	server.Releases = update.New(version)
	server.Releases.LogFile = filepath.Join(p.State, "release-check.log")
	go server.Releases.Loop(ctx, func() *config.Config { c, _ := eng.Live(); return c })
	go server.Notifying(ctx) // tells the owner what went wrong
	go server.WatchUPS(ctx)
	go server.WatchOffbox(ctx)
	go ping.New(version, filepath.Join(p.State, "ping.json")).Loop(ctx, func() bool { c, _ := eng.Live(); return !c.NoCount })
	srv := &http.Server{
		Handler:           server.Core(front),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 3 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	// The core must really answer; a process that only exists is not enough.
	go heartbeat.Run(ctx, func() bool { _, err := web.Front{Socket: *socket}.Info(ctx); return err == nil })
	log.Printf("AiSense %s", version)
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	watch.Save()
	return nil
}

// page runs the part of the admin page that faces the network, without root.
func page(args []string) error {
	fs := flag.NewFlagSet("web", flag.ContinueOnError)
	socket := fs.String("socket", coreSocket, "socket of the core")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var port atomic.Int64
	self := &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} // itself, on loopback
	go heartbeat.Run(ctx, func() bool {
		if port.Load() == 0 {
			return true // waits for the core, which has its own watchdog
		}
		r, err := self.Get(fmt.Sprintf("https://127.0.0.1:%d/", port.Load()))
		if err != nil {
			return false
		}
		r.Body.Close()
		return r.StatusCode == http.StatusOK
	})
	return web.Front{Socket: *socket}.Run(ctx, func(p int) {
		port.Store(int64(p))
		log.Printf("admin page: https://0.0.0.0:%d", p)
	})
}

// haState is run by keepalived when this machine takes over or stands by. It
// only notes it; the running service acts on the note.
func haState(args []string) error {
	// keepalived may add the group, its name and its priority after our word.
	if len(args) == 0 || args[0] != "master" && args[0] != "backup" {
		return errors.New("use: aisense ha-state master|backup")
	}
	// A machine that is shutting down stops keepalived on the way: there is
	// nothing left to change over, and systemd refuses to restart services then.
	if out, _ := exec.Command("systemctl", "is-system-running").Output(); strings.TrimSpace(string(out)) == "stopping" {
		return nil
	}
	return engine.NoteHAState(args[0])
}
