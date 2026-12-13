package codex

import (
	"errors"
	"os"
	"path/filepath"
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

func TestList_SkipsUnreadableFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read any folder")
	}
	home := t.TempDir()
	good := filepath.Join(home, "sessions", "2025", "01", "02")
	bad := filepath.Join(home, "sessions", "2025", "01", "03")
	for _, d := range []string{good, bad} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join("testdata", "sessions", "2025", "01", "01", "rollout-c1.jsonl"))
	if err != nil {
		matches, _ := filepath.Glob("testdata/sessions/*/*/*/rollout-*.jsonl")
		if len(matches) == 0 {
			t.Fatal("no rollout fixture")
		}
		if data, err = os.ReadFile(matches[0]); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(good, "rollout-x.jsonl"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(bad, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(bad, 0o755) })

	got, err := (Source{Home: home}).List()
	if err != nil {
		t.Fatalf("List failed on unreadable folder: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("got %d sessions, want 1", len(got))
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

// Trash moves the rollout into dir and Restore brings it back; the shared
// thread index stays.
func TestTrashRestore(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	rollout := "sessions/2026/11/01/rollout-a.jsonl"
	for _, p := range []string{rollout, "session_index.jsonl"} {
		data, err := os.ReadFile(filepath.Join("testdata", p))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(home, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, p), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src, s := Source{Home: home}, session.Session{ID: "c1"}

	if err := src.Trash(s, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, rollout)); err != nil {
		t.Errorf("rollout not in the trash: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "session_index.jsonl")); err != nil {
		t.Errorf("shared index moved: %v", err)
	}
	if err := src.Restore(s, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, rollout)); err != nil {
		t.Errorf("rollout not restored: %v", err)
	}
}
