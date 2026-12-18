package tui

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

var (
	claudeAAA = session.Session{Agent: "claude", ID: "aaa"}
	qoderQQQ  = session.Session{Agent: "qoder", ID: "qqq"}
	ctrlD     = tea.KeyMsg{Type: tea.KeyCtrlD}
)

func label(t *testing.T, store *db.DB, name string, sessions ...session.Session) {
	t.Helper()
	for _, s := range sessions {
		if c, err := store.ToggleLabel(s, name); err != nil || !c.Added {
			t.Fatalf("labeling %s: %+v, %v", s.Key(), c, err)
		}
	}
}

// typeKeys types s one key at a time, as a terminal sends it.
func typeKeys(m model, s string) model {
	for _, r := range s {
		m = pressDeliver(m, runes(string(r)))
	}
	return m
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

// l opens the popup over the list. A name typed and enter makes the label and
// adds it; enter again takes it off. The popup stays open until esc.
func TestL_MakesAddsAndRemoves(t *testing.T) {
	m, _, _ := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	if !m.labeling.Opened() || !strings.Contains(screen(m), "Labels · From files") || !strings.Contains(screen(m), "no labels yet") {
		t.Fatalf("l did not open the popup:\n%s", screen(m))
	}

	m = typeKeys(m, "client x")
	m = pressDeliver(m, enter)
	if got := m.labels["claude:aaa"]; !slices.Equal(got, []string{"client x"}) {
		t.Errorf("labels = %v, want client x", got)
	}
	for _, want := range []string{`new label "client x"`, "From files [client x]", "✓ client x", "1 session", "labels  client x"} {
		if !strings.Contains(screen(m), want) {
			t.Errorf("missing %q:\n%s", want, screen(m))
		}
	}

	m = pressDeliver(m, enter)
	if len(m.labels) != 0 || !m.labeling.Opened() || !strings.Contains(screen(m), `removed label "client x"`) {
		t.Errorf("labels = %v, open %v after removing:\n%s", m.labels, m.labeling.Opened(), screen(m))
	}
	if row := rowWith(t, m, " client x "); !strings.Contains(row, "unused") || strings.Contains(row, "✓") {
		t.Errorf("the label stays, unused and unchecked: %q", row)
	}

	m = pressDeliver(m, esc)
	if m.labeling.Opened() || strings.Contains(screen(m), "Labels ·") {
		t.Errorf("esc should close the popup:\n%s", screen(m))
	}
}

// While open, the popup takes every key: q types, it doesn't quit. ctrl+c
// still quits.
func TestPopup_TakesEveryKey(t *testing.T) {
	m, _, _ := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	m, cmd := press(m, runes("q"))
	if quits(cmd) || !strings.Contains(screen(m), "> q") {
		t.Errorf("q should type:\n%s", screen(m))
	}
	if _, cmd := press(m, tea.KeyMsg{Type: tea.KeyCtrlC}); !quits(cmd) {
		t.Error("ctrl+c should quit")
	}
}

// ctrl+d asks in the popup; y deletes the label from every session.
func TestPopup_DeletesALabel(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "work", claudeAAA, qoderQQQ)
	m = pressDeliver(m, runes("r"))
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	m = pressDeliver(m, ctrlD)
	if !strings.Contains(screen(m), `delete label "work"? 2 sessions have it`) {
		t.Fatalf("want the question:\n%s", screen(m))
	}
	m = pressDeliver(m, runes("y"))
	if list, _ := store.LabelCounts(); len(list) != 0 || len(m.labels) != 0 {
		t.Errorf("labels %v, %v; want none", list, m.labels)
	}
	for _, want := range []string{`deleted label "work"`, "no labels yet"} {
		if !strings.Contains(screen(m), want) {
			t.Errorf("missing %q:\n%s", want, screen(m))
		}
	}
	if strings.Contains(screen(m), "[work]") {
		t.Errorf("the row still shows the label:\n%s", screen(m))
	}
}

// The popup counts listed sessions: a trashed one isn't.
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
	if row := rowWith(t, m, "zebra"); !strings.Contains(row, "unused") {
		t.Errorf("a trashed session's label should be unused: %q", row)
	}
}

// l does nothing in the trash, and in the agents pane it still moves right.
func TestL_NotInTrashOrAgentsPane(t *testing.T) {
	m, _, _ := toTrash(t)
	if m = pressDeliver(m, runes("l")); m.labeling.Opened() {
		t.Error("l opened the popup in the trash")
	}
	m, _, _ = trashModel(t)
	if m = pressDeliver(m, runes("l")); m.labeling.Opened() || m.focus != sessionPane {
		t.Error("l in the agents pane should only go to the sessions")
	}
}

// Rows show a session's labels after its title; the trash shows none.
func TestRowsShowLabels(t *testing.T) {
	m, store, _ := trashModel(t)
	label(t, store, "work", claudeAAA)
	label(t, store, "client-x", claudeAAA)
	m = pressDeliver(m, runes("r"))
	m = pressDeliver(m, right)
	if row := rowWith(t, m, "From files"); !strings.Contains(row, "From files [client-x] [work] ") {
		t.Errorf("want both labels: %q", row)
	}

	m = pressDeliver(m, runes("d"))
	m = pressDeliver(m, runes("y"))
	m = pressDeliver(m, esc)
	for !m.inTrash {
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
		t.Errorf("a restore brings the labels back: %q", row)
	}
}

// Every line stays in the window, whatever the label, with the popup open.
func TestView_LabelNamesStayInWindow(t *testing.T) {
	for _, name := range []string{strings.Repeat("x", 40), strings.Repeat("👍🏼", 20), "नमस्ते दुनिया"} {
		m, store, _ := trashModel(t)
		label(t, store, name, claudeAAA)
		m = pressDeliver(m, runes("r"))
		m = pressDeliver(m, right)
		m = pressDeliver(m, runes("l"))
		for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 30}, {Width: 60, Height: 13}, {Width: 40, Height: 8}} {
			next, _ := m.Update(size)
			lines := strings.Split(next.(model).View(), "\n")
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

// Search finds a session by its labels: that is what they are for.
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

// A refresh while the popup is open keeps it open and its counts current.
func TestPopup_StaysOpenThroughRefresh(t *testing.T) {
	m, store, _ := trashModel(t)
	m = pressDeliver(m, right)
	m = pressDeliver(m, runes("l"))
	label(t, store, "work", qoderQQQ) // as another burrow-G would
	m = deliver(m, m.refreshAll())
	if row := rowWith(t, m, " work "); !m.labeling.Opened() || !strings.Contains(row, "1 session") {
		t.Errorf("open %v, want work counted: %q", m.labeling.Opened(), row)
	}
}
