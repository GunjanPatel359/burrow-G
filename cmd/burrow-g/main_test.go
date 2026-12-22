package main

import (
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/agents/claude"
	"github.com/GunjanPatel359/burrow-G/internal/agents/codex"
	"github.com/GunjanPatel359/burrow-G/internal/agents/opencode"
	"github.com/GunjanPatel359/burrow-G/internal/terminal"
)

const gnomeScreen, tmuxSocket, jetbrains = "/org/gnome/x", "/tmp/tmux-1000/default,123,0", "JetBrains-JediTerm"
const kittySocket, konsoleSession = "unix:/tmp/kitty-123", "/Sessions/1"

func TestAgentSources(t *testing.T) {
	tests := []struct {
		name                      string
		env                       map[string]string
		claude, codex, opencodeDB string
	}{
		{"defaults", nil, "/h/.claude", "/h/.codex", "/h/.local/share/opencode/opencode.db"},
		{"relocated", map[string]string{"CLAUDE_CONFIG_DIR": "/c", "CODEX_HOME": "/x", "XDG_DATA_HOME": "/d"},
			"/c", "/x", "/d/opencode/opencode.db"},
		// Each variable moves only its own agent.
		{"claude only", map[string]string{"CLAUDE_CONFIG_DIR": "/c"}, "/c", "/h/.codex", "/h/.local/share/opencode/opencode.db"},
		{"codex only", map[string]string{"CODEX_HOME": "/x"}, "/h/.claude", "/x", "/h/.local/share/opencode/opencode.db"},
		{"opencode only", map[string]string{"XDG_DATA_HOME": "/d"}, "/h/.claude", "/h/.codex", "/d/opencode/opencode.db"},
		{"relative ignored", map[string]string{"CLAUDE_CONFIG_DIR": "rel", "CODEX_HOME": "rel", "XDG_DATA_HOME": "rel"},
			"/h/.claude", "/h/.codex", "/h/.local/share/opencode/opencode.db"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotC, gotX, gotO string
			for _, s := range agentSources(func(k string) string { return tt.env[k] }, "/h") {
				switch s := s.(type) {
				case claude.Source:
					gotC = s.Home
				case codex.Source:
					gotX = s.Home
				case opencode.Source:
					gotO = s.DBPath
				}
			}
			if gotC != tt.claude || gotX != tt.codex || gotO != tt.opencodeDB {
				t.Errorf("got claude=%q codex=%q opencode=%q", gotC, gotX, gotO)
			}
		})
	}
}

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
		{"macOS Terminal", map[string]string{"TERM_PROGRAM": "Apple_Terminal"}, "macos"},
		{"iTerm2", map[string]string{"TERM_PROGRAM": "iTerm.app"}, "macos"},
		{"VS Code in macOS Terminal", map[string]string{"TERM_PROGRAM": "vscode"}, "plain"},
		{"ssh from macOS Terminal", map[string]string{"TERM_PROGRAM": "Apple_Terminal", "SSH_CONNECTION": "10.0.0.2 5 10.0.0.1 22"}, "plain"},
		{"screen in macOS Terminal", map[string]string{"TERM_PROGRAM": "Apple_Terminal", "STY": "1234.pts-0.host"}, "plain"},
		// Programs started from Terminal.app inherit TERM_PROGRAM; the inner terminal wins.
		{"WezTerm started from macOS Terminal", map[string]string{"TERM_PROGRAM": "Apple_Terminal", "WEZTERM_PANE": "0"}, "wezterm"},
		{"GNOME Terminal started from macOS Terminal", map[string]string{"TERM_PROGRAM": "Apple_Terminal", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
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
