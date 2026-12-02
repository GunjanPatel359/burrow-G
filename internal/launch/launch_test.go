package launch

import "testing"

const gnomeScreen, tmuxSocket, jetbrains = "/org/gnome/x", "/tmp/tmux-1000/default,123,0", "JetBrains-JediTerm"

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

// name is the detected terminal's name, "" for nil.
func name(term Terminal) string {
	if term == nil {
		return ""
	}
	return term.Name()
}

// Which terminal wins when several match. Each terminal's own variables are
// tested next to it (tmux_test.go, gnome_test.go).
func TestDetect(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want string // "" means nil
	}{
		{"unknown terminal", map[string]string{}, ""},
		{"GNOME Terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
		// GoLand started from GNOME inherits its variables, but tabs would open in GNOME, not GoLand.
		{"GoLand's terminal", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen, "TERMINAL_EMULATOR": jetbrains}, ""},
		{"tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color"}, "tmux"},
		{"tmux inside GNOME Terminal", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "tmux"},
		// A tmux window opens inside tmux, whichever terminal tmux runs in.
		{"tmux inside GoLand's terminal", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "TERMINAL_EMULATOR": jetbrains}, "tmux"},
		// A program started from tmux inherits TMUX but sets its own TERM: the window would open in a hidden tmux.
		{"GoLand started from tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color", "TERMINAL_EMULATOR": jetbrains}, ""},
		{"GNOME Terminal started from tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := name(Detect(env(tt.vars))); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
