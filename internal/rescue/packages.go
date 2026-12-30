package rescue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"aisense/internal/snapshot"
	"aisense/internal/trace"
)

// group is a set of packages that belong together, and a test whether they work.
type group struct {
	Name     string
	Packages []string
	Test     func() error
	After    func() error // once they were put back
}

// Packages watches the packages the firewall depends on. While they work it
// keeps their package files; when one stops working after an update it
// installs the kept ones again and holds them until there is a newer version.
type Packages struct {
	Dir     string
	Version string // of AiSense
	Groups  []group
	Note    func(what, detail string, err error) // tells the admin
	Run     func(limit time.Duration, stdin, name string, args ...string) error

	Installed func(pkgs []string) map[string]string // versions
	Candidate func(pkg string) string               // the version an update would bring
	Busy      func() bool                           // packages are being installed right now
	Pause     time.Duration

	mu      sync.Mutex // of warnings
	warn    map[string]string
	state   state
	stat    string
	next    time.Time
	told    map[string]string
	toldNFT bool
}

type state struct {
	Good map[string]string `json:"good"` // package: version whose file is kept
	Held map[string]string `json:"held"` // package: version that does not work
	By   string            `json:"by"`   // the version of AiSense that found that out
}

// NewPackages watches with the real tools. ruleset and dnsmasq are files known to be right.
func NewPackages(version, dir, ruleset, dnsmasq string, run func(time.Duration, string, string, ...string) error, note func(string, string, error)) *Packages {
	restart := func() error { return run(45*time.Second, "", "systemctl", "restart", "dnsmasq") }
	p := &Packages{Version: version, Dir: dir, Note: note, Run: run, Installed: installed, Candidate: candidate, Busy: busy, Pause: 3 * time.Second}
	p.Groups = []group{
		{"nftables", []string{"nftables", "libnftables1", "libnftnl11", "libmnl0"}, func() error {
			ctx, end := context.WithTimeout(context.Background(), 20*time.Second)
			defer end()
			_, e, err := NFT.System(ctx, "", "-c", "-f", ruleset)
			if err == nil {
				_, e, err = NFT.System(ctx, "", "list", "tables")
			}
			if err != nil {
				return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(e)))
			}
			return NFT.Keep(ctx, "-c", "-f", ruleset)
		}, func() error { return run(45*time.Second, "", "systemctl", "start", "dnsmasq") }}, // it uses the same library
		{"dnsmasq", []string{"dnsmasq", "dnsmasq-base"}, func() error { return try("dnsmasq", "--test", "-C", dnsmasq) }, restart},
		{"iproute2", []string{"iproute2"}, func() error { return try("ip", "-j", "link", "show", "lo") }, nil},
	}
	return p
}

func try(name string, args ...string) error {
	ctx, end := context.WithTimeout(context.Background(), 20*time.Second)
	defer end()
	b, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %.500s", err, strings.TrimSpace(string(b)))
	}
	return nil
}

func installed(pkgs []string) map[string]string {
	b, _ := exec.Command("dpkg-query", append([]string{"-W", "-f", "${Package} ${Version} ${db:Status-Abbrev}\n"}, pkgs...)...).Output()
	out := map[string]string{}
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) == 3 && strings.HasSuffix(f[2], "i") {
			out[f[0]] = f[1]
		}
	}
	return out
}

func candidate(pkg string) string {
	b, _ := exec.Command("apt-cache", "policy", pkg).Output()
	_, s, _ := strings.Cut(string(b), "Candidate: ")
	s, _, _ = strings.Cut(s, "\n")
	return s
}

// busy asks for the lock of apt and dpkg without taking it.
func busy() bool {
	for _, p := range []string{"/var/lib/dpkg/lock-frontend", "/var/lib/dpkg/lock"} {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		l := unix.Flock_t{Type: unix.F_WRLCK}
		err = unix.FcntlFlock(f.Fd(), unix.F_GETLK, &l)
		f.Close()
		if err == nil && l.Type != unix.F_UNLCK {
			return true
		}
	}
	return false
}

func (p *Packages) load() {
	b, err := os.ReadFile(filepath.Join(p.Dir, "state.json"))
	if err == nil {
		err = json.Unmarshal(b, &p.state)
	}
	if err != nil && !os.IsNotExist(err) {
		trace.Errorf("the list of kept packages: %v", err)
	}
	if p.state.Good == nil {
		p.state.Good = map[string]string{}
	}
	if p.state.Held == nil {
		p.state.Held = map[string]string{}
	}
}

