package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

var (
	claudeAAA = session.Session{Agent: "claude", ID: "aaa"}
	qoderQQQ  = session.Session{Agent: "qoder", ID: "qqq"}
)

func label(t *testing.T, store *db.DB, name string, sessions ...session.Session) {
	t.Helper()
	for _, s := range sessions {
		if c, err := store.ToggleLabel(s, name); err != nil || !c.Added {
			t.Fatalf("labeling %s: %+v, %v", s.Key(), c, err)
		}
	}
}

// typeLine types s in the command bar and presses enter. What typing starts,
// the cursor's blink and a preview, is dropped: running it takes half a second.
func typeLine(m model, s string) model {
	m, _ = press(m, runes(s))
	return pressDeliver(m, enter)
}

// typeKeys types s one key at a time, as a terminal sends it.
func typeKeys(m model, s string) model {
	for _, r := range s {
		m = pressDeliver(m, runes(string(r)))
	}
	return m
}

// toggle adds name to the selected session, or takes it off, in the popup.
func toggle(m model, name string) model {
	m = pressDeliver(m, runes("l"))
	m = typeKeys(m, name) // the cursor goes to the label called that
	m = pressDeliver(m, enter)
	for m.labeling.Opened() { // the first esc clears what was typed
		m = pressDeliver(m, esc)
	}
	return m
}

// inLabel is the trash model with Claude's "From files" and Qoder's "Qoder
// work" labeled "work", its list open, the sessions pane focused and Qoder the
// agent last selected. Claude's session is the newer one, so it comes first.
func inLabel(t *testing.T) (model, *db.DB, fileAgent) {
	t.Helper()
	m, store, claude := trashModel(t)
	label(t, store, "work", claudeAAA, qoderQQQ)
	m = pressDeliver(m, runes("r"))
	for range 2 { // Qoder, then the label
		m = pressDeliver(m, down)
	}
	m = pressDeliver(m, right)
	if m.label != "work" || m.agent.Name() != "qoder" || m.focus != sessionPane {
		t.Fatalf("label %q, agent %q, focus %v", m.label, m.agent.Name(), m.focus)
	}
	m.sessions.Select(claudeAAA.Key())
	m.syncDetails()
	return m, store, claude
}

// l opens the popup over the list. A name typed and enter makes the label and
// adds it; enter again takes it off. The popup stays open until esc, and the
// agents pane counts along.
func TestL_MakesAddsAndRemoves(t *testing.T) {
	m, _, _ := trashModel(t)
	m = pressDeliver(m, right)
	if v := ansi.Strip(m.details.View()); strings.Contains(v, "labels") {
		t.Errorf("details show a labels line with no labels:\n%s", v)
	}
	m = pressDeliver(m, runes("l"))
	for _, want := range []string{"   Labels   ", `   "From files" · Claude Code `, "no labels yet"} {
		if !m.labeling.Opened() || !strings.Contains(screen(m), want) {
			t.Fatalf("l did not open the popup with %q:\n%s", want, screen(m))
		}
	}

	m = typeKeys(m, "client x")
	m = pressDeliver(m, enter)
	if got := m.labels["claude:aaa"]; !slices.Equal(got, []string{"client x"}) {
		t.Errorf("labels = %v, want client x", got)
	}
	for _, want := range []string{`new label "client x"`, "From files [client x]", "✓ client x", "1 session", "labels  client x", "client x         1"} {
		if !strings.Contains(screen(m), want) {
			t.Errorf("missing %q:\n%s", want, screen(m))
		}
	}

	m = pressDeliver(m, enter)
	if len(m.labels) != 0 || !m.labeling.Opened() || !strings.Contains(screen(m), `removed label "client x"`) {
		t.Errorf("labels = %v, open %v after removing:\n%s", m.labels, m.labeling.Opened(), screen(m))
	}
	if row := rowWith(t, m, "unused"); !strings.Contains(row, " client x ") || strings.Contains(row, "✓") {
		t.Errorf("the label stays, unused and unchecked: %q", row)
	}
	if !strings.Contains(screen(m), "client x         0") {
		t.Errorf("the agents pane should count 0:\n%s", screen(m))
	}

	m = pressDeliver(m, esc)
	if m.labeling.Opened() || strings.Contains(screen(m), "   Labels   ") {
		t.Errorf("esc should close the popup:\n%s", screen(m))
	}
}

