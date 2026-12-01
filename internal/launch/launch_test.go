package launch

import (
	"slices"
	"testing"
	"time"
)

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestDetect(t *testing.T) {
	const gnomeScreen, tmuxSocket, jetbrains = "/org/gnome/x", "/tmp/tmux-1000/default,123,0", "JetBrains-JediTerm"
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
		{"tmux with a screen TERM", map[string]string{"TMUX": tmuxSocket, "TERM": "screen-256color"}, "tmux"},
		{"tmux inside GNOME Terminal", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "tmux"},
		// A tmux window opens inside tmux, whichever terminal tmux runs in.
		{"tmux inside GoLand's terminal", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color", "TERMINAL_EMULATOR": jetbrains}, "tmux"},
		// A program started from tmux inherits TMUX but sets its own TERM: the window would open in a hidden tmux.
		{"GoLand started from tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color", "TERMINAL_EMULATOR": jetbrains}, ""},
		{"GNOME Terminal started from tmux", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color", "GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
		{"TMUX without TERM", map[string]string{"TMUX": tmuxSocket}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term := Detect(env(tt.vars))
			got := ""
			if term != nil {
				got = term.Name()
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGnomeArgs(t *testing.T) {
	got := gnomeArgs("/home/u/proj", "Fix auth", []string{"claude", "--resume", "abc"})
	want := []string{"--tab", "--title=Fix auth", "--working-directory=/home/u/proj", "--", "claude", "--resume", "abc"}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestGnomeOpenTab_RunsGnomeTerminal(t *testing.T) {
	var gotName string
	var gotArgs []string
	g := gnome{run: func(name string, args ...string) error {
		gotName, gotArgs = name, args
		return nil
	}}

	if err := g.OpenTab("/tmp", "T", []string{"codex", "resume", "x"}); err != nil {
		t.Fatal(err)
	}
	if gotName != "gnome-terminal" || !slices.Contains(gotArgs, "--working-directory=/tmp") {
		t.Errorf("ran %q %q", gotName, gotArgs)
	}
}

func TestTmuxArgs(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		want []string
	}{
		{
			"command with arguments runs directly",
			[]string{"claude", "--resume", "abc"},
			[]string{"new-window", "-c", "/home/u/my proj", "-n", "-Fix auth", "--", "claude", "--resume", "abc"},
		},
		{
			// tmux runs a lone argument with sh -c, so it is quoted to stay one program.
			"lone argument is quoted for sh",
			[]string{"/opt/my tools/it's"},
			[]string{"new-window", "-c", "/home/u/my proj", "-n", "-Fix auth", "--", `'/opt/my tools/it'\''s'`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tmuxArgs("/home/u/my proj", "-Fix auth", tt.argv)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// tmux expands #-formats in the folder and window name, and reads an argument
// ending in ; as the end of a command.
func TestTmuxArgs_Escapes(t *testing.T) {
	tests := []struct {
		name       string
		dir, title string
		argv       []string
		want       []string
	}{
		{
			"# in folder and title",
			"/home/u/c#Sharp", `puts "Hello #{name}" #S`, []string{"claude", "--resume", "a#b"},
			[]string{"new-window", "-c", "/home/u/c##Sharp", "-n", `puts "Hello ##{name}" ##S`, "--", "claude", "--resume", "a#b"},
		},
		{
			"trailing ; anywhere",
			"/home/u/odd;", "fix the bug;", []string{"codex", "end;", ";", "mid;dle"},
			[]string{"new-window", "-c", `/home/u/odd\;`, "-n", `fix the bug\;`, "--", "codex", `end\;`, `\;`, "mid;dle"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tmuxArgs(tt.dir, tt.title, tt.argv)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestTmuxOpenTab_RunsTmux(t *testing.T) {
	var gotName string
	var gotArgs []string
	tm := tmux{run: func(name string, args ...string) error {
		gotName, gotArgs = name, args
		return nil
	}}

	if err := tm.OpenTab("/tmp", "T", []string{"codex", "resume", "x"}); err != nil {
		t.Fatal(err)
	}
	if gotName != "tmux" || !slices.Equal(gotArgs, tmuxArgs("/tmp", "T", []string{"codex", "resume", "x"})) {
		t.Errorf("ran %q %q", gotName, gotArgs)
	}
}

func TestRun_ReturnsErrorOutput(t *testing.T) {
	err := run("sh", "-c", "echo 'no server running on /tmp/tmux-0/default' >&2; exit 1")
	if err == nil || err.Error() != "sh: no server running on /tmp/tmux-0/default" {
		t.Errorf("got %v, want the program's error output", err)
	}
	if err := run("sh", "-c", "exit 1"); err == nil || err.Error() != "sh: exit status 1" {
		t.Errorf("silent failure: got %v, want sh: exit status 1", err)
	}
	if err := run("true"); err != nil {
		t.Errorf("success: got %v", err)
	}
}

// A stuck tmux server never answers; run must give up instead of leaving the status line waiting.
func TestRunWithin_GivesUp(t *testing.T) {
	begin := time.Now()
	err := runWithin(100*time.Millisecond, "sleep", "5")
	if err == nil || err.Error() != "sleep: no answer after 100ms" {
		t.Errorf("got %v, want sleep: no answer after 100ms", err)
	}
	if took := time.Since(begin); took > 2*time.Second {
		t.Errorf("took %v, want it to stop at the limit", took)
	}
}
