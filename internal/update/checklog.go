package update

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

// The checks are written down too, not only the installations: whoever presses
// "Check now" can see that it ran, what it found and why it failed.
const keptChecks = 100

// Note adds a line with the time to the file, and drops the oldest ones.
func Note(file, format string, a ...any) {
	if file == "" {
		return
	}
	line := time.Now().Format("2006-01-02 15:04:05") + " " + strings.Join(strings.Fields(fmt.Sprintf(format, a...)), " ")
	l := append(strings.Split(strings.TrimRight(Notes(file), "\n"), "\n"), line)
	if l[0] == "" {
		l = l[1:]
	}
	l = l[max(0, len(l)-keptChecks):]
	os.WriteFile(file, []byte(strings.Join(l, "\n")+"\n"), 0o600) // the answer matters more than the record
}

// Notes is what Note wrote, "" when there is nothing.
func Notes(file string) string {
	b, _ := os.ReadFile(file)
	return string(b)
}

// WithChecks puts the checks above the log of the installations, the newest
// first: below a long log they would be out of sight.
func WithChecks(installs, checks string) string {
	if checks == "" {
		return installs
	}
	l := strings.Split(strings.TrimRight(checks, "\n"), "\n")
	slices.Reverse(l)
	out := "Checks for new versions, newest first:\n" + strings.Join(l, "\n") + "\n"
	if installs != "" {
		out += "\nLast installation:\n" + installs
	}
	return out
}
