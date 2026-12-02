package launch

import (
	"slices"
	"testing"
)

func TestDetectGnome(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want string
	}{
		{"GNOME_TERMINAL_SCREEN", map[string]string{"GNOME_TERMINAL_SCREEN": gnomeScreen}, "gnome-terminal"},
		{"GNOME_TERMINAL_SERVICE", map[string]string{"GNOME_TERMINAL_SERVICE": ":1.42"}, "gnome-terminal"},
		{"neither", map[string]string{"TERM": "xterm-256color"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term, ok := detectGnome(env(tt.vars))
			if got := name(term); got != tt.want || ok != (tt.want != "") {
				t.Errorf("got %q, %v; want %q", got, ok, tt.want)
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
