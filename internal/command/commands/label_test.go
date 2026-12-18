package commands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

func TestLabel_ReturnsEvent(t *testing.T) {
	s := session.Session{Agent: "claude", ID: "a", Title: "Fix auth"}
	svc := New(testEnv(t))
	svc.Select(command.Selected{Session: &s})
	for line, name := range map[string]string{
		"label work":            "work",
		"label client   x":      "client x",
		`label "  client  x "`:  "client x",
		"label 👨\u200d👩\u200d👧": "👨\u200d👩\u200d👧", // the joiners are part of the emoji
		"label 🏴\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f": "🏴\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f", // England's flag: invisible tags follow the flag
		"label עבודה":                      "עבודה", // right to left by itself, without controls
		`label "@me"`:                      "@me",
		"label " + strings.Repeat("क", 40): strings.Repeat("क", 40),
	} {
		if ev, err := svc.Run(line); err != nil || ev != (event.Label{Session: s, Name: name}) {
			t.Errorf("Run(%q) = %#v, %v; want %q", line, ev, err, name)
		}
	}
}

func TestLabel_Errors(t *testing.T) {
	s := session.Session{Agent: "claude", ID: "a"}
	for _, c := range []struct {
		sel  command.Selected
		line string
		want string
	}{
		{command.Selected{Session: &s}, "label", "label needs a name"},
		{command.Selected{Session: &s}, `label " "`, "label needs a name"},
		{command.Selected{Session: &s}, "label \u200b \u200b", "label needs a name"}, // zero-width spaces: nothing to see in the row
		{command.Selected{Session: &s}, "label " + strings.Repeat("x", 41), "a label is at most 40 characters"},
		{command.Selected{Session: &s}, "label a\x1b[31mb", "a label can't have control characters"},
		{command.Selected{}, "label work", "select a session first"},
		{command.Selected{}, "label", "select a session first"},
		{command.Selected{Session: &s, InTrash: true}, "label work", "restore the session first"},
	} {
		svc := New(testEnv(t))
		svc.Select(c.sel)
		if ev, err := svc.Run(c.line); err == nil || err.Error() != c.want {
			t.Errorf("Run(%q) = %#v, %v; want %q", c.line, ev, err, c.want)
		}
	}
}

// A character that sets the text direction, like U+202E, would also reorder
// what the row draws after the label.
func TestLabel_RefusesDirectionCharacters(t *testing.T) {
	s := session.Session{Agent: "claude", ID: "a"}
	svc := New(testEnv(t))
	svc.Select(command.Selected{Session: &s})
	for _, r := range "\u061c\u200e\u200f\u202a\u202b\u202c\u202d\u202e\u2066\u2067\u2068\u2069" {
		for _, name := range []string{string(r) + "work", "wo" + string(r) + "rk", "work" + string(r)} {
			ev, err := svc.Run("label " + name)
			if want := "a label can't have text direction characters"; err == nil || err.Error() != want {
				t.Errorf("Run(label %+q) = %#v, %v; want %q", name, ev, err, want)
			}
		}
	}
}

func TestLabel_SuggestMarksTheSessions(t *testing.T) {
	env := testEnv(t)
	a, b := session.Session{Agent: "claude", ID: "a"}, session.Session{Agent: "claude", ID: "b"}
	if err := env.Store.Save("claude", []session.Session{a, b}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"work", "bug"} {
		if _, err := env.Store.ToggleLabel(b, name); err != nil {
			t.Fatal(err)
		}
	}
	svc := New(env)
	svc.Select(command.Selected{Session: &b, Labels: []string{"work"}})
	if got, want := svc.Suggest("label "), []command.Suggestion{{Text: "bug"}, {Text: "work", Hint: "✓"}}; !slices.Equal(got, want) {
		t.Errorf("Suggest = %+v, want %+v", got, want)
	}
	// The bar hides an error while it has rows, so there are none without a
	// session to label.
	for _, sel := range []command.Selected{{}, {Session: &a, InTrash: true}} {
		svc.Select(sel)
		if got := svc.Suggest("label "); len(got) != 0 {
			t.Errorf("Suggest without a session = %+v", got)
		}
	}
}
