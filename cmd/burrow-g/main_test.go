package main

import (
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/terminal"
)

const gnomeScreen, tmuxSocket, jetbrains = "/org/gnome/x", "/tmp/tmux-1000/default,123,0", "JetBrains-JediTerm"

// Which terminal wins when several match. Each terminal's own variables are
// tested next to it (internal/terminal/<name>/).
func TestTerminalsOrder(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want string
	}{
		{"unknown terminal", map[string]string{}, "plain"},
		{"GNOME Terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
		// GoLand started from GNOME inherits its variables, but tabs would open in GNOME, not GoLand.
		{"GoLand's terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen, "TERMINAL_EMULATOR": jetbrains}, "plain"},
		// ssh and screen started from a GNOME tab keep its variables (#60).
		{"ssh from GNOME Terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen, "SSH_CONNECTION": "10.0.0.2 5 10.0.0.1 22"}, "plain"},
		{"screen in GNOME Terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen, "STY": "1234.pts-0.host"}, "plain"},
		{"tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color"}, "tmux"},
		{"tmux inside GNOME Terminal", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "tmux"},
		// A tmux window opens inside tmux, whichever terminal or connection tmux runs in.
		{"tmux inside GoLand's terminal", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "TERMINAL_EMULATOR": jetbrains}, "tmux"},
		{"tmux over ssh", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "SSH_CONNECTION": "10.0.0.2 5 10.0.0.1 22"}, "tmux"},
		// A program started from tmux inherits TMUX but sets its own TERM: the window would open in a hidden tmux.
		{"GoLand started from tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color", "TERMINAL_EMULATOR": jetbrains}, "plain"},
		{"GNOME Terminal started from tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(k string) string { return tt.vars[k] }
			if got := terminal.Detect(terminals, getenv).Name(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
