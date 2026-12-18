package commands

import (
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

func TestNewLabel_ReturnsEvent(t *testing.T) {
	svc := New(testEnv(t))
	for line, name := range map[string]string{
		"new-label work":           "work",
		`new-label "  client  x "`: "client x",
	} {
		if ev, err := svc.Run(line); err != nil || ev != (event.NewLabel{Name: name}) {
			t.Errorf("Run(%q) = %#v, %v; want %q", line, ev, err, name)
		}
	}
}

// It needs no session, and the name follows the label rules.
func TestNewLabel_Errors(t *testing.T) {
	env := testEnv(t)
	if err := env.Store.CreateLabel("Work"); err != nil {
		t.Fatal(err)
	}
	svc := New(env)
	for line, want := range map[string]string{
		"new-label":            "label needs a name",
		"new-label \u202ework": "a label can't have text direction characters",
		"new-label WORK":       `label "Work" already exists`,
	} {
		if ev, err := svc.Run(line); err == nil || err.Error() != want {
			t.Errorf("Run(%q) = %#v, %v; want %q", line, ev, err, want)
		}
	}
}
