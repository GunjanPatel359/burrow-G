package commands

import (
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

// label makes a label no session has yet; it works from anywhere.
func TestLabel_ReturnsEvent(t *testing.T) {
	svc := New(testEnv(t))
	for line, name := range map[string]string{
		"label work":           "work",
		`label "  client  x "`: "client x",
		"label client  x":      "client x",
	} {
		if ev, err := svc.Run(line); err != nil || ev != (event.NewLabel{Name: name}) {
			t.Errorf("Run(%q) = %#v, %v; want %q", line, ev, err, name)
		}
	}
}

// The name follows the label rules, and a label in use, in any case, is refused.
func TestLabel_Errors(t *testing.T) {
	env := testEnv(t)
	if err := env.Store.CreateLabel("Work"); err != nil {
		t.Fatal(err)
	}
	svc := New(env)
	for line, want := range map[string]string{
		"label":                  "label needs a name",
		"label \u202ework":       "a label can't have text direction characters",
		"label abcdefghijklmnop": "a label is at most 15 characters",
		"label WORK":             `label "Work" already exists`,
	} {
		if ev, err := svc.Run(line); err == nil || err.Error() != want {
			t.Errorf("Run(%q) = %#v, %v; want %q", line, ev, err, want)
		}
	}
}
