// Package terminal is the terminal burrow-G runs in: whether it can open a
// session in a new tab, and how. Each terminal lives in its own folder
// (tmux/, kitty/, …); cmd/burrow-g/main.go lists them in the order Detect tries.
package terminal

import "errors"

// Terminal is one terminal burrow-G can run in.
type Terminal interface {
	Name() string
	// Detect reports whether burrow-G runs in this terminal.
	Detect(getenv func(string) string) bool
	// NewTabs is false when enter resumes in place instead.
	NewTabs() bool
	OpenTab(dir, title string, argv []string) error
}

// Detect returns the first terminal in list that matches, or Plain.
func Detect(list []Terminal, getenv func(string) string) Terminal {
	for _, t := range list {
		if t.Detect(getenv) {
			return t
		}
	}
	return Plain{}
}

// Plain is a terminal that can't open tabs: enter resumes in place. It is
// what Detect returns when nothing matches, and it matches where a known
// terminal's variables are only inherited: over ssh, in screen and in IDE
// terminals (GoLand: JetBrains-JediTerm; VS Code and its forks:
// TERM_PROGRAM=vscode), where a tab would open somewhere the user can't see.
type Plain struct{}

func (Plain) Name() string { return "plain" }

func (Plain) Detect(getenv func(string) string) bool {
	return getenv("SSH_CONNECTION") != "" || getenv("STY") != "" || getenv("TERMINAL_EMULATOR") != "" ||
		getenv("TERM_PROGRAM") == "vscode"
}

func (Plain) NewTabs() bool { return false }

func (Plain) OpenTab(string, string, []string) error {
	return errors.New("this terminal can't open tabs")
}
