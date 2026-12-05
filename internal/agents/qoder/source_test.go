package qoder

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

var _ agents.Source = Source{}

func TestParseFile(t *testing.T) {
	cases := []struct {
		file, title, cwd string
	}{
		{"testdata/titled.jsonl", "Review phase two", "/tmp/q-proj"},
		{"testdata/untitled.jsonl", "check the build", "/tmp/q-other"},
		{"testdata/empty.jsonl", "", ""},
		{"testdata/meta.jsonl", "real question here", "/tmp/meta"},
		{"testdata/command.jsonl", "/about", "/tmp/cmd"},
		{"testdata/stdout.jsonl", "what does this mean", "/tmp/out"},
	}

	for _, c := range cases {
		title, cwd, err := parseFile(c.file)
		if err != nil {
			t.Fatalf("%s: %v", c.file, err)
		}
		if title != c.title || cwd != c.cwd {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", c.file, title, cwd, c.title, c.cwd)
		}
	}
}

func TestList(t *testing.T) {
	home := t.TempDir()
	proj := filepath.Join(home, "projects", "-tmp-q-proj")
	copyFile(t, "testdata/titled.jsonl", filepath.Join(proj, "q1.jsonl"))
	copyFile(t, "testdata/empty.jsonl", filepath.Join(proj, "q2.jsonl"))

	used := time.Date(2026, 11, 13, 10, 0, 0, 0, time.Local)
	if err := os.Chtimes(filepath.Join(proj, "q1.jsonl"), used, used); err != nil {
		t.Fatal(err)
	}

	src := Source{Home: home}
	if src.Name() != "qoder" {
		t.Errorf("Name() = %q, want qoder", src.Name())
	}

	got, err := src.List()
	if err != nil {
		t.Fatal(err)
	}
	want := session.Session{Agent: "qoder", ID: "q1", Title: "Review phase two", Dir: "/tmp/q-proj", LastUsed: used}
	if len(got) != 1 || got[0] != want {
		t.Errorf("got %+v\nwant [%+v]", got, want)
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

// sessionFiles names the session's own files, never another session's or a
// shared one, and skips the optional folders it doesn't have.
func TestSessionFiles(t *testing.T) {
	home := t.TempDir()
	for _, p := range []string{
		"projects/p/abc.jsonl", "projects/p/abc/subagents/x.jsonl", "file-history/abc/1",
		"tasks/abc/1", "session-env/abc/env",
		"projects/p/other.jsonl", "projects/p/other/x", "file-history/other/1", "history.jsonl",
	} {
		touch(t, filepath.Join(home, p))
	}
	root, paths, err := Source{Home: home}.sessionFiles(session.Session{ID: "abc"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"projects/p/abc.jsonl", "projects/p/abc", "file-history/abc", "session-env/abc", "tasks/abc"}
	if root != home || !slices.Equal(paths, want) {
		t.Errorf("sessionFiles() = %q, %q; want %q, %q", root, paths, home, want)
	}
	if _, _, err := (Source{Home: home}).sessionFiles(session.Session{ID: "nope"}); err == nil {
		t.Error("want an error for a session that isn't there")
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
	for _, p := range []string{"projects/p/abc.jsonl", "projects/p/abc/subagents/x.jsonl", "file-history/abc/1", "projects/p/other.jsonl", "history.jsonl"} {
		touch(t, filepath.Join(home, p))
	}
	src, s := Source{Home: home}, session.Session{ID: "abc"}

	if err := src.Trash(s, dir); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"projects/p/abc.jsonl", "projects/p/abc/subagents/x.jsonl", "file-history/abc/1"} {
		mustExist(t, filepath.Join(dir, p), true)
		mustExist(t, filepath.Join(home, p), false)
	}
	mustExist(t, filepath.Join(home, "projects/p/other.jsonl"), true)
	mustExist(t, filepath.Join(home, "history.jsonl"), true)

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
	for _, p := range []string{"projects/p/abc.jsonl", "projects/p/abc/subagents/x.jsonl", "file-history/abc/1"} {
		mustExist(t, filepath.Join(home, p), true)
	}
}

func mustExist(t *testing.T, path string, want bool) {
	t.Helper()
	if _, err := os.Lstat(path); (err == nil) != want {
		t.Errorf("%s: exists = %v, want %v", path, err == nil, want)
	}
}