// While open, the popup takes every key: q types, it doesn't quit, and
// ctrl+d deletes nothing (labels are deleted in the agents pane). ctrl+c
// still quits.
func TestPopup_TakesEveryKey(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "work", claudeAAA)
	m = pressDeliver(m, runes("r"))
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	m = pressDeliver(m, tea.KeyMsg{Type: tea.KeyCtrlD})
	m = pressDeliver(m, runes("y"))
	if list, _ := store.LabelCounts(); len(list) != 1 || strings.Contains(screen(m), "delete label") {
		t.Errorf("ctrl+d in the popup: labels %v\n%s", list, screen(m))
	}
	m, cmd := press(m, runes("q"))
	if quits(cmd) || !strings.Contains(screen(m), "> yq") {
		t.Errorf("q should type:\n%s", screen(m))
	}
	if _, cmd := press(m, tea.KeyMsg{Type: tea.KeyCtrlC}); !quits(cmd) {
		t.Error("ctrl+c should quit")
	}
}

// The popup counts listed sessions, as the agents pane does: a trashed one
// isn't.
func TestPopup_CountsListedSessions(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "zebra", claudeAAA)
	m = pressDeliver(m, runes("r"))
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, runes("y"))
	m = pressDeliver(m, esc)
	m = pressDeliver(m, down) // Qoder
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	if row := rowWith(t, m, "unused"); !strings.Contains(row, "zebra") {
		t.Errorf("a trashed session's label should be unused: %q", row)
	}
}

// A refresh while the popup is open keeps it open and its counts current.
func TestPopup_StaysOpenThroughRefresh(t *testing.T) {
	m, store, _ := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	label(t, store, "work", qoderQQQ) // as another burrow-G would
	m = deliver(m, m.refreshAll())
	if row := rowWith(t, m, "1 session"); !m.labeling.Opened() || !strings.Contains(row, " work ") {
		t.Errorf("open %v, want work counted: %q", m.labeling.Opened(), row)
	}
}

// From a label's list, the popup labels the session under the cursor, in its
// own agent, and the list follows.
func TestPopup_InLabelList(t *testing.T) {
	m, store, _ := inLabel(t)
	m = toggle(m, "client x")
	if got, _ := store.SessionLabels(); !slices.Equal(got["claude:aaa"], []string{"client x", "work"}) {
		t.Errorf("labels = %v, want client x on Claude's aaa", got)
	}
	if m.label != "work" || m.sessions.Len() != 2 || !strings.Contains(screen(m), "From files [client x]") {
		t.Errorf("label %q, %d listed:\n%s", m.label, m.sessions.Len(), screen(m))
	}
}

func TestLabelList_HoldsEveryAgent(t *testing.T) {
	m, _, _ := inLabel(t)
	view := screen(m)
	for _, want := range []string{"work · 2", "From files", "Claude Code · just now", "Qoder work", "Qoder · just now", "claude --resume aaa"} {
		if !strings.Contains(view, want) {
			t.Errorf("label list is missing %q:\n%s", want, view)
		}
	}
}

// rowWith is the first line of the screen with this text.
func rowWith(t *testing.T, m model, text string) string {
	t.Helper()
	for _, l := range strings.Split(screen(m), "\n") {
		if strings.Contains(l, text) {
			return l
		}
	}
	t.Fatalf("no line with %q:\n%s", text, screen(m))
	return ""
}