func (p *Packages) save() {
	b, _ := json.MarshalIndent(p.state, "", " ")
	if err := snapshot.WriteFile(filepath.Join(p.Dir, "state.json"), b, 0o600); err != nil {
		trace.Errorf("the list of kept packages: %v", err)
	}
}

// Warnings tells what stays as it is until someone deals with it, for the
// overview: which updates are paused, and what could not be repaired.
func (p *Packages) Warnings() []string {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	out := []string{}
	for _, k := range slices.Sorted(maps.Keys(p.warn)) {
		out = append(out, p.warn[k])
	}
	return out
}

func (p *Packages) setWarning(g group, s string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.warn == nil {
		p.warn = map[string]string{}
	}
	if p.warn[g.Name] = s; s == "" {
		delete(p.warn, g.Name)
	}
}

// paused describes the packages of g whose update is held back.
func (p *Packages) paused(g group) string {
	var bad, good []string
	for _, k := range g.Packages {
		if v := p.state.Held[k]; v != "" {
			bad, good = append(bad, k+" "+v), append(good, k+" "+p.state.Good[k])
		}
	}
	if bad == nil {
		return ""
	}
	return fmt.Sprintf("Updates of %s are paused: the version %s does not work with AiSense, so %s stays. All other updates go on. Please send the log (Logs, AiSense) to the developers of AiSense. This ends by itself when a newer version comes", g.Name, strings.Join(bad, ", "), strings.Join(good, ", "))
}

// Loop checks soon after packages changed, when nft fails, and now and then.
func (p *Packages) Loop(ctx context.Context) {
	for t := time.NewTicker(5 * time.Second); ; {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		s := ""
		if i, err := os.Stat("/var/lib/dpkg/status"); err == nil {
			s = i.ModTime().String()
		}
		if s == p.stat && time.Now().Before(p.next) && (NFT.Broken() == "" || p.toldNFT) || p.Busy() {
			continue
		}
		p.stat, p.next, p.toldNFT = s, time.Now().Add(time.Hour), NFT.Broken() != ""
		p.Check()
	}
}

// Check tests every group, keeps what works and repairs what an update broke.
func (p *Packages) Check() {
	if p.state.Good == nil {
		p.load()
	}
	if err := os.MkdirAll(p.Dir, 0o755); err != nil {
		trace.Errorf("%v", err)
		return
	}
	for _, g := range p.Groups {
		now := p.Installed(g.Packages)
		if len(now) == 0 {
			continue // not from a package, as in tests
		}
		if p.retry(g) {
			now = p.Installed(g.Packages)
		}
		err := g.Test()
		if err != nil { // a service may just be restarting
			trace.Detail("%s fails its test, looking again: %v", g.Name, err)
			time.Sleep(p.Pause)
			err = g.Test()
		}
		if err == nil {
			p.release(g, now)
			p.keep(g, now)
			delete(p.told, g.Name)
			p.setWarning(g, p.paused(g))
			continue
		}
		p.repair(g, now, err)
	}
}

func (p *Packages) files(g group) (l []string) {
	for _, k := range g.Packages {
		m, _ := filepath.Glob(filepath.Join(p.Dir, g.Name, k+"_*.deb"))
		l = append(l, m...)
	}
	return l
}

func (p *Packages) good(g group) map[string]string {
	m := map[string]string{}
	for _, k := range g.Packages {
		if v := p.state.Good[k]; v != "" {
			m[k] = v
		}
	}
	return m
}

// apt runs outside the sandbox of this service.
func (p *Packages) apt(limit int, dir string, args ...string) error {
	return p.Run(time.Duration(limit+5)*time.Second, "", "systemd-run", append([]string{"--quiet", "--wait", "--collect", "--pipe", "--working-directory=" + dir,
		"--setenv=DEBIAN_FRONTEND=noninteractive", "--setenv=NEEDRESTART_SUSPEND=1"}, args...)...)
}

