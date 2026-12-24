package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

// fileAgent keeps each session as <home>/<id>.jsonl and can trash it.
type fileAgent struct {
	fakeSource
	home string
}

func (f fileAgent) Trash(s session.Session, dir string) error {
	return agents.Move(f.home, dir, []string{s.ID + ".jsonl"})
}

func (f fileAgent) Restore(s session.Session, dir string) error {
	return agents.Move(dir, f.home, []string{s.ID + ".jsonl"})
}

// trashModel is the app with Claude as a fileAgent holding "From files"
// (aaa.jsonl), Qoder that can't delete, and a trash in a temp folder.
func trashModel(t *testing.T) (model, *db.DB, fileAgent) {
	t.Helper()
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	claude := fileAgent{home: t.TempDir(), fakeSource: fakeSource{name: "claude", list: []session.Session{
		{Agent: "claude", ID: "aaa", Title: "From files", Dir: "/tmp", LastUsed: time.Now()},
	}}}
	if err := os.WriteFile(filepath.Join(claude.home, "aaa.jsonl"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	qoder := fakeSource{name: "qoder", list: []session.Session{
		{Agent: "qoder", ID: "qqq", Title: "Qoder work", Dir: "/tmp", LastUsed: time.Now()},
	}}
	m := newModel(store, []agents.Source{claude, qoder}, "/home/u", nil, theme.Env{}, alwaysDark)
	m.trash = t.TempDir()
	m.lookPath = func(name string) (string, error) { return "/bin/" + name, nil }
	m = deliver(m, m.Init())
	return m, store, claude
}

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

var right = tea.KeyMsg{Type: tea.KeyRight}

func screen(m model) string { return ansi.Strip(m.View()) }

// pressDeliver presses k and runs what it starts, like Bubble Tea would.
func pressDeliver(m model, k tea.KeyMsg) model {
	m, cmd := press(m, k)
	return deliver(m, cmd)
}

func trashCount(t *testing.T, store *db.DB) int {
	t.Helper()
	list, err := store.Trashed()
	if err != nil {
		t.Fatal(err)
	}
	return len(list)
}

func TestDelete_AsksThenMoves(t *testing.T) {
	m, store, _ := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("d"))
	if v := screen(m); !strings.Contains(v, "Move to the trash?") || !strings.Contains(v, `"From files"`) {
		t.Fatalf("no question on screen:\n%s", screen(m))
	}
	m = pressDeliver(m, runes("y"))

	if m.sessions.Len() != 0 || trashCount(t, store) != 1 {
		t.Errorf("after y: %d listed, %d in the trash", m.sessions.Len(), trashCount(t, store))
	}
	if _, err := os.Stat(filepath.Join(m.trash, "claude-aaa", "aaa.jsonl")); err != nil {
		t.Errorf("file not in the trash: %v", err)
	}
	if !strings.Contains(screen(m), `moved "From files" to the trash`) {
		t.Errorf("no confirmation:\n%s", screen(m))
	}
}

func TestDelete_OtherKeyCancels(t *testing.T) {
	for _, k := range []tea.KeyMsg{runes("n"), esc, runes("d")} {
		m, store, claude := trashModel(t)
		m = pressDeliver(m, right)
		m = pressDeliver(m, runes("d"))
		m = pressDeliver(m, k)
		if m.sessions.Len() != 1 || trashCount(t, store) != 0 {
			t.Errorf("%q deleted the session", k.String())
		}
		if _, err := os.Stat(filepath.Join(claude.home, "aaa.jsonl")); err != nil {
			t.Errorf("%q moved the file: %v", k.String(), err)
		}
		if strings.Contains(screen(m), "Move to the trash?") {
			t.Errorf("%q left the question up", k.String())
		}
	}
}

func TestDelete_Unsupported(t *testing.T) {
	m, store, _ := trashModel(t)
	m = pressDeliver(m, down) // Qoder
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, runes("y"))
	if !strings.Contains(screen(m), "delete isn't supported for Qoder yet") || trashCount(t, store) != 0 {
		t.Errorf("want the unsupported error and an empty trash:\n%s", screen(m))
	}
}

// toTrash deletes "From files", then opens the Trash row under the agents.
func toTrash(t *testing.T) (model, *db.DB, fileAgent) {
	t.Helper()
	m, store, claude := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, runes("y"))
	m = pressDeliver(m, esc)  // back to the agents
	m = pressDeliver(m, down) // Qoder
	m = pressDeliver(m, down) // Trash
	m = pressDeliver(m, right)
	if !m.inTrash || m.focus != sessionPane {
		t.Fatalf("not in the trash: inTrash %v focus %v", m.inTrash, m.focus)
	}
	return m, store, claude
}

func TestTrashView_ListsAndRestores(t *testing.T) {
	m, store, claude := toTrash(t)
	view := screen(m)
	for _, want := range []string{"Trash · 1", "From files", "Claude Code · expires in 30 days", "deleted", "expires"} {
		if !strings.Contains(view, want) {
			t.Errorf("trash view is missing %q:\n%s", want, view)
		}
	}

	m = pressDeliver(m, runes("u"))
	if trashCount(t, store) != 0 || m.sessions.Len() != 0 {
		t.Errorf("after u: %d in the trash, %d listed", trashCount(t, store), m.sessions.Len())
	}
	if _, err := os.Stat(filepath.Join(claude.home, "aaa.jsonl")); err != nil {
		t.Errorf("file not back home: %v", err)
	}
	if list, err := store.List("claude"); err != nil || len(list) != 1 {
		t.Errorf("Claude's list after restore = %v, %v; want the session back", list, err)
	}
	if !strings.Contains(screen(m), `restored "From files"`) {
		t.Errorf("no confirmation:\n%s", screen(m))
	}
}

