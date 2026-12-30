package nic

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// Radio is what a Wi-Fi card can do as an access point.
type Radio struct {
	AP    bool           `json:"ap"`
	Bands map[string]int `json:"bands"` // "2.4", "5" and "6" GHz: the newest Wi-Fi generation there, 4 to 7
}

// Radio asks for the abilities of a Wi-Fi card. It returns nil when the
// program for that, iw, is not installed.
func (c Card) Radio() *Radio {
	phy, err := os.ReadFile("/sys/class/net/" + c.Name + "/phy80211/name")
	if !c.WiFi || err != nil {
		return nil
	}
	// Asked for a single card, iw gets a shortened answer without most bands.
	b, err := exec.Command("iw", "phy").Output()
	if err != nil {
		return nil
	}
	return findRadio(string(b), strings.TrimSpace(string(phy)))
}

func findRadio(all, phy string) *Radio {
	for _, s := range strings.Split("\n"+all, "\nWiphy ") {
		if name, about, _ := strings.Cut(s, "\n"); name == phy {
			return parseRadio(about)
		}
	}
	return nil
}

var (
	reBand = regexp.MustCompile(`^\tBand (\d+):`)
	reFreq = regexp.MustCompile(`^\t\t\t\* (\d{4})(?:\.\d+)? MHz`)
	reAP   = regexp.MustCompile(`Iftypes:.*\bAP\b`)
)

func parseRadio(s string) *Radio {
	r := &Radio{Bands: map[string]int{}}
	name, gen := "", 4
	end := func() {
		if name != "" {
			r.Bands[name] = gen
		}
		name, gen = "", 4
	}
	in := false
	for _, l := range strings.Split(s, "\n") {
		if reBand.MatchString(l) {
			end()
			in = true
			continue
		}
		if strings.HasPrefix(l, "\t") && !strings.HasPrefix(l, "\t\t") {
			end()
			in = false
		}
		switch {
		case strings.TrimSpace(l) == "* AP":
			r.AP = true
		case !in:
		case strings.HasPrefix(l, "\t\tVHT Capabilities"):
			gen = max(gen, 5)
		case strings.HasPrefix(l, "\t\tHE ") && reAP.MatchString(l):
			gen = max(gen, 6)
		case strings.HasPrefix(l, "\t\tEHT ") && reAP.MatchString(l):
			gen = max(gen, 7)
		}
		if m := reFreq.FindStringSubmatch(l); in && m != nil && name == "" {
			switch f := m[1]; { // the number of a band says nothing by itself
			case strings.HasPrefix(f, "24"):
				name = "2.4"
			case f >= "5150" && f < "5925" && len(f) == 4:
				name = "5"
			case f >= "5925" && f < "7200" && len(f) == 4:
				name = "6"
			}
		}
	}
	end()
	return r
}
