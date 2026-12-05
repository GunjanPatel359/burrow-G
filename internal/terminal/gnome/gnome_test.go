package gnome

import (
	"slices"
	"testing"
)

func TestDetect(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want bool
	}{
		{"GNOME_TERMINAL_SCREEN", map[string]string{"GNOME_TERMINAL_SCREEN": "/org/gnome/x"}, true},
		{"GNOME_TERMINAL_SERVICE", map[string]string{"GNOME_TERMINAL_SERVICE": ":1.42"}, true},
		{"neither", map[string]string{"TERM": "xterm-256color"}, false},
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
	got := args("/home/u/proj", "Fix auth", []string{"claude", "--resume", "abc"})
	want := []string{"--tab", "--title=Fix auth", "--working-directory=/home/u/proj", "--", "claude", "--resume", "abc"}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestOpenTab_RunsGnomeTerminal(t *testing.T) {
	var gotName string
	var gotArgs []string
	g := Terminal{Run: func(name string, args ...string) error {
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
