package konsole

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
		{"KONSOLE_DBUS_SESSION", map[string]string{"KONSOLE_DBUS_SESSION": "/Sessions/1"}, true},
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
	tests := []struct {
		name  string
		title string
		want  string // the -p value
	}{
		{"plain", "Fix auth", "tabtitle=Fix auth"},
		// Konsole expands %d, %n, … in a tab title and has no escape; a word joiner
		// after % hides the code without showing anything.
		{"percent codes", "100% done %d", "tabtitle=100%\u2060 done %\u2060d"},
		// -p reads ; as the end of the value; a full-width ; keeps the rest of the title.
		{"semicolon", "fix a; b", "tabtitle=fix a； b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := args("/home/u/my proj", tt.title, []string{"claude", "--resume", "abc"})
			want := []string{
				"--new-tab", "--workdir", "/home/u/my proj", "-p", tt.want, "-e",
				"claude", "--resume", "abc",
			}
			if !slices.Equal(got, want) {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}

func TestOpenTab_RunsKonsole(t *testing.T) {
	var gotName string
	var gotArgs []string
	k := Terminal{
		Getenv: func(k string) string {
			if k == "PATH" {
				return "/usr/bin"
			}
			return ""
		},
		LookPath: func(name string) (string, error) { return "/custom/bin/" + name, nil },
		Run: func(name string, args ...string) error {
			gotName, gotArgs = name, args
			return nil
		},
	}
	argv := []string{"codex", "resume", "x"}
	if err := k.OpenTab("/tmp", "T", argv); err != nil {
		t.Fatal(err)
	}
	wrapped := append([]string{
		"/custom/bin/sh", "-c", `PATH=$1; export PATH; shift; exec "$@"`, "sh", "/usr/bin",
	}, argv...)
	if gotName != "konsole" || !slices.Equal(gotArgs, args("/tmp", "T", wrapped)) {
		t.Errorf("ran %q %q", gotName, gotArgs)
	}
}