func TestTrashView_PurgeAsksThenDeletes(t *testing.T) {
	m, store, _ := toTrash(t)
	m = pressDeliver(m, runes("x"))
	if m.asking == nil {
		t.Fatal("x did not ask")
	}
	m = pressDeliver(m, runes("n"))
	if m.asking != nil || trashCount(t, store) != 1 {
		t.Fatalf("n should keep it: %d in the trash", trashCount(t, store))
	}
	m = pressDeliver(m, runes("x"))
	m = pressDeliver(m, runes("y"))
	if trashCount(t, store) != 0 || m.sessions.Len() != 0 {
		t.Errorf("after y: %d in the trash, %d listed", trashCount(t, store), m.sessions.Len())
	}
}

func TestEmptyTrashEvent_AsksThenDeletes(t *testing.T) {
	m, store, _ := toTrash(t)
	cmd := m.apply(event.EmptyTrash{})
	if m.asking == nil || cmd != nil {
		t.Fatal("empty-trash did not ask")
	}
	m = pressDeliver(m, runes("y"))
	if trashCount(t, store) != 0 {
		t.Errorf("%d left in the trash", trashCount(t, store))
	}
}

// A job's message that lands while a question waits shows under it, and the
// question stays on screen for y to answer.
func TestQuestion_StaysOverLateMessage(t *testing.T) {
	t.Run("delete for good", func(t *testing.T) {
		m, store, _ := toTrash(t)
		m = pressDeliver(m, runes("x"))
		m = deliver(m, func() tea.Msg { return refreshedMsg{agent: "qoder", err: errors.New("db locked")} })
		if v := screen(m); !strings.Contains(v, "Delete for good?") || !strings.Contains(v, "db locked") {
			t.Fatalf("want the question and the error:\n%s", v)
		}
		m = pressDeliver(m, runes("y"))
		if trashCount(t, store) != 0 {
			t.Errorf("y did not delete: %d in the trash", trashCount(t, store))
		}
	})
	t.Run("move to the trash", func(t *testing.T) {
		m, store, _ := trashModel(t)
		m = pressDeliver(m, right)
		m = pressDeliver(m, runes("d"))
		m = deliver(m, func() tea.Msg { return refreshedMsg{agent: "claude"} })
		if v := screen(m); !strings.Contains(v, "Move to the trash?") || !strings.Contains(v, "refreshed") {
			t.Fatalf("want the question and the refresh:\n%s", v)
		}
		m = pressDeliver(m, runes("y"))
		if trashCount(t, store) != 1 {
			t.Errorf("y did not move it: %d in the trash", trashCount(t, store))
		}
	})
}

// In the trash a session's files are gone: resume, bookmark, export and
// delete do nothing.
func TestTrashView_IgnoresSessionKeys(t *testing.T) {
	m, store, _ := toTrash(t)
	for _, k := range []tea.KeyMsg{enter, runes("o"), runes("b"), runes("e"), runes("d")} {
		next, cmd := press(m, k)
		if quits(cmd) || next.launch != nil || next.picker.Opened() || next.asking != nil {
			t.Errorf("%q acted in the trash", k.String())
		}
		m = deliver(next, cmd)
	}
	if list, _ := store.Trashed(); len(list) != 1 || list[0].Bookmarked {
		t.Errorf("trash changed: %+v", list)
	}
}

func TestTrashView_Empty(t *testing.T) {
	m, _, _ := trashModel(t)
	m = pressDeliver(m, down)
	m = pressDeliver(m, down)
	if !strings.Contains(screen(m), "the trash is empty") || !strings.Contains(screen(m), "Trash · 0") {
		t.Errorf("empty trash view:\n%s", screen(m))
	}
}

// openAndCloseBar opens the command bar and closes it again with esc.
func openAndCloseBar(m model) model {
	m = pressDeliver(m, tea.KeyMsg{Type: tea.KeyCtrlK})
	return pressDeliver(m, esc)
}

// The question takes every key first: ctrl+k answers no, and a later y does
// nothing.
func TestCommandBarCancelsQuestion(t *testing.T) {
	t.Run("delete for good", func(t *testing.T) {
		m, store, _ := toTrash(t)
		m = pressDeliver(m, runes("x"))
		m = openAndCloseBar(m)
		m = pressDeliver(m, runes("y"))
		if m.asking != nil || trashCount(t, store) != 1 {
			t.Errorf("y after the bar deleted for good: %d in the trash", trashCount(t, store))
		}
	})
	t.Run("move to the trash", func(t *testing.T) {
		m, store, _ := trashModel(t)
		m = pressDeliver(m, right)
		m = pressDeliver(m, runes("d"))
		m = openAndCloseBar(m)
		m = pressDeliver(m, runes("y"))
		if m.asking != nil || trashCount(t, store) != 0 || m.sessions.Len() != 1 {
			t.Errorf("y after the bar moved the session: %d in the trash", trashCount(t, store))
		}
	})
}

// empty-trash run while help is open closes help, so its question is seen and
// y answers it.
func TestEmptyTrashFromHelp(t *testing.T) {
	m, store, _ := toTrash(t)
	m.apply(event.ShowHelp{Text: "help\n"})
	m.apply(event.EmptyTrash{})
	if m.help != nil {
		t.Fatal("help still open over the question")
	}
	m = pressDeliver(m, runes("y"))
	if trashCount(t, store) != 0 {
		t.Errorf("%d left in the trash", trashCount(t, store))
	}
}
