package macos

import (
	"slices"
	"strings"
	"testing"
)

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestDetect(t *testing.T) {
	tests := []struct {
		name string
		vars map[string]string
		want bool
	}{
		{"Terminal.app", map[string]string{"TERM_PROGRAM": "Apple_Terminal"}, true},
		{"iTerm2", map[string]string{"TERM_PROGRAM": "iTerm.app"}, true},
		{"VS Code", map[string]string{"TERM_PROGRAM": "vscode"}, false},
		{"WezTerm", map[string]string{"TERM_PROGRAM": "WezTerm"}, false},
		{"nothing", map[string]string{"TERM": "xterm-256color"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Terminal{}).Detect(env(tt.vars)); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCommand(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		argv []string
		want string
	}{
		{
			"plain",
			"/home/u/proj",
			[]string{"claude", "--resume", "abc"},
			`cd -- '/home/u/proj' && exec 'claude' '--resume' 'abc'`,
		},
		{
			"quotes and spaces",
			"/home/u/my proj",
			[]string{"claude", "--resume", "it's a \"test\""},
			`cd -- '/home/u/my proj' && exec 'claude' '--resume' 'it'\''s a "test"'`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := command(tt.dir, tt.argv); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestQuote(t *testing.T) {
	got := quote("a \"b\" \\c\n")
	if want := `"a \"b\" \\c\n"`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestArgs(t *testing.T) {
	dir, title := "/home/u/my proj", `-Fix "auth" 100%`
	argv := []string{"claude", "--resume", "abc"}
	cmd := `cd -- '/home/u/my proj' && exec 'claude' '--resume' 'abc'`

	terminal := args(appleTerminal, dir, title, argv)
	if len(terminal) != 2 || terminal[0] != "-e" {
		t.Fatalf("Terminal args: %q", terminal)
	}
	for _, want := range []string{
		`tell application "Terminal"`,
		`do script "` + cmd + `"`,
		`set custom title of newTab to "-Fix \"auth\" 100%"`,
		`set title displays custom title of newTab to true`,
	} {
		if !strings.Contains(terminal[1], want) {
			t.Errorf("Terminal script missing %q:\n%s", want, terminal[1])
		}
	}

	iterm := args(iterm2, dir, title, argv)
	if len(iterm) != 2 || iterm[0] != "-e" {
		t.Fatalf("iTerm args: %q", iterm)
	}
	for _, want := range []string{
		`tell application id "com.googlecode.iterm2"`,
		`tell current window`,
		`create tab with default profile)`,
		`write text "` + cmd + `"`,
		`set name to "-Fix \"auth\" 100%"`,
	} {
		if !strings.Contains(iterm[1], want) {
			t.Errorf("iTerm script missing %q:\n%s", want, iterm[1])
		}
	}
}

func TestOpenTab(t *testing.T) {
	argv := []string{"codex", "resume", "x"}
	tests := []struct {
		name string
		app  string
		want []string
	}{
		{"Terminal.app", appleTerminal, args(appleTerminal, "/tmp", "T", argv)},
		{"iTerm2", iterm2, args(iterm2, "/tmp", "T", argv)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotName string
			var gotArgs []string
			m := Terminal{
				Getenv: env(map[string]string{"TERM_PROGRAM": tt.app}),
				Run: func(name string, args ...string) error {
					gotName, gotArgs = name, args
					return nil
				},
			}
			if err := m.OpenTab("/tmp", "T", argv); err != nil {
				t.Fatal(err)
			}
			if gotName != "osascript" || !slices.Equal(gotArgs, tt.want) {
				t.Errorf("ran %q %q\nwant osascript %q", gotName, gotArgs, tt.want)
			}
		})
	}
}

func TestOpenTabRejectsOldITerm2(t *testing.T) {
	tests := []struct {
		version string
		tooOld  bool
	}{
		{"2.1.4", true},
		{"2.9.20140903", true},
		{"3.0.0", false},
		{"3.5.14", false},
		{"", false},
		{"dev", false},
	}
	for _, tt := range tests {
		name := tt.version
		if name == "" {
			name = "unknown"
		}
		t.Run(name, func(t *testing.T) {
			ran := false
			m := Terminal{
				Getenv: env(map[string]string{"TERM_PROGRAM": iterm2, "TERM_PROGRAM_VERSION": tt.version}),
				Run: func(string, ...string) error {
					ran = true
					return nil
				},
			}
			err := m.OpenTab("/tmp", "T", []string{"codex", "resume", "x"})
			if tt.tooOld {
				want := "iTerm2 3 or newer is required (found " + tt.version + ")"
				if err == nil || err.Error() != want {
					t.Errorf("got %v, want %q", err, want)
				}
				if ran {
					t.Error("osascript ran for an unsupported iTerm2 version")
				}
				return
			}
			if err != nil || !ran {
				t.Errorf("err %v, ran %v; want osascript run", err, ran)
			}
		})
	}
}
