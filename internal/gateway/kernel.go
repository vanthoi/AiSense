package gateway

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/trace"
)

type nexthop struct {
	Gateway string `json:"gateway"`
	Via     struct {
		Host string `json:"host"`
	} `json:"via"`
	Dev    string   `json:"dev"`
	Weight int      `json:"weight"`
	Flags  []string `json:"flags"`
}

type route struct {
	nexthop
	Type     string    `json:"type"`
	Dst      string    `json:"dst"`
	Table    string    `json:"table"`
	Metric   int       `json:"metric"`
	Nexthops []nexthop `json:"nexthops"`
}

func (n nexthop) hop() hop {
	h := hop{via: n.Gateway, dev: n.Dev, weight: max(n.Weight, 1)}
	if h.via == "" {
		h.via = n.Via.Host
	}
	return h
}

func (r route) text() string {
	if r.Type == nowhere {
		return nowhere
	}
	if len(r.Nexthops) == 0 {
		return text([]hop{r.hop()})
	}
	var l []hop
	for _, n := range r.Nexthops {
		l = append(l, n.hop())
	}
	return text(l)
}

type rule struct {
	Priority int    `json:"priority"`
	Src      string `json:"src"`
	Mark     string `json:"fwmark"`
	Mask     string `json:"fwmask"`
	Table    string `json:"table"`
	Suppress *int   `json:"suppress_prefixlen"`
	Action   string `json:"action"`
}

func (r rule) text() string {
	s := ""
	if r.Src != "all" {
		s = "from " + r.Src + " "
	}
	if r.Mark != "" {
		s += "fwmark " + r.Mark + "/" + r.Mask + " "
	}
	if r.Action != "" {
		s += r.Action
	} else {
		s += "lookup " + r.Table
	}
	if r.Suppress != nil {
		s += " suppress_prefixlength " + strconv.Itoa(*r.Suppress)
	}
	return s
}

func family(six bool) string {
	if six {
		return "-6"
	}
	return "-4"
}

func ip(args ...string) ([]byte, error) {
	b, err := exec.Command("ip", args...).Output()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		err = fmt.Errorf("ip %s: %s", strings.Join(args, " "), strings.TrimSpace(string(ee.Stderr)))
	}
	return b, err
}

func read(six bool) (routes []route, rules []rule, err error) {
	b, err := ip(family(six), "-j", "route", "show", "table", "all")
	if err == nil {
		err = json.Unmarshal(b, &routes)
	}
	if err != nil {
		return nil, nil, err
	}
	if b, err = ip(family(six), "-j", "rule", "show"); err == nil {
		err = json.Unmarshal(b, &rules)
	}
	return routes, rules, err
}

func isRule(p int) bool { return p >= 1000 && p < 1400 }

// apply makes the kernel match p. problems holds static routes that cannot be
// set, by destination.
func apply(six bool, p plan, routes []route, rules []rule) (problems map[string]string, err error) {
	f := family(six)
	do := func(args string) {
		_, e := ip(append([]string{f}, strings.Fields(args)...)...)
		trace.Detail("changing the ways: ip %s %s", f, args)
		if e != nil {
			err = errors.Join(err, e)
		}
	}
	have := map[int][]string{}
	static := map[string]string{}
	for _, r := range routes {
		if t, e := strconv.Atoi(r.Table); e == nil && ours(t) {
			have[t] = append(have[t], r.text())
		}
		if r.Table == "" && r.Metric == staticMetric {
			static[r.Dst] = r.text()
		}
	}
	for _, t := range slices.Sorted(maps.Keys(p.tables)) {
		if len(have[t]) == 1 && have[t][0] == p.tables[t] {
			continue
		}
		s := "default proto static table " + strconv.Itoa(t) + " " + p.tables[t]
		if p.tables[t] == nowhere {
			s = nowhere + " default proto static table " + strconv.Itoa(t)
		}
		if len(have[t]) > 1 || six && len(have[t]) > 0 { // IPv6 would add to a route it does not think is the same
			do(fmt.Sprintf("route flush table %d", t))
		}
		do("route replace " + s)
	}
	for t := range have {
		if p.tables[t] == "" {
			do(fmt.Sprintf("route flush table %d", t))
		}
	}
	problems = map[string]string{}
	for _, d := range slices.Sorted(maps.Keys(p.static)) {
		want := p.static[d]
		if h := static[d]; h == want || strings.HasPrefix(h+" ", want+" ") && h != "" {
			continue
		}
		if _, e := ip(append([]string{f, "route", "replace", d, "metric", strconv.Itoa(staticMetric), "proto", "static"}, strings.Fields(want)...)...); e != nil {
			trace.Warnf("static route %s: %v", d, e)
			problems[d] = "the router is not in a network of this machine, or its interface is down"
		}
	}
	for d, h := range static {
		if p.static[d] == "" {
			do(fmt.Sprintf("route del %s %s metric %d", d, h, staticMetric))
		}
	}
	// Rules last: they lead into tables that are ready then.
	there := map[int]string{}
	for _, r := range rules {
		if !isRule(r.Priority) {
			continue
		}
		if t := r.text(); t != p.rules[r.Priority] || there[r.Priority] != "" {
			do(fmt.Sprintf("rule del pref %d %s", r.Priority, t))
		} else {
			there[r.Priority] = t
		}
	}
	for _, k := range slices.Sorted(maps.Keys(p.rules)) {
		if there[k] == "" {
			do(fmt.Sprintf("rule add pref %d %s protocol static", k, p.rules[k]))
		}
	}
	return problems, err
}

// spread sets what the kernel looks at when WANs share the load: the addresses
// and ports of a connection, or only who sends it.
func spread(sticky bool) error {
	var errs []error
	for _, f := range []string{"ipv4", "ipv6"} {
		d := "/proc/sys/net/" + f + "/fib_multipath_hash_"
		if sticky {
			errs = append(errs, set(d+"fields", "1"), set(d+"policy", "3"))
		} else {
			errs = append(errs, set(d+"policy", "1"))
		}
	}
	return errors.Join(errs...)
}

func set(file, v string) error {
	if b, err := os.ReadFile(file); err == nil && strings.TrimSpace(string(b)) == v {
		return nil
	}
	return os.WriteFile(file, []byte(v), 0o644)
}
