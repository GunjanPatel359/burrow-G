// Package konsole opens sessions in new Konsole tabs.
package konsole

import (
	"strings"

	"github.com/GunjanPatel359/burrow-G/internal/terminal"
)

// Terminal opens a new tab in Konsole. The tab goes to a window of the running
// Konsole only with "Run all Konsole windows in a single process" on (off by
// default); otherwise Konsole opens a new window. Run starts konsole without
// waiting (terminal.Start): as that new window it must keep running. Getenv
// finds burrow-G's PATH; LookPath finds sh for PATH (exec.LookPath). Tests fake
// all three.
type Terminal struct {
	Run      func(name string, args ...string) error
	Getenv   func(string) string
	LookPath func(string) (string, error)
}

func (Terminal) Name() string { return "konsole" }

// Detect matches a Konsole session, which gets KONSOLE_DBUS_SESSION.
func (Terminal) Detect(getenv func(string) string) bool {
	return getenv("KONSOLE_DBUS_SESSION") != ""
}

func (Terminal) NewTabs() bool { return true }

func (t Terminal) OpenTab(dir, title string, argv []string) error {
	cmd := terminal.WithPath(t.LookPath, t.Getenv("PATH"), argv)
	return t.Run("konsole", args(dir, title, cmd)...)
}

// literal keeps a title as it is. Konsole expands %d, %n, … in it with no
// escape, so an invisible word joiner (U+2060) goes after each %; -p ends its
// value at ;, so ; becomes the full-width ；.
var literal = strings.NewReplacer("%", "%\u2060", ";", "；")

func args(dir, title string, argv []string) []string {
	// -e takes every argument after it as the command, so it goes last.
	args := []string{"--new-tab", "--workdir", dir, "-p", "tabtitle=" + literal.Replace(title), "-e"}
	return append(args, argv...)
}
