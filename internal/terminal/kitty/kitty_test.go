package kitty

import (
	"errors"
	"slices"
	"testing"
)

const socket = "unix:@kitty-1234"

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestDetect(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want bool
	}{
		{"remote control on", map[string]string{"KITTY_WINDOW_ID": "1", "KITTY_LISTEN_ON": socket, "TERM": "xterm-kitty"}, true},
		// Still kitty: enter must say how to turn remote control on, not resume in place.
		{"remote control off", map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty"}, true},
		{"no window", map[string]string{"KITTY_LISTEN_ON": socket, "TERM": "xterm-kitty"}, false},
		// A terminal started from kitty keeps KITTY_WINDOW_ID but sets its own TERM.
		{"inherited KITTY_WINDOW_ID", map[string]string{"KITTY_WINDOW_ID": "1", "KITTY_LISTEN_ON": socket, "TERM": "xterm-256color"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Terminal{}).Detect(env(tt.vars)); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestArgs(t *testing.T) {
	got := args(socket, "/home/u/.local/bin:/usr/bin", "/home/u/my proj", "-Fix auth", []string{"claude", "--resume", "abc"})
	want := []string{
		"@", "--to", socket, "launch", "--type=tab", "--env=PATH=/home/u/.local/bin:/usr/bin",
		"--cwd=/home/u/my proj", "--tab-title=-Fix auth", "--", "claude", "--resume", "abc",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestOpenTab(t *testing.T) {
	argv := []string{"codex", "resume", "x"}
	t.Run("runs kitty over the socket", func(t *testing.T) {
		var gotName string
		var gotArgs []string
		k := Terminal{
			Getenv: env(map[string]string{"KITTY_WINDOW_ID": "7", "KITTY_LISTEN_ON": socket, "PATH": "/usr/bin"}),
			Run: func(name string, args ...string) error {
				gotName, gotArgs = name, args
				return nil
			},
		}
		if err := k.OpenTab("/tmp", "T", argv); err != nil {
			t.Fatal(err)
		}
		if gotName != "kitty" || !slices.Equal(gotArgs, args(socket, "/usr/bin", "/tmp", "T", argv)) {
			t.Errorf("ran %q %q", gotName, gotArgs)
		}
	})
	// Without a socket kitty @ would talk through this terminal and race the TUI for its input.
	t.Run("no socket", func(t *testing.T) {
		k := Terminal{
			Getenv: env(map[string]string{"KITTY_WINDOW_ID": "7"}),
			Run: func(name string, args ...string) error {
				t.Errorf("ran %q %q without a socket", name, args)
				return nil
			},
		}
		if err := k.OpenTab("/tmp", "T", argv); !errors.Is(err, errRemoteOff) {
			t.Errorf("got %v, want errRemoteOff", err)
		}
	})
}
