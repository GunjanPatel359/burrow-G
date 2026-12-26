package qoder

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

func TestParseFile(t *testing.T) {
	cases := []struct {
		file, title, cwd string
	}{
		{"testdata/titled.jsonl", "Review phase two", "/tmp/q-proj"},
		{"testdata/untitled.jsonl", "check the build", "/tmp/q-other"},
		{"testdata/empty.jsonl", "(untitled)", ""},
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
	own := []string{"projects/p/abc.jsonl", "projects/p/abc/subagents/x.jsonl", "file-history/abc/1", "tasks/abc/1"}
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