// Rows show a session's labels after its title; a label's own list shows only
// the others, and the trash shows none.
func TestRowsShowLabels(t *testing.T) {
	m, store, _ := inLabel(t)
	label(t, store, "client-x", claudeAAA)
	m = pressDeliver(m, runes("r"))
	if row := rowWith(t, m, "From files"); !strings.Contains(row, "From files [client-x] ") || strings.Contains(row, "[work]") {
		t.Errorf("in the list of work, want only client-x: %q", row)
	}

	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, runes("y"))
	m = pressDeliver(m, esc)
	for m.agents.Selected() != "trash" || !m.inTrash {
		m = pressDeliver(m, down)
	}
	if row := rowWith(t, m, "From files"); strings.Contains(row, "[") {
		t.Errorf("the trash shows labels: %q", row)
	}

	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("u"))
	m = pressDeliver(m, esc)
	for m.agents.Selected() != "claude" {
		m = pressDeliver(m, tea.KeyMsg{Type: tea.KeyUp})
	}
	if row := rowWith(t, m, "From files"); !strings.Contains(row, "From files [client-x] [work] ") {
		t.Errorf("in the agent's list, want both labels: %q", row)
	}
}

// Opening a label starts at the top, also when the list shown before it had a
// session further down in this one.
func TestLabelList_OpensAtTheTop(t *testing.T) {
	m, store, _ := trashModel(t)
	if err := store.SetBookmark(claudeAAA, true); err != nil {
		t.Fatal(err)
	}
	label(t, store, "work", claudeAAA, qoderQQQ)
	m = pressDeliver(m, runes("r"))
	m = pressDeliver(m, down) // Qoder, with qqq first
	m = pressDeliver(m, down)
	if s, _ := m.sessions.Selected(); s.ID != "aaa" || !strings.Contains(screen(m), "claude --resume aaa") {
		t.Errorf("cursor on %q, want the first session, aaa:\n%s", s.ID, screen(m))
	}
}

// Every action in a label's list uses the session's own agent, not the one
// last selected.
func TestLabelList_UsesTheSessionsAgent(t *testing.T) {
	t.Run("resume", func(t *testing.T) {
		for _, k := range []tea.KeyMsg{enter, runes("o")} {
			m, _, _ := inLabel(t)
			m, cmd := press(m, k)
			if m.launch == nil || !slices.Equal(m.launch.Argv, []string{"claude", "--resume", "aaa"}) || !quits(cmd) {
				t.Errorf("%s: launch = %+v", k, m.launch)
			}
		}
	})
	t.Run("new tab", func(t *testing.T) {
		m, _, _ := inLabel(t)
		term := &fakeTerminal{}
		m.terminal = term
		pressDeliver(m, enter)
		if want := []string{"/tmp|From files|claude --resume aaa"}; !slices.Equal(term.opened, want) {
			t.Errorf("opened = %q, want %q", term.opened, want)
		}
	})
	t.Run("delete", func(t *testing.T) {
		m, store, _ := inLabel(t)
		m = pressDeliver(m, runes("d"))
		m = pressDeliver(m, runes("y"))
		if trashCount(t, store) != 1 || m.sessions.Len() != 1 || m.label != "work" {
			t.Errorf("%d in the trash, %d listed, label %q:\n%s", trashCount(t, store), m.sessions.Len(), m.label, screen(m))
		}
		if _, err := os.Stat(filepath.Join(m.trash, "claude-aaa", "aaa.jsonl")); err != nil {
			t.Errorf("Claude's file isn't in the trash: %v", err)
		}
	})
	t.Run("export and continue", func(t *testing.T) {
		for i, keys := range [][]tea.KeyMsg{{enter}, {down, enter}} { // Save to file, Continue in
			m, _, _ := inLabel(t)
			var from []string
			for j, src := range m.sources {
				name := src.Name()
				m.sources[j] = fakeSource{name: name, export: func(s session.Session, _ *portable.Writer) error {
					from = append(from, name+" "+s.ID)
					return nil
				}}
			}
			m.agent = m.sources[1]
			m.saves, m.exports, m.handoffs = t.TempDir(), t.TempDir(), t.TempDir()
			m = pressDeliver(m, runes("e"))
			for _, k := range keys {
				m = pressDeliver(m, k)
			}
			if !slices.Equal(from, []string{"claude aaa"}) {
				t.Errorf("choice %d exported from %v, want Claude's reader", i, from)
			}
		}
	})
}

