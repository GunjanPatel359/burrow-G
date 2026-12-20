package antigravity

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

// home writes a conversation_summaries.db with the given rows (only the
// columns List reads) and a conversation file for each id in files.
func home(t *testing.T, rows string, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "conversation_summaries.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE conversation_summaries (conversation_id text, title text NOT NULL DEFAULT "",
		preview text NOT NULL DEFAULT "", last_modified_time datetime NOT NULL, workspace_uris text NOT NULL,
		parent_conversation_id text NOT NULL DEFAULT "");` + rows); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "conversations"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, id := range files {
		if err := os.WriteFile(filepath.Join(dir, "conversations", id+".db"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func annotate(t *testing.T, dir, id, text string) {
	t.Helper()
	path := filepath.Join(dir, "annotations", id+".pbtxt")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestName(t *testing.T) {
	if got := (Source{}).Name(); got != "antigravity" {
		t.Errorf("Name() = %q, want antigravity", got)
	}
}

func TestList(t *testing.T) {
	dir := home(t, `
		INSERT INTO conversation_summaries VALUES ('a', 'Casual Greeting', 'Casual Greeting', '2026-12-16 11:54:41.786483235+00:00', '["file:///home/u"]', '');
		-- agy titles only some conversations; the preview names the rest.
		INSERT INTO conversation_summaries VALUES ('b', '', 'Convert Movies For TV', '2026-07-18 16:47:31.327302217+00:00', '["file:///home/u/my%20movies"]', '');
		INSERT INTO conversation_summaries VALUES ('c', '', '', '2026-12-15 09:22:46+00:00', '["file:///home/u"]', '');
		-- A helper agent's conversation belongs to its parent.
		INSERT INTO conversation_summaries VALUES ('child', '', '', '2026-12-15 15:55:22+00:00', '["file:///home/u"]', 'a');
		-- No conversation file: agy can't resume it.
		INSERT INTO conversation_summaries VALUES ('gone', 'Gone', '', '2026-12-15 15:55:22+00:00', '["file:///home/u"]', '');
		-- No local folder.
		INSERT INTO conversation_summaries VALUES ('remote', 'Remote', '', '2026-12-15 15:55:22+00:00', '[]', '');
		-- Opened and never used, as agy 1.5.32 writes it.
		INSERT INTO conversation_summaries VALUES ('unused', '', '', '0001-01-01 00:00:00+00:00', '["file:///home/u"]', '');`,
		"a", "b", "c", "child", "remote", "unused")

	// /rename keeps its title outside the database; c's has escapes.
	annotate(t, dir, "c", `title:"Fix \"auth\" caf\303\251"`+"\n")
	annotate(t, dir, "b", "garbage\n")

	got, err := Source{Home: dir}.List()
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(got, func(x, y session.Session) int { return y.LastUsed.Compare(x.LastUsed) })
	want := []session.Session{
		{Agent: "antigravity", ID: "a", Title: "Casual Greeting", Dir: "/home/u", LastUsed: time.Date(2026, 12, 16, 11, 54, 41, 786483235, time.UTC)},
		{Agent: "antigravity", ID: "c", Title: `Fix "auth" café`, Dir: "/home/u", LastUsed: time.Date(2026, 12, 15, 9, 22, 46, 0, time.UTC)},
		{Agent: "antigravity", ID: "b", Title: "Convert Movies For TV", Dir: "/home/u/my movies", LastUsed: time.Date(2026, 7, 18, 16, 47, 31, 327302217, time.UTC)},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d sessions %+v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i].ID != want[i].ID || got[i].Title != want[i].Title || got[i].Dir != want[i].Dir || !got[i].LastUsed.Equal(want[i].LastUsed) || got[i].Agent != want[i].Agent {
			t.Errorf("session %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestList_Missing(t *testing.T) {
	if _, err := (Source{Home: t.TempDir()}).List(); !errors.Is(err, agents.ErrMissing) {
		t.Errorf("got %v, want ErrMissing", err)
	}
}

func TestCommands(t *testing.T) {
	s := session.Session{ID: "e951ddd8"}
	if got := (Source{}).ResumeCommand(s); !slices.Equal(got, []string{"agy", "--conversation", "e951ddd8"}) {
		t.Errorf("ResumeCommand = %q", got)
	}
	if got := (Source{}).StartCommand("-read handoff.md"); !slices.Equal(got, []string{"agy", "--prompt-interactive", "-read handoff.md"}) {
		t.Errorf("StartCommand = %q", got)
	}
}

func TestTrashRestore(t *testing.T) {
	h := home(t, `INSERT INTO conversation_summaries (conversation_id, title, last_modified_time, workspace_uris)
		VALUES ('a', 'one', '2026-01-02 03:04:05+00:00', '["file:///work/x"]');`, "a")
	conv := filepath.Join(h, "conversations")
	if err := os.WriteFile(filepath.Join(conv, "a.db-wal"), []byte("w"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := Source{Home: h}
	s := session.Session{ID: "a"}
	trash := t.TempDir()

	if err := src.Trash(s, trash); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"a.db", "a.db-wal"} {
		if _, err := os.Stat(filepath.Join(conv, f)); !os.IsNotExist(err) {
			t.Errorf("%s still at home: %v", f, err)
		}
		if _, err := os.Stat(filepath.Join(trash, "conversations", f)); err != nil {
			t.Errorf("%s not in trash: %v", f, err)
		}
	}
	if got, err := src.List(); err != nil || len(got) != 0 {
		t.Errorf("List after Trash = %v, %v", got, err)
	}

	if err := src.Restore(s, trash); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"a.db", "a.db-wal"} {
		if _, err := os.Stat(filepath.Join(conv, f)); err != nil {
			t.Errorf("%s not restored: %v", f, err)
		}
	}
	if got, err := src.List(); err != nil || len(got) != 1 {
		t.Errorf("List after Restore = %v, %v", got, err)
	}
}

func TestTrash_Missing(t *testing.T) {
	h := home(t, "")
	if err := (Source{Home: h}).Trash(session.Session{ID: "nope"}, t.TempDir()); err == nil {
		t.Error("Trash of a missing conversation succeeded")
	}
}
