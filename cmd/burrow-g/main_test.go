package main

import (
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/terminal"
)

const gnomeScreen, tmuxSocket, jetbrains = "/org/gnome/x", "/tmp/tmux-1000/default,123,0", "JetBrains-JediTerm"
const kittySocket, konsoleSession = "unix:/tmp/kitty-123", "/Sessions/1"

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
		{"kitty", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty"}, "kitty"},
		{"WezTerm", map[string]string{"WEZTERM_PANE": "0"}, "wezterm"},
		{"Konsole", map[string]string{"KONSOLE_DBUS_SESSION": konsoleSession}, "konsole"},
		// A terminal started from GNOME Terminal inherits its variables; GNOME goes last.
		{"kitty started from GNOME Terminal", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "kitty"},
		{"WezTerm started from GNOME Terminal", map[string]string{"WEZTERM_PANE": "0", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "wezterm"},
		{"Konsole started from GNOME Terminal", map[string]string{"KONSOLE_DBUS_SESSION": konsoleSession, "GNOME_TERMINAL_SCREEN": gnomeScreen}, "konsole"},
		// Konsole and WezTerm keep the kitty variables they inherit, but set their own TERM.
		{"Konsole started from kitty", map[string]string{"KITTY_WINDOW_ID": "1", "KITTY_LISTEN_ON": kittySocket, "TERM": "xterm-256color", "KONSOLE_DBUS_SESSION": konsoleSession}, "konsole"},
		{"WezTerm started from kitty", map[string]string{"KITTY_WINDOW_ID": "1", "KITTY_LISTEN_ON": kittySocket, "TERM": "xterm-256color", "WEZTERM_PANE": "0"}, "wezterm"},
		// WezTerm and Konsole both use TERM=xterm-256color: nothing tells this case
		// apart, and WezTerm wins (a known limit, in the README).
		{"Konsole started from WezTerm", map[string]string{"WEZTERM_PANE": "0", "KONSOLE_DBUS_SESSION": konsoleSession}, "wezterm"},
		{"tmux inside kitty", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "KITTY_WINDOW_ID": "1"}, "tmux"},
		// Over ssh, in screen and in IDE terminals, the tab would open somewhere the user can't see.
		{"GoLand started from kitty", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty", "TERMINAL_EMULATOR": jetbrains}, "plain"},
		{"ssh from kitty", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty", "SSH_CONNECTION": "10.0.0.2 5 10.0.0.1 22"}, "plain"},
		{"ssh from WezTerm", map[string]string{"WEZTERM_PANE": "0", "SSH_CONNECTION": "10.0.0.2 5 10.0.0.1 22"}, "plain"},
		{"VS Code started from GNOME Terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen, "TERM_PROGRAM": "vscode"}, "plain"},
		{"VS Code started from WezTerm", map[string]string{"WEZTERM_PANE": "0", "TERM_PROGRAM": "vscode"}, "plain"},
		{"VS Code started from Konsole", map[string]string{"KONSOLE_DBUS_SESSION": konsoleSession, "TERM_PROGRAM": "vscode"}, "plain"},
		// kitty sets TERM=xterm-kitty, so it wins over what it inherited.
		{"kitty started from WezTerm", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty", "WEZTERM_PANE": "0"}, "kitty"},
		{"kitty started from Konsole", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty", "KONSOLE_DBUS_SESSION": konsoleSession}, "kitty"},
		// gnome-terminal passes KONSOLE_DBUS_SESSION on to its tabs: Konsole wins (a known limit, in the README).
		{"GNOME Terminal started from Konsole", map[string]string{"KONSOLE_DBUS_SESSION": konsoleSession, "GNOME_TERMINAL_SCREEN": gnomeScreen}, "konsole"},
		{"screen in Konsole", map[string]string{"KONSOLE_DBUS_SESSION": konsoleSession, "STY": "1234.pts-0.host"}, "plain"},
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