func TestLabelList_BookmarkKeepsCursor(t *testing.T) {
	m, _, _ := inLabel(t)
	m.sessions.Select(qoderQQQ.Key())
	m = pressDeliver(m, runes("b"))
	s, ok := m.sessions.Selected()
	if !ok || s.Key() != "qoder:qqq" || !s.Bookmarked || m.sessions.Len() != 2 {
		t.Errorf("after b: %+v of %d, want Qoder work bookmarked", s, m.sessions.Len())
	}
	if first := strings.Index(screen(m), "Qoder work"); first > strings.Index(screen(m), "From files") {
		t.Errorf("the bookmarked session should come first:\n%s", screen(m))
	}
}

// Removing the label from the last row leaves the cursor on the new last row.
func TestLabelList_RemoveLastRow(t *testing.T) {
	m, _, _ := inLabel(t)
	m.sessions.Select(qoderQQQ.Key())
	m = toggle(m, "work")
	if s, ok := m.sessions.Selected(); !ok || s.ID != "aaa" || !strings.Contains(screen(m), "claude --resume aaa") {
		t.Errorf("selected %+v, %v; want aaa:\n%s", s, ok, screen(m))
	}
}

// A refresh of any agent reloads the label's list.
func TestLabelList_Refresh(t *testing.T) {
	m, store, _ := inLabel(t)
	newer := session.Session{Agent: "claude", ID: "bbb", Title: "Newer", Dir: "/tmp", LastUsed: time.Now().Add(time.Hour)}
	src := fakeSource{name: "claude", list: []session.Session{{Agent: "claude", ID: "aaa", Title: "From files", Dir: "/tmp", LastUsed: time.Now()}, newer}}
	if err := store.Refresh(src); err != nil { // listed and labeled before the screen hears of it
		t.Fatal(err)
	}
	label(t, store, "work", newer)
	m = deliver(m, refresh(store, src))
	if s, _ := m.sessions.Selected(); m.sessions.Len() != 3 || s.ID != "aaa" {
		t.Errorf("%d listed, cursor on %q; want 3 and the cursor still on aaa", m.sessions.Len(), s.ID)
	}
}

// When the last session leaves a label, the label stays at 0 and its list
// stays open, also when a search is applied.
func TestLabelList_LastSessionLeaves(t *testing.T) {
	for _, searched := range []bool{false, true} {
		m, store, _ := inLabel(t)
		if searched {
			m = search(m, "work")
			if !m.sessions.Filtered() || m.sessions.Len() != 2 {
				t.Fatalf("search not applied: %d listed", m.sessions.Len())
			}
		}
		for range 2 {
			m = toggle(m, "work")
		}
		if list, err := store.LabelCounts(); err != nil || !slices.Equal(list, []db.Label{{Name: "work"}}) {
			t.Fatalf("search %v: labels %v, %v; want work at 0", searched, list, err)
		}
		if m.label != "work" || m.sessions.Len() != 0 || !strings.Contains(screen(m), "work · 0") {
			t.Errorf("search %v: label %q, %d listed; want work's empty list:\n%s", searched, m.label, m.sessions.Len(), screen(m))
		}
	}
}

