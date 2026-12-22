// Package wezterm opens sessions in new WezTerm tabs.
package wezterm

import (
	"path/filepath"
	"strings"

	"github.com/GunjanPatel359/burrow-G/internal/terminal"
)

// Terminal opens a new tab in the WezTerm window burrow-G runs in. Output runs
// wezterm and returns what it printed (terminal.Output); Getenv finds the
// wezterm program and PATH; LookPath finds sh for PATH (exec.LookPath). Tests
// fake all three.
type Terminal struct {
	Output   func(name string, args ...string) (string, error)
	Getenv   func(string) string
	LookPath func(string) (string, error)
}

func (Terminal) Name() string { return "wezterm" }

// Detect matches a WezTerm pane. wezterm cli finds the window through
// WEZTERM_PANE and talks to WezTerm over its socket, not this terminal.
func (Terminal) Detect(getenv func(string) string) bool {
	return getenv("WEZTERM_PANE") != ""
}

func (Terminal) NewTabs() bool { return true }

// OpenTab spawns the tab, then titles it: spawn has no title option.
func (t Terminal) OpenTab(dir, title string, argv []string) error {
	exe := program(t.Getenv)
	cmd := terminal.WithPath(t.LookPath, t.Getenv("PATH"), argv)
	pane, err := t.Output(exe, spawnArgs(dir, cmd)...)
	if err != nil {
		return err
	}
	// WezTerm before 20230408 has no set-tab-title; the tab is open, so keep going.
	_, _ = t.Output(exe, titleArgs(strings.TrimSpace(pane), title)...)
	return nil
}

// program is WezTerm's own wezterm: it may not be on PATH (AppImage, macOS app).
func program(getenv func(string) string) string {
	if dir := getenv("WEZTERM_EXECUTABLE_DIR"); dir != "" {
		return filepath.Join(dir, "wezterm")
	}
	return "wezterm"
}

// spawnArgs passes argv, already wrapped with burrow-G's PATH when needed:
// WezTerm spawns tabs with its own PATH, where the agent may not be found.
func spawnArgs(dir string, argv []string) []string {
	return append([]string{"cli", "spawn", "--cwd", dir, "--"}, argv...)
}

func titleArgs(pane, title string) []string {
	return []string{"cli", "set-tab-title", "--pane-id", pane, "--", title}
}
