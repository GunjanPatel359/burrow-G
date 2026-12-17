package wezterm

import (
	"errors"
	"slices"
	"testing"
)

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestDetect(t *testing.T) {
	if !(Terminal{}).Detect(env(map[string]string{"WEZTERM_PANE": "3"})) {
		t.Error("WEZTERM_PANE set: want WezTerm")
	}
	if (Terminal{}).Detect(env(map[string]string{"WEZTERM_EXECUTABLE_DIR": "/opt/wez"})) {
		t.Error("no WEZTERM_PANE: want no match")
	}
}

// WezTerm puts its folder in WEZTERM_EXECUTABLE_DIR; it may not be on PATH (AppImage, macOS app).
func TestProgram(t *testing.T) {
	if got := program(env(map[string]string{"WEZTERM_EXECUTABLE_DIR": "/opt/wez"})); got != "/opt/wez/wezterm" {
		t.Errorf("got %q, want /opt/wez/wezterm", got)
	}
	if got := program(env(nil)); got != "wezterm" {
		t.Errorf("got %q, want wezterm", got)
	}
}

func TestArgs(t *testing.T) {
	got := spawnArgs("/home/u/my proj", []string{"claude", "--resume", "abc"})
	want := []string{"cli", "spawn", "--cwd", "/home/u/my proj", "--", "claude", "--resume", "abc"}
	if !slices.Equal(got, want) {
		t.Errorf("spawn: got  %q\nwant %q", got, want)
	}
	// -- keeps a title starting with - from being read as an option.
	title := titleArgs("17", "-Fix auth")
	if want := []string{"cli", "set-tab-title", "--pane-id", "17", "--", "-Fix auth"}; !slices.Equal(title, want) {
		t.Errorf("title: got  %q\nwant %q", title, want)
	}
}

// call is one program run by a fake Output.
type call struct {
	name string
	args []string
}

func TestOpenTab(t *testing.T) {
	argv := []string{"codex", "resume", "x"}
	exe := "/opt/wez/wezterm"
	wrapped := append([]string{
		"/custom/bin/sh", "-c", `PATH=$1; export PATH; shift; exec "$@"`, "sh", "/usr/bin",
	}, argv...)
	tests := []struct {
		name    string
		spawn   error // error from cli spawn
		title   error // error from cli set-tab-title
		wantErr string
		want    []call
	}{
		{
			"spawns, then titles the new pane", nil, nil, "",
			[]call{{exe, spawnArgs("/tmp", wrapped)}, {exe, titleArgs("17", "T")}},
		},
		{
			"spawn fails", errors.New("wezterm: failed to connect to GUI"), nil, "wezterm: failed to connect to GUI",
			[]call{{exe, spawnArgs("/tmp", wrapped)}},
		},
		{
			// WezTerm before 20230408 has no set-tab-title; the tab is open, so that is no error.
			"title fails", nil, errors.New("wezterm: unrecognized subcommand"), "",
			[]call{{exe, spawnArgs("/tmp", wrapped)}, {exe, titleArgs("17", "T")}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []call
			w := Terminal{
				Getenv:   env(map[string]string{"WEZTERM_EXECUTABLE_DIR": "/opt/wez", "PATH": "/usr/bin"}),
				LookPath: func(name string) (string, error) { return "/custom/bin/" + name, nil },
				Output: func(name string, args ...string) (string, error) {
					got = append(got, call{name, args})
					if args[1] == "spawn" {
						return "17\n", tt.spawn
					}
					return "", tt.title
				},
			}
			err := w.OpenTab("/tmp", "T", argv)
			if (err == nil && tt.wantErr != "") || (err != nil && err.Error() != tt.wantErr) {
				t.Errorf("err %v, want %q", err, tt.wantErr)
			}
			if !slices.EqualFunc(got, tt.want, func(a, b call) bool { return a.name == b.name && slices.Equal(a.args, b.args) }) {
				t.Errorf("ran %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestOpenTabWithoutShell(t *testing.T) {
	argv := []string{"codex", "resume", "x"}
	var first []string
	calls := 0
	w := Terminal{
		Getenv:   env(map[string]string{"PATH": "/usr/bin"}),
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
		Output: func(name string, args ...string) (string, error) {
			calls++
			if calls == 1 {
				first = args
				return "17\n", nil
			}
			return "", nil
		},
	}
	if err := w.OpenTab("/tmp", "T", argv); err != nil {
		t.Fatal(err)
	}
	if want := spawnArgs("/tmp", argv); !slices.Equal(first, want) {
		t.Errorf("spawn: got  %q\nwant %q", first, want)
	}
}
