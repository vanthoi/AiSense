package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestJournalToDisk(t *testing.T) {
	d := t.TempDir()
	disk, ram, room := journalOnDisk, journalInRAM, diskRoom
	defer func() { journalOnDisk, journalInRAM, diskRoom = disk, ram, room }()
	journalOnDisk, journalInRAM = filepath.Join(d, "disk"), filepath.Join(d, "ram")
	free := int64(1 << 30)
	diskRoom = func(string) int64 { return free }

	var ran []string
	var fail error
	e := &Engine{paths: Paths{Journald: filepath.Join(d, "conf")}, run: func(_, name string, args ...string) error {
		ran = append(ran, name+" "+strings.Join(args, " "))
		if fail == nil {
			os.RemoveAll(journalInRAM)
		}
		return fail
	}}
	inRAM := func() {
		os.MkdirAll(filepath.Join(journalInRAM, "id"), 0o755)
		os.WriteFile(filepath.Join(journalInRAM, "id", "system.journal"), []byte("x"), 0o600)
	}
	nothing := func(why string) {
		t.Helper()
		if e.JournalToDisk(); ran != nil {
			t.Error(why, ran)
		}
	}
	os.Mkdir(journalOnDisk, 0o755)
	nothing("nothing is in RAM")
	inRAM()
	free = 1 << 20
	nothing("the disk is still full")
	free = 1 << 30
	os.Remove(journalOnDisk)
	nothing("the log is meant to stay in RAM")
	os.Mkdir(journalOnDisk, 0o755)

	fail = errors.New("no")
	e.JournalToDisk()
	if len(ran) != 1 || !strings.HasSuffix(ran[0], "journalctl --flush") {
		t.Fatal(ran)
	}
	ran, fail = nil, nil
	nothing("asked again at once")
	e.flushed = time.Now().Add(-2 * time.Hour)
	if e.JournalToDisk(); len(ran) != 1 || holdsLog(journalInRAM) {
		t.Error("not tried again", ran)
	}
}
