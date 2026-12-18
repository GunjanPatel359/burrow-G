package commands

import (
	"slices"
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// deleteEnv has "work" on two sessions, "bug" on one and "idle" on none.
func deleteEnv(t *testing.T) command.Env {
	t.Helper()
	env := testEnv(t)
	a, b := session.Session{Agent: "claude", ID: "a"}, session.Session{Agent: "claude", ID: "b"}
	if err := env.Store.Save("claude", []session.Session{a, b}); err != nil {
		t.Fatal(err)
	}
	for _, l := range []struct {
		s    session.Session
		name string
	}{{a, "work"}, {b, "work"}, {b, "bug"}} {
		if _, err := env.Store.ToggleLabel(l.s, l.name); err != nil {
			t.Fatal(err)
		}
	}
	if err := env.Store.CreateLabel("idle"); err != nil {
		t.Fatal(err)
	}
	return env
}

// The event carries the label's own spelling, as the question shows it.
func TestDeleteLabel_ReturnsEvent(t *testing.T) {
	svc := New(deleteEnv(t))
	for line, name := range map[string]string{"delete-label work": "work", "delete-label IDLE": "idle"} {
		if ev, err := svc.Run(line); err != nil || ev != (event.DeleteLabel{Name: name}) {
			t.Errorf("Run(%q) = %#v, %v; want %q", line, ev, err, name)
		}
	}
}

func TestDeleteLabel_Errors(t *testing.T) {
	svc := New(deleteEnv(t))
	for line, want := range map[string]string{
		"delete-label":      "label needs a name",
		"delete-label none": `no label "none"`,
	} {
		if ev, err := svc.Run(line); err == nil || err.Error() != want {
			t.Errorf("Run(%q) = %#v, %v; want %q", line, ev, err, want)
		}
	}
}

func TestDeleteLabel_SuggestsLabelsWithCounts(t *testing.T) {
	svc := New(deleteEnv(t))
	want := []command.Suggestion{{Text: "bug", Hint: "1 session"}, {Text: "idle", Hint: "no sessions"}, {Text: "work", Hint: "2 sessions"}}
	if got := svc.Suggest("delete-label "); !slices.Equal(got, want) {
		t.Errorf("Suggest = %+v, want %+v", got, want)
	}
}
