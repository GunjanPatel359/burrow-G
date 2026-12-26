package codex

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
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

// A session without a folder has nowhere to resume, so it is not listed.
func TestList_SkipsEmptyCwd(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "sessions", "2026", "11", "01")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, meta := range map[string]string{
		"rollout-none.jsonl":  `{"type":"session_meta","payload":{"id":"n1","source":"cli"}}`,
		"rollout-empty.jsonl": `{"type":"session_meta","payload":{"id":"n2","cwd":"","source":"cli"}}`,
		"rollout-ok.jsonl":    `{"type":"session_meta","payload":{"id":"ok","cwd":"/tmp/c","source":"cli"}}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(meta+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := (Source{Home: home}).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "ok" {
		t.Errorf("List() = %+v, want only ok", got)
	}
}

// A rollout with a folder but no prompt or thread name still gets a title.
func TestList_UntitledWhenNoPrompt(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "sessions", "2026", "11", "01")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	meta := `{"type":"session_meta","payload":{"id":"u1","cwd":"/tmp/c","source":"cli"}}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "rollout-u1.jsonl"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := (Source{Home: home}).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Title != "(untitled)" {
		t.Errorf("List() = %+v, want one (untitled)", got)
	}
}

func TestList_NoSessionsFolder(t *testing.T) {
	if _, err := (Source{Home: t.TempDir()}).List(); !errors.Is(err, agents.ErrMissing) {
		t.Errorf("err = %v, want agents.ErrMissing", err)
	}
}

func TestList_SkipsUnreadableFolder(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "sessions", "2026", "11", "01", "rollout-a.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	// The unreadable folder sorts before the good one in one case and after
	// it in the other, so the walk must carry on past it either way.
	for _, bad := range []string{"01", "03"} {
		t.Run(bad, func(t *testing.T) {
			home := t.TempDir()
			good := filepath.Join(home, "sessions", "2026", "01", "02")
			if err := os.MkdirAll(good, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(good, "rollout-a.jsonl"), data, 0o644); err != nil {
				t.Fatal(err)
			}
			unreadable(t, filepath.Join(home, "sessions", "2026", "01", bad))

			got, err := Source{Home: home}.List()
			if err != nil {
				t.Fatalf("List failed on an unreadable folder: %v", err)
			}
			if len(got) != 1 || got[0].ID != "c1" {
				t.Errorf("got %+v, want session c1", got)
			}
		})
	}
}

// An unreadable sessions folder is an error, not an empty list: db.Refresh
// would save an empty list over the sessions it has.
func TestList_UnreadableSessionsFolder(t *testing.T) {
	home := t.TempDir()
	unreadable(t, filepath.Join(home, "sessions"))
	if got, err := (Source{Home: home}).List(); err == nil {
		t.Errorf("got %d sessions and no error", len(got))
	}
}

// unreadable makes dir with no permissions, and skips the test when it can
// still be read (root, or CAP_DAC_OVERRIDE).
func unreadable(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o755) })
	if _, err := os.ReadDir(dir); err == nil {
		t.Skip("this user can read a folder with no permissions")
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

// A copied rollout repeats the id; Trash and Restore move every copy.
func TestTrashRestore_AllCopies(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	data, err := os.ReadFile(filepath.Join("testdata", "sessions", "2026", "11", "01", "rollout-a.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	copies := []string{"sessions/2026/11/01/rollout-a.jsonl", "sessions/2026/11/02/rollout-b.jsonl"}
	for _, p := range copies {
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
	for _, p := range copies {
		if _, err := os.Stat(filepath.Join(home, p)); err == nil {
			t.Errorf("%s left at home", p)
		}
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			t.Errorf("%s not in the trash: %v", p, err)
		}
	}
	if err := src.Restore(s, dir); err != nil {
		t.Fatal(err)
	}
	for _, p := range copies {
		if _, err := os.Stat(filepath.Join(home, p)); err != nil {
			t.Errorf("%s not restored: %v", p, err)
		}
	}
}

// Only the session's own rollouts move: another session in the same folders
// stays.
func TestTrash_LeavesOtherSessions(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	for p, id := range map[string]string{
		"sessions/2026/11/01/rollout-a.jsonl": "c1",
		"sessions/2026/11/01/rollout-o.jsonl": "other",
	} {
		path := filepath.Join(home, p)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		meta := `{"type":"session_meta","payload":{"id":"` + id + `","cwd":"/tmp/c","source":"cli"}}` + "\n"
		if err := os.WriteFile(path, []byte(meta), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := (Source{Home: home}).Trash(session.Session{ID: "c1"}, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "sessions/2026/11/01/rollout-o.jsonl")); err != nil {
		t.Errorf("the other session was moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sessions/2026/11/01/rollout-a.jsonl")); err != nil {
		t.Errorf("c1 not in the trash: %v", err)
	}
}

// Finding a session's rollouts reads every folder, so an unreadable folder
// elsewhere must not fail its Trash, Restore or Export.
func TestTrashRestoreExport_SkipUnreadableFolder(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	data, err := os.ReadFile(filepath.Join("testdata", "sessions", "2026", "11", "01", "rollout-a.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(home, "sessions", "2026", "01", "02")
	if err := os.MkdirAll(good, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(good, "rollout-a.jsonl"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	unreadable(t, filepath.Join(home, "sessions", "2026", "01", "03"))

	src, s := Source{Home: home}, session.Session{ID: "c1"}
	var buf bytes.Buffer
	if err := src.Export(s, portable.NewWriter(&buf, "test")); err != nil {
		t.Errorf("Export: %v", err)
	}
	if err := src.Trash(s, dir); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	if err := src.Restore(s, dir); err != nil {
		t.Errorf("Restore: %v", err)
	}
	if _, err := os.Stat(filepath.Join(good, "rollout-a.jsonl")); err != nil {
		t.Errorf("not back home: %v", err)
	}
}
