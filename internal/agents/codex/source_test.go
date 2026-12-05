package codex

import (
	"errors"
	"slices"
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

var _ agents.Source = Source{}

func TestList(t *testing.T) {
	src := Source{Home: "testdata"}
	if src.Name() != "codex" {
		t.Errorf("Name() = %q, want codex", src.Name())
	}

	got, err := src.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d sessions, want 2 (subagent skipped): %+v", len(got), got)
	}

	byID := map[string]session.Session{}
	for _, s := range got {
		byID[s.ID] = s
	}
	if s := byID["c1"]; s.Agent != "codex" || s.Title != "add retry logic" || s.Dir != "/tmp/c" {
		t.Errorf("c1 = %+v", s)
	}
	if s := byID["c2"]; s.Title != "Named thread" || s.Dir != "/tmp/d" {
		t.Errorf("c2 = %+v", s)
	}
}

func TestList_NoSessionsFolder(t *testing.T) {
	if _, err := (Source{Home: t.TempDir()}).List(); !errors.Is(err, agents.ErrMissing) {
		t.Errorf("err = %v, want agents.ErrMissing", err)
	}
}

func TestResumeCommand(t *testing.T) {
	got := Source{}.ResumeCommand(session.Session{ID: "c1"})
	want := []string{"codex", "resume", "c1"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The command each CLI's --help documents for a first prompt (spec 0004).
func TestStartCommand(t *testing.T) {
	if got, want := (Source{}).StartCommand("hi"), []string{"codex", "hi"}; !slices.Equal(got, want) {
		t.Errorf("StartCommand() = %q, want %q", got, want)
	}
}

// SessionFiles is the rollout alone: session_index.jsonl is every thread's.
func TestSessionFiles(t *testing.T) {
	root, paths, err := Source{Home: "testdata"}.SessionFiles(session.Session{ID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"sessions/2026/11/01/rollout-a.jsonl"}
	if root != "testdata" || !slices.Equal(paths, want) {
		t.Errorf("SessionFiles() = %q, %q; want testdata, %q", root, paths, want)
	}
	if _, _, err := (Source{Home: "testdata"}).SessionFiles(session.Session{ID: "nope"}); err == nil {
		t.Error("want an error for a session that isn't there")
	}
}
