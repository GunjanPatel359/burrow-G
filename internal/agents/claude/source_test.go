package claude

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

var _ agents.Source = Source{}

func TestList(t *testing.T) {
	home := t.TempDir()
	projA := filepath.Join(home, "projects", "-tmp-proj-a")
	projEmpty := filepath.Join(home, "projects", "-tmp-empty")

	copyFile(t, "testdata/titled.jsonl", filepath.Join(projA, "aaa.jsonl"))
	copyFile(t, "testdata/titled.jsonl", filepath.Join(projA, "aaa", "subagents", "x.jsonl"))
	copyFile(t, "testdata/empty.jsonl", filepath.Join(projEmpty, "bbb.jsonl"))

	used := time.Date(2026, 11, 13, 10, 0, 0, 0, time.Local)
	if err := os.Chtimes(filepath.Join(projA, "aaa.jsonl"), used, used); err != nil {
		t.Fatal(err)
	}

	got, err := Source{Home: home}.List()
	if err != nil {
		t.Fatal(err)
	}

	want := session.Session{Agent: "claude", ID: "aaa", Title: "First title", Dir: "/tmp/proj-a", LastUsed: used}
	if len(got) != 1 {
		t.Fatalf("got %d sessions, want 1: %+v", len(got), got)
	}
	if got[0] != want {
		t.Errorf("got %+v\nwant %+v", got[0], want)
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestList_MissingFolder(t *testing.T) {
	if _, err := (Source{Home: filepath.Join(t.TempDir(), "nope")}).List(); !errors.Is(err, agents.ErrMissing) {
		t.Errorf("err = %v, want agents.ErrMissing", err)
	}
}

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Trash moves only this session's files into dir, in the same layout;
// Restore puts them back, and refuses while the session exists again.
func TestTrashRestore(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	own := []string{"projects/p/abc.jsonl", "projects/p/abc/subagents/x.jsonl", "file-history/abc/1"}
	for _, p := range append([]string{"projects/p/other.jsonl", "file-history/other/1", "history.jsonl"}, own...) {
		touch(t, filepath.Join(home, p))
	}
	src, s := Source{Home: home}, session.Session{ID: "abc"}

	if err := src.Trash(session.Session{ID: "nope"}, dir); err == nil {
		t.Error("Trash of a session that isn't there: want an error")
	}

	if err := src.Trash(s, dir); err != nil {
		t.Fatal(err)
	}
	for _, p := range own {
		mustExist(t, filepath.Join(dir, p), true)
		mustExist(t, filepath.Join(home, p), false)
	}
	for _, p := range []string{"projects/p/other.jsonl", "file-history/other/1", "history.jsonl"} {
		mustExist(t, filepath.Join(home, p), true)
	}

	touch(t, filepath.Join(home, "projects/p/abc.jsonl"))
	if err := src.Restore(s, dir); err == nil {
		t.Fatal("Restore over a session that exists again: want an error")
	}
	mustExist(t, filepath.Join(dir, "projects/p/abc/subagents/x.jsonl"), true)
	if err := os.Remove(filepath.Join(home, "projects/p/abc.jsonl")); err != nil {
		t.Fatal(err)
	}

	if err := src.Restore(s, dir); err != nil {
		t.Fatal(err)
	}
	for _, p := range own {
		mustExist(t, filepath.Join(home, p), true)
	}
}

func mustExist(t *testing.T, path string, want bool) {
	t.Helper()
	if _, err := os.Lstat(path); (err == nil) != want {
		t.Errorf("%s: exists = %v, want %v", path, err == nil, want)
	}
}

// The same id under two project folders (#37): Trash moves both, so the
// session doesn't come back on the next refresh, and Restore brings both.
func TestTrashRestore_TwoCopies(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	copies := []string{"projects/p1/abc.jsonl", "projects/p2/abc.jsonl", "projects/p2/abc/subagents/x.jsonl"}
	for _, p := range copies {
		touch(t, filepath.Join(home, p))
	}
	src, s := Source{Home: home}, session.Session{ID: "abc"}

	if err := src.Trash(s, dir); err != nil {
		t.Fatal(err)
	}
	for _, p := range copies {
		mustExist(t, filepath.Join(home, p), false)
		mustExist(t, filepath.Join(dir, p), true)
	}
	if err := src.Restore(s, dir); err != nil {
		t.Fatal(err)
	}
	for _, p := range copies {
		mustExist(t, filepath.Join(home, p), true)
	}
}