// The label goes to the session the popup was opened on, though a refresh
// moved the cursor meanwhile.
func TestLabel_RefreshWhilePopupIsOpen(t *testing.T) {
	m, store, _ := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	src := fakeSource{name: "claude", list: []session.Session{
		{Agent: "claude", ID: "aaa", Title: "From files", Dir: "/tmp", LastUsed: time.Now()},
		{Agent: "claude", ID: "new", Title: "Newer", Dir: "/tmp", LastUsed: time.Now().Add(time.Hour)},
	}}
	m = deliver(m, refresh(store, src))
	m = typeKeys(m, "work")
	m = pressDeliver(m, enter)
	if got := m.labels; len(got) != 1 || !slices.Equal(got["claude:aaa"], []string{"work"}) {
		t.Errorf("labels = %v, want only aaa labeled", got)
	}
}

func TestL_NotInTrashOrAgentsPane(t *testing.T) {
	m, _, _ := toTrash(t)
	if m = pressDeliver(m, runes("l")); m.labeling.Opened() {
		t.Error("l opened the popup in the trash")
	}
	m, _, _ = trashModel(t)
	if m = pressDeliver(m, runes("l")); m.labeling.Opened() || m.focus != sessionPane {
		t.Error("l in the agents pane should still go to the sessions")
	}
}

// A label called like the Trash row opens the label.
func TestLabelCalledTrash(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "trash", claudeAAA)
	m = pressDeliver(m, runes("r"))
	for range 2 {
		m = pressDeliver(m, down)
	}
	if m.inTrash || m.label != "trash" || m.sessions.Len() != 1 {
		t.Errorf("inTrash %v, label %q, %d sessions", m.inTrash, m.label, m.sessions.Len())
	}
}

// Deleting a session takes it out of its label's count, and restoring it
// puts it back.
func TestLabelRow_FollowsTrash(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "zebra", claudeAAA)
	m = pressDeliver(m, runes("r"))
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, runes("y"))
	if !strings.Contains(screen(m), "zebra            0") {
		t.Errorf("label of a trashed session should show 0:\n%s", screen(m))
	}
	m = pressDeliver(m, esc)
	for !m.inTrash {
		m = pressDeliver(m, down)
	}
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("u"))
	if !strings.Contains(screen(m), "zebra            1") || !m.inTrash {
		t.Errorf("after a restore the label should be back, the trash still open:\n%s", screen(m))
	}
}

// Every line stays in the window, whatever the label.
func TestView_LabelNamesStayInWindow(t *testing.T) {
	for _, name := range []string{strings.Repeat("x", 40), strings.Repeat("👍🏼", 20), "नमस्ते दुनिया"} {
		m, store, _ := trashModel(t)
		label(t, store, name, claudeAAA)
		m = pressDeliver(m, runes("r"))
		m = pressDeliver(m, down)
		m = pressDeliver(m, down)
		for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 30}, {Width: 60, Height: 13}, {Width: 40, Height: 8}} {
			next, _ := m.Update(size)
			for _, k := range []tea.KeyMsg{{}, right, runes("l")} {
				sized := pressDeliver(next.(model), k)
				next = sized
				lines := strings.Split(sized.View(), "\n")
				if len(lines) > size.Height {
					t.Errorf("%q at %v: %d lines", name, size, len(lines))
				}
				for _, line := range lines {
					if w := ui.Width(ansi.Strip(line)); w > size.Width {
						t.Errorf("%q at %v: line is %d columns: %q", name, size, w, ansi.Strip(line))
					}
				}
			}
		}
	}
}

// search types a query in the sessions pane and applies it.
func search(m model, query string) model { return pressDeliver(typeSearch(m, query), enter) }

// typeSearch types a query. Its results come back as a message that isn't the
// app's own, so deliver would drop it.
func typeSearch(m model, query string) model {
	m = pressDeliver(m, runes("/"))
	m, cmd := press(m, runes(query))
	for _, msg := range run(cmd) {
		next, _ := m.Update(msg)
		m = next.(model)
	}
	return m
}

