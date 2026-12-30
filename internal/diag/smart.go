package diag

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Disk is the health of one drive, as smartctl tells it.
type Disk struct {
	Name   string `json:"name"` // sda, nvme0n1
	Model  string `json:"model"`
	Serial string `json:"serial,omitempty"`
	Size   uint64 `json:"size"` // bytes
	// Health is "good", "failing", "watch" (bad sectors, much worn) or ""
	// when the drive does not say, as virtual ones do not.
	Health  string   `json:"health"`
	Temp    int      `json:"temp,omitempty"`  // degrees Celsius
	Hours   int      `json:"hours,omitempty"` // switched on
	Wear    int      `json:"wear,omitempty"`  // percent of an SSD's life used
	Problem []string `json:"problems,omitempty"`
	Test    string   `json:"test,omitempty"` // the last self test
}

var reDisk = regexp.MustCompile(`^(sd[a-z]+|nvme[0-9]+n[0-9]+|mmcblk[0-9]+)$`)

// Disks lists the drives of this machine.
func Disks() (out []Disk) {
	l, _ := os.ReadDir("/sys/block")
	for _, d := range l {
		if !reDisk.MatchString(d.Name()) {
			continue
		}
		at := filepath.Join("/sys/block", d.Name())
		read := func(f string) string { b, _ := os.ReadFile(filepath.Join(at, f)); return strings.TrimSpace(string(b)) }
		sectors, _ := strconv.ParseUint(read("size"), 10, 64)
		if sectors == 0 { // a card reader with nothing in it
			continue
		}
		out = append(out, Disk{Name: d.Name(), Model: read("device/model"), Size: sectors * 512})
	}
	return out
}

// smartctl runs outside the sandbox of AiSense, which hides the drives.
var smartctl = func(ctx context.Context, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, "systemd-run", append([]string{"--quiet", "--wait", "--collect", "--pipe", "smartctl"}, args...)...).Output()
}

// parseSmart adds what "smartctl -j -a" says to d.
func parseSmart(b []byte, d *Disk) error {
	var r struct {
		Model  string `json:"model_name"`
		Serial string `json:"serial_number"`
		Status *struct {
			Passed bool `json:"passed"`
		} `json:"smart_status"`
		Temp struct {
			Current int `json:"current"`
		} `json:"temperature"`
		On struct {
			Hours int `json:"hours"`
		} `json:"power_on_time"`
		ATA struct {
			Table []struct {
				ID  int `json:"id"`
				Raw struct {
					Value int64 `json:"value"`
				} `json:"raw"`
			} `json:"table"`
		} `json:"ata_smart_attributes"`
		NVMe *struct {
			Used   int   `json:"percentage_used"`
			Errors int64 `json:"media_errors"`
			Warn   int   `json:"critical_warning"`
		} `json:"nvme_smart_health_information_log"`
		Data struct {
			Test struct {
				Status struct {
					Text string `json:"string"`
				} `json:"status"`
			} `json:"self_test"`
		} `json:"ata_smart_data"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return errors.New("smartctl gave no answer that can be read")
	}
	if r.Model != "" {
		d.Model = r.Model
	}
	d.Serial, d.Temp, d.Hours, d.Test = r.Serial, r.Temp.Current, r.On.Hours, r.Data.Test.Status.Text
	bad := func(what string, n int64) {
		if n > 0 {
			d.Problem = append(d.Problem, what+": "+strconv.FormatInt(n, 10))
		}
	}
	for _, a := range r.ATA.Table {
		n := a.Raw.Value & 0xffffffff
		switch a.ID {
		case 5:
			bad("Sectors replaced", n)
		case 197:
			bad("Sectors that cannot be read for now", n)
		case 198:
			bad("Sectors lost", n)
		}
	}
	if x := r.NVMe; x != nil {
		d.Wear = x.Used
		bad("Data errors", x.Errors)
		if x.Used >= 90 {
			d.Problem = append(d.Problem, "Almost at the end of its life")
		}
		if x.Warn != 0 {
			d.Problem = append(d.Problem, "The drive raises a warning")
		}
	}
	switch {
	case r.Status == nil:
		d.Health = ""
	case !r.Status.Passed:
		d.Health = "failing"
	case len(d.Problem) > 0:
		d.Health = "watch"
	default:
		d.Health = "good"
	}
	return nil
}

// Smart reads the health of every drive.
func Smart(ctx context.Context) []Disk {
	l := Disks()
	for i := range l {
		// smartctl reports trouble of a drive in its exit status as well.
		b, err := smartctl(ctx, "-j", "-a", "/dev/"+l[i].Name)
		if e := parseSmart(b, &l[i]); e != nil && err == nil {
			l[i].Problem = []string{e.Error()}
		}
	}
	return l
}

// SelfTest starts the short test of a drive, which runs inside the drive.
func SelfTest(ctx context.Context, name string) error {
	if !slices.ContainsFunc(Disks(), func(d Disk) bool { return d.Name == name }) {
		return errors.New("there is no such drive")
	}
	if _, err := smartctl(ctx, "-t", "short", "/dev/"+name); err != nil {
		return errors.New("this drive does not run self tests")
	}
	return nil
}