// keep downloads the package files of what is installed and works. The
// archive has them now; after the next update it may not.
func (p *Packages) keep(g group, now map[string]string) {
	if maps.Equal(p.good(g), now) && len(p.files(g)) == len(now) {
		return
	}
	dir, fresh := filepath.Join(p.Dir, g.Name), filepath.Join(p.Dir, g.Name+".new")
	if err := errors.Join(os.RemoveAll(fresh), os.MkdirAll(fresh, 0o755)); err != nil {
		trace.Errorf("%v", err)
		return
	}
	defer os.RemoveAll(fresh)
	args := []string{"apt-get", "-q", "-o", "APT::Sandbox::User=root", "download"}
	for _, k := range slices.Sorted(maps.Keys(now)) {
		args = append(args, k+"="+now[k])
	}
	if err := p.apt(120, fresh, args...); err != nil {
		p.next = time.Now().Add(10 * time.Minute)
		trace.Warnf("the package files of %s could not be kept, trying again later: %v", g.Name, err)
		return
	}
	if m, _ := filepath.Glob(filepath.Join(fresh, "*.deb")); len(m) != len(now) {
		trace.Warnf("the package files of %s could not be kept: %d of %d arrived", g.Name, len(m), len(now))
		return
	}
	if err := errors.Join(os.RemoveAll(dir), os.Rename(fresh, dir)); err != nil {
		trace.Errorf("%v", err)
		return
	}
	for _, k := range g.Packages {
		delete(p.state.Good, k)
	}
	maps.Copy(p.state.Good, now)
	p.save()
	log("kept the package files of %s, which works, for when an update breaks it", g.Name)
}

func (p *Packages) repair(g group, now map[string]string, why error) {
	tell := func(what string, err error) {
		p.setWarning(g, what+": "+g.Name)
		if p.told[g.Name] == what {
			return
		}
		if p.told == nil {
			p.told = map[string]string{}
		}
		p.told[g.Name] = what
		p.Note(what, g.Name+": "+why.Error(), err)
	}
	good := p.good(g)
	if len(good) == 0 || len(p.files(g)) != len(good) {
		tell("A program of Ubuntu does not work, and there is no earlier version to go back to", why)
		return
	}
	if maps.Equal(good, now) {
		trace.Warnf("%s is the version that worked, installing it again in case its files are damaged", g.Name)
	}
	trace.Warnf("%s does not work since an update, going back to %v: %v", g.Name, good, why)
	// Not apt: it refuses while packages do not fit together, which is just the
	// state a bad update leaves behind.
	err := p.apt(120, "/", append([]string{"dpkg", "--force-confold", "--install"}, p.files(g)...)...)
	if err == nil && g.After != nil {
		err = g.After()
	}
	if err == nil {
		err = g.Test()
	}
	if err != nil {
		tell("A program of Ubuntu does not work since an update, and going back failed", err)
		return
	}
	hold := []string{"apt-mark", "hold"}
	for k, v := range now {
		if good[k] != "" && good[k] != v {
			p.state.Held[k] = v
			hold = append(hold, k)
		}
	}
	if len(hold) > 2 {
		slices.Sort(hold[2:])
		if err := p.apt(30, "/", hold...); err != nil {
			trace.Errorf("holding %s: %v", g.Name, err)
		}
	}
	p.state.By = p.Version
	p.save()
	delete(p.told, g.Name)
	p.setWarning(g, p.paused(g))
	p.Note("An update of Ubuntu broke a program; the version that worked was installed again", fmt.Sprintf("%s: %v", g.Name, why), nil)
}

// release lets updates in again once there is another version than the one that failed.
func (p *Packages) release(g group, now map[string]string) {
	for _, k := range g.Packages {
		bad := p.state.Held[k]
		if bad == "" {
			continue
		}
		if c := p.Candidate(k); c == bad || c == now[k] || c == "" || c == "(none)" {
			return
		}
	}
	if len(p.unhold(g)) > 0 {
		log("there is a newer version of %s, updates of it are allowed again", g.Name)
	}
}

func (p *Packages) unhold(g group) (free []string) {
	for _, k := range g.Packages {
		if p.state.Held[k] != "" {
			free = append(free, k)
		}
	}
	if free == nil {
		return nil
	}
	if err := p.apt(30, "/", append([]string{"apt-mark", "unhold"}, free...)...); err != nil {
		trace.Errorf("%v", err)
		return nil
	}
	for _, k := range free {
		delete(p.state.Held, k)
	}
	p.save()
	return free
}

// retry installs the held version once more after AiSense itself was updated,
// which may have been the cure. The test that follows goes back if it was not.
func (p *Packages) retry(g group) bool {
	if p.state.By == p.Version || len(p.files(g)) == 0 {
		return false
	}
	free := p.unhold(g)
	if free == nil {
		return false
	}
	log("AiSense was updated, trying the paused update of %s again", g.Name)
	// Fails without Internet: then the usual updates of Ubuntu bring it later.
	if err := p.apt(120, "/", append([]string{"apt-get", "-q", "-y", "-o", "Dpkg::Options::=--force-confold", "--only-upgrade", "install"}, free...)...); err != nil {
		trace.Warnf("the paused update of %s will be installed later: %v", g.Name, err)
		return false
	}
	return true
}
