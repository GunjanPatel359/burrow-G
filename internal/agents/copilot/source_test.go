package copilot

import (
	"database/sql"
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

func TestListOddPath(t *testing.T) {
	// Build the file under a plain name, then move it: the driver itself
	// can't create a database whose path holds a ?.
	root := t.TempDir()
	plain := filepath.Join(root, "plain")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(plain, "session-store.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE sessions (id TEXT, cwd TEXT, summary TEXT, updated_at TEXT);
		INSERT INTO sessions VALUES ('a1', '/tmp/x', 'Review App', '2026-08-20T11:45:47.227Z');
	`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}

	odd := filepath.Join(root, "a?b#c%41")
	if err := os.Rename(plain, odd); err != nil {
		t.Fatal(err)
	}

	got, err := Source{DBPath: filepath.Join(odd, "session-store.db")}.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "a1" {
		t.Errorf("List() = %v, want session a1", got)
	}
}

func TestList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session-store.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE sessions (id TEXT, cwd TEXT, summary TEXT, updated_at TEXT);
		INSERT INTO sessions VALUES ('a1', '/tmp/x', 'Review App', '2026-08-20T11:45:47.227Z');
		INSERT INTO sessions VALUES ('a2', '/tmp/y', NULL, '2026-07-07T14:59:47.556Z');
		INSERT INTO sessions VALUES ('a3', NULL, 'No cwd', '2026-07-07T14:59:47.556Z');
		INSERT INTO sessions VALUES ('a4', '/tmp/z', 'No time', NULL);
	`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}

	src := Source{DBPath: path}
	if src.Name() != "copilot" {
		t.Errorf("Name() = %q, want copilot", src.Name())
	}

	got, err := src.List()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]session.Session{}
	for _, s := range got {
		byID[s.ID] = s
	}

	a1 := byID["a1"]
	wantTime := time.Date(2026, 8, 20, 11, 45, 47, 227_000_000, time.UTC)
	if a1.Agent != "copilot" || a1.Title != "Review App" || a1.Dir != "/tmp/x" || !a1.LastUsed.Equal(wantTime) {
		t.Errorf("a1 = %+v", a1)
	}
	if byID["a2"].Title != "(untitled)" {
		t.Errorf("a2 title = %q, want (untitled)", byID["a2"].Title)
	}
	if _, ok := byID["a3"]; ok {
		t.Error("row with NULL cwd should be skipped")
	}
	if a4, ok := byID["a4"]; !ok || !a4.LastUsed.IsZero() {
		t.Errorf("a4 = %+v, want kept with zero time", a4)
	}
}

func TestList_MissingDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.db")

	if _, err := (Source{DBPath: path}).List(); !errors.Is(err, agents.ErrMissing) {
		t.Errorf("err = %v, want agents.ErrMissing", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("List must not create the DB file")
	}
}

func TestResumeCommand(t *testing.T) {
	got := Source{}.ResumeCommand(session.Session{ID: "a1"})
	want := []string{"copilot", "--resume", "a1"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The command each CLI's --help documents for a first prompt (spec 0004).
func TestStartCommand(t *testing.T) {
	if got, want := (Source{}).StartCommand("hi"), []string{"copilot", "-i", "hi"}; !slices.Equal(got, want) {
		t.Errorf("StartCommand() = %q, want %q", got, want)
	}
}

// Trash and Restore: sessions are rows in the agent's database.
func TestTrash_Unsupported(t *testing.T) {
	s := session.Session{ID: "a1"}
	if err := (Source{}).Trash(s, t.TempDir()); !errors.Is(err, agents.ErrUnsupported) {
		t.Errorf("Trash() = %v, want agents.ErrUnsupported", err)
	}
	if err := (Source{}).Restore(s, t.TempDir()); !errors.Is(err, agents.ErrUnsupported) {
		t.Errorf("Restore() = %v, want agents.ErrUnsupported", err)
	}
}
