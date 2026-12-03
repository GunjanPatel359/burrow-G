package codex

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/session"
)

var _ session.Source = Source{}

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
	if _, err := (Source{Home: t.TempDir()}).List(); !errors.Is(err, session.ErrMissing) {
		t.Errorf("err = %v, want session.ErrMissing", err)
	}
}

func TestList_DuplicateIDKeepsNewest(t *testing.T) {
	home := t.TempDir()
	meta := `{"type":"session_meta","payload":{"id":"dup","cwd":"/tmp/x"}}` + "\n"
	old := filepath.Join(home, "sessions", "2026", "11", "01", "rollout-old.jsonl")
	fresh := filepath.Join(home, "sessions", "2026", "11", "02", "rollout-new.jsonl")
	for _, p := range []string{old, fresh} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(meta), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}

	got, err := (Source{Home: home}).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d sessions, want 1: %+v", len(got), got)
	}
	if !got[0].LastUsed.After(past.Add(time.Minute)) {
		t.Errorf("kept the older file: %v", got[0].LastUsed)
	}
}

func TestResumeCommand(t *testing.T) {
	got := Source{}.ResumeCommand(session.Session{ID: "c1"})
	want := []string{"codex", "resume", "c1"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDelete_NotSupported(t *testing.T) {
	if err := (Source{}).Delete(session.Session{ID: "c1"}, t.TempDir()); err == nil {
		t.Error("want an error: delete is not supported for codex yet")
	}
}

// The command each CLI's --help documents for a first prompt (spec 0004).
func TestStartCommand(t *testing.T) {
	if got, want := (Source{}).StartCommand("hi"), []string{"codex", "hi"}; !slices.Equal(got, want) {
		t.Errorf("StartCommand() = %q, want %q", got, want)
	}
}
