package trash

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

var now = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

// fileSource keeps each session as <home>/<id>.jsonl, like a small agent.
type fileSource struct {
	home  string
	trash error // returned by Trash instead of moving, when set
}

func (fileSource) Name() string                                   { return "claude" }
func (fileSource) List() ([]session.Session, error)               { return nil, nil }
func (fileSource) ResumeCommand(session.Session) []string         { return nil }
func (fileSource) StartCommand(string) []string                   { return nil }
func (fileSource) Export(session.Session, *portable.Writer) error { return nil }

func (f fileSource) Trash(s session.Session, dir string) error {
	if f.trash != nil {
		return f.trash
	}
	return agents.Move(f.home, dir, []string{s.ID + ".jsonl"})
}

func (f fileSource) Restore(s session.Session, dir string) error {
	return agents.Move(dir, f.home, []string{s.ID + ".jsonl"})
}

type fixture struct {
	store *db.DB
	src   fileSource
	dir   string // the trash folder
	s     session.Session
	path  string // the index file
}

func setup(t *testing.T) fixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sessions.db")
	store, err := db.Open(path, "0.0.3")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	f := fixture{store: store, path: path, src: fileSource{home: t.TempDir()}, dir: filepath.Join(t.TempDir(), "trash"),
		s: session.Session{Agent: "claude", ID: "abc", Title: "Fix login", Dir: "/tmp/p", LastUsed: now.Add(-time.Hour)}}
	if err := os.WriteFile(filepath.Join(f.src.home, "abc.jsonl"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.Save("claude", []session.Session{f.s}); err != nil {
		t.Fatal(err)
	}
	return f
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func trashed(t *testing.T, store *db.DB) []db.Trashed {
	t.Helper()
	list, err := store.Trashed()
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func listed(t *testing.T, store *db.DB) int {
	t.Helper()
	list, err := store.List("claude")
	if err != nil {
		t.Fatal(err)
	}
	return len(list)
}

func TestDeleteRestore_RoundTrip(t *testing.T) {
	f := setup(t)
	if err := Delete(f.store, f.dir, f.src, f.s, now); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(f.dir, "claude-abc", "abc.jsonl")) || exists(filepath.Join(f.src.home, "abc.jsonl")) {
		t.Fatal("file not moved into trash/claude-abc/")
	}
	list := trashed(t, f.store)
	if len(list) != 1 || list[0].ID != "abc" || !list[0].DeletedAt.Equal(now) || listed(t, f.store) != 0 {
		t.Fatalf("after Delete: trash %+v, listed %d", list, listed(t, f.store))
	}

	if err := Restore(f.store, f.dir, f.src, list[0]); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(f.src.home, "abc.jsonl")); err != nil || string(data) != "hello" {
		t.Errorf("restored file = %q, %v", data, err)
	}
	if len(trashed(t, f.store)) != 0 || exists(filepath.Join(f.dir, "claude-abc")) {
		t.Error("trash row or folder left after Restore")
	}
	if listed(t, f.store) != 1 {
		t.Error("session not listed again after Restore")
	}
}

// An agent that can't trash changes nothing, and its error comes out as is.
func TestDelete_UnsupportedChangesNothing(t *testing.T) {
	f := setup(t)
	f.src.trash = agents.ErrUnsupported
	if err := Delete(f.store, f.dir, f.src, f.s, now); !errors.Is(err, agents.ErrUnsupported) {
		t.Fatalf("err = %v, want agents.ErrUnsupported", err)
	}
	if len(trashed(t, f.store)) != 0 || listed(t, f.store) != 1 {
		t.Error("the index changed")
	}
}

// If the record can't be written, the files go back home.
func TestDelete_RecordFailsPutsFilesBack(t *testing.T) {
	f := setup(t)
	defer lock(t, f.path)()
	if err := Delete(f.store, f.dir, f.src, f.s, now); err == nil {
		t.Fatal("want an error")
	}
	if !exists(filepath.Join(f.src.home, "abc.jsonl")) {
		t.Error("file not put back home")
	}
}

// Ids that would leave the trash folder are refused before anything moves.
func TestDelete_RefusesEscapingID(t *testing.T) {
	f := setup(t)
	for _, id := range []string{"../x", "a/b", ".."} {
		s := f.s
		s.ID = id
		if err := Delete(f.store, f.dir, f.src, s, now); err == nil {
			t.Errorf("Delete(%q): want an error", id)
		}
	}
}

// A file the agent didn't take back stays in the trash and is named.
func TestRestore_KeepsWhatIsLeft(t *testing.T) {
	f := setup(t)
	if err := Delete(f.store, f.dir, f.src, f.s, now); err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(f.dir, "claude-abc", "notes", "n.txt")
	if err := os.MkdirAll(filepath.Dir(extra), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(extra, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Restore(f.store, f.dir, f.src, trashed(t, f.store)[0])
	if err == nil || !strings.Contains(err.Error(), extra) {
		t.Fatalf("err = %v, want it to name %s", err, extra)
	}
	if !exists(extra) || !exists(filepath.Join(f.src.home, "abc.jsonl")) {
		t.Error("the leftover was removed, or the session wasn't restored")
	}
}

// Only items older than Keep go, with their folder and bookmark.
func TestExpire(t *testing.T) {
	f := setup(t)
	old, fresh := f.s, f.s
	old.ID, fresh.ID = "old", "fresh"
	for _, x := range []struct {
		s  session.Session
		at time.Time
	}{{old, now.Add(-31 * 24 * time.Hour)}, {fresh, now.Add(-29 * 24 * time.Hour)}} {
		if err := os.MkdirAll(filepath.Join(f.dir, "claude-"+x.s.ID, "projects"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := f.store.SetBookmark(x.s, true); err != nil {
			t.Fatal(err)
		}
		if err := f.store.Trash(x.s, x.at); err != nil {
			t.Fatal(err)
		}
	}

	if err := Expire(f.store, f.dir, now); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(f.dir, "claude-old")) || !exists(filepath.Join(f.dir, "claude-fresh")) {
		t.Error("wrong folders removed")
	}
	if list := trashed(t, f.store); len(list) != 1 || list[0].ID != "fresh" {
		t.Errorf("trash = %+v, want only fresh", list)
	}
}

func TestEmpty_PicksWhatItRemoves(t *testing.T) {
	f := setup(t)
	a, b := f.s, f.s
	a.ID, b.ID = "a", "b"
	for _, s := range []session.Session{a, b} {
		if err := os.MkdirAll(filepath.Join(f.dir, "claude-"+s.ID), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := f.store.Trash(s, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := Empty(f.store, f.dir, func(x db.Trashed) bool { return x.ID == "a" }); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(f.dir, "claude-a")) || !exists(filepath.Join(f.dir, "claude-b")) {
		t.Error("wrong folders removed")
	}
	if list := trashed(t, f.store); len(list) != 1 || list[0].ID != "b" {
		t.Errorf("trash = %+v, want only b", list)
	}
	if err := Empty(f.store, f.dir, nil); err != nil {
		t.Fatal(err)
	}
	if len(trashed(t, f.store)) != 0 || exists(filepath.Join(f.dir, "claude-b")) {
		t.Error("nil should remove everything")
	}
}

// A folder that can't be removed keeps its record, to try again next start.
func TestExpire_KeepsRecordIfFolderStays(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores folder permissions")
	}
	f := setup(t)
	if err := os.MkdirAll(filepath.Join(f.dir, "claude-abc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Trash(f.s, now.Add(-31*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(f.dir, 0o500); err != nil { // claude-abc can't be removed from it
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(f.dir, 0o755) })

	if err := Expire(f.store, f.dir, now); err == nil {
		t.Error("want an error")
	}
	if len(trashed(t, f.store)) != 1 {
		t.Error("record dropped while the folder is still there")
	}
}

// lock holds the index's write lock, as another burrow-G writing would,
// until the returned func is called.
func lock(t *testing.T, path string) func() {
	t.Helper()
	other, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Exec("BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	return func() { other.Close() }
}

// Another burrow-G writing locks the index while this one restores (#77):
// the files go back to the trash, the row stays, and a second u works.
func TestRestore_RecordFailsPutsFilesBack(t *testing.T) {
	f := setup(t)
	if err := Delete(f.store, f.dir, f.src, f.s, now); err != nil {
		t.Fatal(err)
	}
	unlock := lock(t, f.path)
	if err := Restore(f.store, f.dir, f.src, trashed(t, f.store)[0]); err == nil {
		t.Fatal("Restore with the index locked: want an error")
	}
	if exists(filepath.Join(f.src.home, "abc.jsonl")) || !exists(filepath.Join(f.dir, "claude-abc", "abc.jsonl")) {
		t.Error("files not back in the trash after a failed restore")
	}
	if len(trashed(t, f.store)) != 1 {
		t.Error("trash row lost after a failed restore")
	}

	unlock()
	if err := Restore(f.store, f.dir, f.src, trashed(t, f.store)[0]); err != nil {
		t.Fatalf("second restore: %v", err)
	}
	if !exists(filepath.Join(f.src.home, "abc.jsonl")) || listed(t, f.store) != 1 {
		t.Error("session not back after the second restore")
	}
}