// When the open label is gone, the agent last selected shows. The search was
// for the label's list: kept, it would hide the agent's.
func TestLabelList_GoneClearsSearch(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "zebra", claudeAAA)
	m = pressDeliver(m, runes("r"))
	for range 2 {
		m = pressDeliver(m, down)
	}
	m = pressDeliver(m, right)
	m = search(m, "zebra")
	if s, ok := m.sessions.Selected(); !ok || s.ID != "aaa" {
		t.Fatalf("searching the label: selected %+v, %v", s, ok)
	}
	if err := store.DeleteLabel("zebra"); err != nil {
		t.Fatal(err)
	}
	m = pressDeliver(m, runes("r"))
	if m.label != "" || m.agents.Selected() != "qoder" {
		t.Errorf("label %q, row %q; want Qoder's list", m.label, m.agents.Selected())
	}
	if s, ok := m.sessions.Selected(); m.sessions.Filtered() || !ok || s.ID != "qqq" {
		t.Errorf("filtered %v, selected %+v; want Qoder's whole list:\n%s", m.sessions.Filtered(), s, screen(m))
	}
}

func TestSearchByLabel(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "zebra", claudeAAA)
	m = pressDeliver(m, runes("r"))
	m = pressDeliver(m, right)
	m = search(m, "zebra")
	if s, ok := m.sessions.Selected(); !ok || s.ID != "aaa" || !m.sessions.Filtered() {
		t.Errorf("selected %+v, %v, filtered %v; want aaa found:\n%s", s, ok, m.sessions.Filtered(), screen(m))
	}
}

// The trash shows no labels, so its search doesn't look in them.
func TestSearchInTrash_IgnoresLabels(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "zebra", claudeAAA)
	m = pressDeliver(m, runes("r"))
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, runes("y"))
	m = pressDeliver(m, esc)
	for !m.inTrash {
		m = pressDeliver(m, down)
	}
	m = pressDeliver(m, right)
	m.labels = map[string][]string{"claude:aaa": {"zebra"}} // as if loaded, to prove the trash doesn't look
	m.loadTrash()
	if v := screen(typeSearch(m, "zebra")); !strings.Contains(v, `no matches for "zebra"`) {
		t.Errorf("found by a label the trash doesn't show:\n%s", v)
	}
}

// A delete or restore that finishes after moving to another list still shows
// there.
func TestLateDeleteAndRestore(t *testing.T) {
	m, _, _ := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("d"))
	m, deleting := press(m, runes("y"))
	m = pressDeliver(m, esc)
	for range 2 { // Qoder, then Trash
		m = pressDeliver(m, down)
	}
	if m = deliver(m, deleting); !m.inTrash || m.sessions.Len() != 1 {
		t.Errorf("in the trash %v, %d listed; want the deleted session", m.inTrash, m.sessions.Len())
	}

	m = pressDeliver(m, right)
	m, restoring := press(m, runes("u"))
	m = pressDeliver(m, esc)
	for range 2 { // Qoder, then Claude
		m = pressDeliver(m, tea.KeyMsg{Type: tea.KeyUp})
	}
	if m = deliver(m, restoring); m.inTrash || m.sessions.Len() != 1 {
		t.Errorf("in the trash %v, %d listed; want the restored session in Claude's list", m.inTrash, m.sessions.Len())
	}
}

// With the status showing, 120 columns still have room for l and ctrl+k.
func TestHints_LabelsAndCommandsFit(t *testing.T) {
	m, _, _ := trashModel(t)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = pressDeliver(next.(model), right)
	m.status.OK("refreshed")
	if v := screen(m); !strings.Contains(v, "l labels") || !strings.Contains(v, "ctrl+k commands") {
		t.Errorf("hints missing:\n%s", v)
	}
}

// runLine runs a line in the command bar and what it starts.
func runLine(m model, line string) model {
	m = pressDeliver(m, ctrlK)
	return typeLine(m, line)
}

