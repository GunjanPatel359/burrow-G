package terminal

import (
	"errors"
	"slices"
	"testing"
)

func TestWithPath(t *testing.T) {
	argv := []string{"claude", "--resume", "abc"}

	t.Run("uses sh from PATH lookup", func(t *testing.T) {
		var looked string
		lookPath := func(name string) (string, error) {
			looked = name
			if name != "sh" {
				return "", errors.New("unexpected lookup")
			}
			return "/nix/store/abc/bin/sh", nil
		}
		got := WithPath(lookPath, "/nix/store/path", argv)
		want := []string{
			"/nix/store/abc/bin/sh", "-c", `PATH=$1; export PATH; shift; exec "$@"`,
			"sh", "/nix/store/path", "claude", "--resume", "abc",
		}
		if looked != "sh" {
			t.Errorf("looked up %q, want sh", looked)
		}
		if !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	})

	t.Run("runs argv unchanged without sh", func(t *testing.T) {
		lookPath := func(string) (string, error) { return "", errors.New("not found") }
		if got := WithPath(lookPath, "/usr/bin", argv); !slices.Equal(got, argv) {
			t.Errorf("got %q, want %q", got, argv)
		}
	})

	t.Run("runs argv unchanged without PATH", func(t *testing.T) {
		called := false
		lookPath := func(string) (string, error) {
			called = true
			return "/bin/sh", nil
		}
		if got := WithPath(lookPath, "", argv); !slices.Equal(got, argv) {
			t.Errorf("got %q, want %q", got, argv)
		}
		if called {
			t.Error("looked up sh with an empty PATH")
		}
	})
}
