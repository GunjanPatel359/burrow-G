package terminal

import "testing"

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

// fake matches when its variable is set.
type fake struct{ Plain }

func (fake) Name() string                           { return "fake" }
func (fake) Detect(getenv func(string) string) bool { return getenv("FAKE") != "" }

func TestDetect_FirstMatchElsePlain(t *testing.T) {
	list := []Terminal{Plain{}, fake{}}
	if got := Detect(list, env(map[string]string{"FAKE": "1"})).Name(); got != "fake" {
		t.Errorf("got %q, want fake", got)
	}
	// Plain is listed first and matches over ssh, so it wins there.
	if got := Detect(list, env(map[string]string{"FAKE": "1", "SSH_CONNECTION": "1 2 3 4"})).Name(); got != "plain" {
		t.Errorf("got %q, want plain", got)
	}
	if got := Detect(nil, env(nil)).Name(); got != "plain" {
		t.Errorf("nothing listed: got %q, want plain", got)
	}
}

func TestPlain(t *testing.T) {
	for _, v := range []string{"SSH_CONNECTION", "STY", "TERMINAL_EMULATOR"} {
		if !(Plain{}).Detect(env(map[string]string{v: "x"})) {
			t.Errorf("%s set: Plain should match", v)
		}
	}
	if !(Plain{}).Detect(env(map[string]string{"TERM_PROGRAM": "vscode"})) {
		t.Error("VS Code's terminal: Plain should match")
	}
	if (Plain{}).Detect(env(map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "WezTerm"})) {
		t.Error("an ordinary terminal matched Plain")
	}
	if (Plain{}).NewTabs() || (Plain{}).OpenTab("/tmp", "t", []string{"x"}) == nil {
		t.Error("Plain must not open tabs")
	}
}