// label makes a label at 0, which the agents pane shows.
func TestLabelCommand(t *testing.T) {
	m, store, _ := trashModel(t)
	m = runLine(m, "label idle")
	if list, err := store.LabelCounts(); err != nil || !slices.Equal(list, []db.Label{{Name: "idle"}}) {
		t.Errorf("labels %v, %v; want idle at 0", list, err)
	}
	if view := screen(m); !strings.Contains(view, `new label "idle"`) || !strings.Contains(view, "idle             0") {
		t.Errorf("want the status and the row:\n%s", view)
	}

	// Made meanwhile, after the bar checked the name.
	m = deliver(m, m.apply(event.NewLabel{Name: "IDLE"}))
	if view := screen(m); !strings.Contains(view, `label "IDLE" already exists`) {
		t.Errorf("want the error:\n%s", view)
	}
}

// The question counts what the row counts.
func TestDeleteLabel_Question(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "one", claudeAAA)
	if err := store.CreateLabel("idle"); err != nil {
		t.Fatal(err)
	}
	m = pressDeliver(m, runes("r"))
	for _, c := range []struct{ name, want, not string }{
		{"idle", "No session has it.", "1 session"}, // in the pane's order
		{"one", "1 session has it.", "No session"},
	} {
		for m.agents.Selected() != c.name {
			m = pressDeliver(m, down)
		}
		m = pressDeliver(m, runes("d"))
		title := fmt.Sprintf("Delete label %q?", c.name)
		if view := screen(m); !strings.Contains(view, title) || !strings.Contains(view, c.want) || strings.Contains(view, c.not) {
			t.Errorf("want %q, without %q:\n%s", c.want, c.not, view)
		}
		m = pressDeliver(m, esc)
	}
}

// d asks first, and only y deletes; ctrl+k answers no.
func TestDeleteLabel_OnlyY(t *testing.T) {
	m, store, _ := inLabel(t)
	m = pressDeliver(m, tea.KeyMsg{Type: tea.KeyLeft})
	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, runes("n"))
	if list, _ := store.LabelCounts(); len(list) != 1 || strings.Contains(screen(m), `Delete label "work"?`) {
		t.Fatalf("n deleted it, or left the question: %v\n%s", list, screen(m))
	}
	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, ctrlK)
	m = pressDeliver(m, esc)
	m = pressDeliver(m, runes("y"))
	if list, _ := store.LabelCounts(); len(list) != 1 {
		t.Errorf("y after the bar deleted the label: %v", list)
	}
}

// n in the agents pane opens the bar at label; in the sessions pane it does
// nothing.
func TestN_MakesALabel(t *testing.T) {
	m, store, _ := trashModel(t)
	m = pressDeliver(m, runes("n"))
	if !m.bar.Opened() || !strings.Contains(screen(m), "> label") {
		t.Fatalf("n did not open the bar at label:\n%s", screen(m))
	}
	m = typeLine(m, "idle")
	if list, _ := store.LabelCounts(); !slices.Equal(list, []db.Label{{Name: "idle"}}) {
		t.Errorf("labels = %v, want idle", list)
	}

	m = pressDeliver(m, right)
	if m = pressDeliver(m, runes("n")); m.bar.Opened() {
		t.Error("n opened the bar in the sessions pane")
	}
}

// d on a label row asks to delete the label; on an agent row it does nothing.
func TestD_DeletesALabel(t *testing.T) {
	m, store, _ := inLabel(t)
	m = pressDeliver(m, tea.KeyMsg{Type: tea.KeyLeft})
	if m.focus != agentPane || m.label != "work" || !strings.Contains(screen(m), "d delete label") {
		t.Fatalf("focus %v, label %q; want the label row and its hint:\n%s", m.focus, m.label, screen(m))
	}
	m = pressDeliver(m, runes("d"))
	if v := screen(m); !strings.Contains(v, `Delete label "work"?`) || !strings.Contains(v, "2 sessions have it.") {
		t.Fatalf("want the question:\n%s", screen(m))
	}
	m = pressDeliver(m, runes("y"))
	if list, _ := store.LabelCounts(); len(list) != 0 || m.label != "" || m.agents.Selected() != "qoder" {
		t.Errorf("labels %v, label %q, row %q; want none and Qoder", list, m.label, m.agents.Selected())
	}

	view := screen(m)
	if m = pressDeliver(m, runes("d")); screen(m) != view || strings.Contains(view, "d delete label") {
		t.Errorf("d on an agent row changed the screen, or its hint shows:\n%s", screen(m))
	}
}

