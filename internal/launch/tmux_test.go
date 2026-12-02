package launch

import (
	"slices"
	"testing"
)

func TestDetectTmux(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want string
	}{
		{"tmux pane", map[string]string{"TMUX": tmuxSocket, "TERM": "tmux-256color"}, "tmux"},
		{"screen TERM", map[string]string{"TMUX": tmuxSocket, "TERM": "screen-256color"}, "tmux"},
		// Inherited by a program started from tmux, which set its own TERM.
		{"inherited TMUX", map[string]string{"TMUX": tmuxSocket, "TERM": "xterm-256color"}, ""},
		{"TMUX without TERM", map[string]string{"TMUX": tmuxSocket}, ""},
		{"no TMUX", map[string]string{"TERM": "tmux-256color"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term, ok := detectTmux(env(tt.vars))
			if got := name(term); got != tt.want || ok != (tt.want != "") {
				t.Errorf("got %q, %v; want %q", got, ok, tt.want)
			}
		})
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
