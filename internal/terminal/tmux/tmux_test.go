package tmux

import (
	"slices"
	"testing"
)

const socket = "/tmp/tmux-1000/default,123,0"

func TestDetect(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want bool
	}{
		{"tmux pane", map[string]string{"TMUX": socket, "TERM": "tmux-256color"}, true},
		{"screen TERM", map[string]string{"TMUX": socket, "TERM": "screen-256color"}, true},
		// Inherited by a program started from tmux, which set its own TERM.
		{"inherited TMUX", map[string]string{"TMUX": socket, "TERM": "xterm-256color"}, false},
		{"TMUX without TERM", map[string]string{"TMUX": socket}, false},
		{"no TMUX", map[string]string{"TERM": "tmux-256color"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Terminal{}).Detect(func(k string) string { return tt.vars[k] }); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestArgs(t *testing.T) {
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
			got := args("/home/u/my proj", "-Fix auth", tt.argv)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

// tmux expands #-formats in the folder and window name, and reads an argument
// ending in ; as the end of a command.
func TestArgs_Escapes(t *testing.T) {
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
			got := args(tt.dir, tt.title, tt.argv)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestOpenTab_RunsTmux(t *testing.T) {
	var gotName string
	var gotArgs []string
	tm := Terminal{Run: func(name string, args ...string) error {
		gotName, gotArgs = name, args
		return nil
	}}

	if err := tm.OpenTab("/tmp", "T", []string{"codex", "resume", "x"}); err != nil {
		t.Fatal(err)
	}
	if gotName != "tmux" || !slices.Equal(gotArgs, args("/tmp", "T", []string{"codex", "resume", "x"})) {
		t.Errorf("ran %q %q", gotName, gotArgs)
	}
}