// A label no session has says how to add one.
func TestLabelList_Empty(t *testing.T) {
	m, store, _ := trashModel(t)
	if err := store.CreateLabel("idle"); err != nil {
		t.Fatal(err)
	}
	m = pressDeliver(m, runes("r"))
	for m.label == "" {
		m = pressDeliver(m, down)
	}
	if view := screen(m); !strings.Contains(view, "no sessions with this label") || !strings.Contains(view, "l on a session adds it") {
		t.Errorf("want the empty state:\n%s", view)
	}
}

// A label's list holds every agent's sessions, so a refresh error from any
// agent shows, and the last selected agent's "refreshed" doesn't hide it.
func TestLabelList_RefreshErrorOfAnyAgent(t *testing.T) {
	m, _, _ := inLabel(t) // Qoder was the agent last selected
	m = deliver(m, func() tea.Msg { return refreshedMsg{agent: "claude", err: errors.New("unsupported database schema")} })
	m = deliver(m, func() tea.Msg { return refreshedMsg{agent: "qoder"} })
	if view := screen(m); !strings.Contains(view, "error: Claude Code: unsupported database schema") {
		t.Errorf("want Claude Code's error:\n%s", view)
	}

	m, _, _ = inLabel(t)
	m = deliver(m, func() tea.Msg { return refreshedMsg{agent: "qoder"} })
	if view := screen(m); !strings.Contains(view, "● refreshed") {
		t.Errorf("want refreshed:\n%s", view)
	}
}

// Enter on the bar n opened, with no name typed, makes nothing and says why.
func TestN_EnterOnNothing(t *testing.T) {
	m, store, _ := trashModel(t)
	m = pressDeliver(m, runes("n"))
	if m = pressDeliver(m, enter); !m.bar.Opened() || !strings.Contains(screen(m), "label needs a name") {
		t.Errorf("want the bar open and the error:\n%s", screen(m))
	}
	if list, _ := store.LabelCounts(); len(list) != 0 {
		t.Errorf("labels %v, want none", list)
	}
}

// With no agents there is no agent to go back to when the open label is
// deleted; the pane says so instead of crashing.
func TestDeleteLabel_NoAgents(t *testing.T) {
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if err := store.CreateLabel("idle"); err != nil {
		t.Fatal(err)
	}
	m := newModel(store, []agents.Source{}, "/home/u", nil, theme.Env{}, alwaysDark)
	for _, k := range []tea.KeyMsg{down, {Type: tea.KeyUp}, runes("d"), runes("y")} {
		m = pressDeliver(m, k)
	}
	if list, _ := store.LabelCounts(); len(list) != 0 || m.label != "" || !strings.Contains(screen(m), "no agents found") {
		t.Errorf("labels %v, label %q:\n%s", list, m.label, screen(m))
	}
}

// A label for a session a refresh dropped is refused; the popup loses its
// stale create row and takes enter again.
func TestPopup_CreateFails(t *testing.T) {
	m, store, _ := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	m = typeKeys(m, "fresh")
	if err := store.Remove(claudeAAA); err != nil {
		t.Fatal(err)
	}
	m = pressDeliver(m, enter)
	if v := screen(m); !strings.Contains(v, "the session is no longer listed") || strings.Contains(v, "create") || !m.labeling.Opened() {
		t.Errorf("want the error and no create row:\n%s", v)
	}
	if _, cmd := press(typeKeys(m, "fresh"), enter); cmd == nil {
		t.Error("enter does nothing after the failure")
	}
}
