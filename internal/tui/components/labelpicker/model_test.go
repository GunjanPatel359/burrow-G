package labelpicker

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

var (
	up    = tea.KeyMsg{Type: tea.KeyUp}
	down  = tea.KeyMsg{Type: tea.KeyDown}
	enter = tea.KeyMsg{Type: tea.KeyEnter}
	esc   = tea.KeyMsg{Type: tea.KeyEsc}
)

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

var all = []Label{{"bug", 2}, {"client x", 3}, {"idle", 0}, {"work", 1}}

func opened() Model {
	return openedAt(100, 40)
}

func openedAt(w, h int) Model {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetSize(w, h)
	m.Open("Fix login redirect", all, []string{"bug", "client x"})
	return m
}

// typed types s one key at a time, as a terminal sends it.
func typed(m Model, s string) Model {
	for _, r := range s {
		m, _ = m.Update(runes(string(r)))
	}
	return m
}

func screen(m Model) string { return ansi.Strip(m.View()) }

// rowWith is the screen line holding s inside the card's edge cells, or "".
func rowWith(m Model, s string) string {
	for l := range strings.SplitSeq(screen(m), "\n") {
		if r := []rune(l); strings.Contains(l, s) && len(r) > 2 {
			return string(r[1 : len(r)-1])
		}
	}
	return ""
}

func msgOf(cmd tea.Cmd) tea.Msg {
	if cmd == nil {
		return nil
	}
	return cmd()
}

// Every label shows, A to Z as given, with ✓ on the session's and how many
// sessions have each.
func TestOpen_ListsEveryLabel(t *testing.T) {
	m := opened()
	for _, c := range []struct{ name, want string }{
		{"bug", "✓ bug"}, {"client x", "✓ client x"}, {"idle", "  idle"}, {"work", "  work"},
	} {
		if l := rowWith(m, " "+c.name+" "); !strings.Contains(l, c.want) {
			t.Errorf("row for %s = %q, want %q", c.name, l, c.want)
		}
	}
	for name, count := range map[string]string{"bug": "2 sessions", "idle": "unused", "work": "1 session "} {
		if l := rowWith(m, " "+name+" "); !strings.Contains(l, count) {
			t.Errorf("row for %s = %q, want %q", name, l, count)
		}
	}
	if !strings.Contains(screen(m), "   Labels  ") || !strings.Contains(screen(m), "   Fix login redirect  ") || !strings.Contains(rowWith(m, "bug"), "▌") {
		t.Errorf("want the title, the session under it and the cursor on bug:\n%s", screen(m))
	}
}

// Enter adds or removes the label under the cursor and leaves the popup open.
func TestEnter_TogglesAndStaysOpen(t *testing.T) {
	m := opened()
	m, _ = m.Update(down)
	m, cmd := m.Update(enter)
	if got := msgOf(cmd); got != (ToggleMsg{Name: "client x"}) || !m.Opened() {
		t.Errorf("got %#v, opened %v; want client x toggled and the popup open", got, m.Opened())
	}
}

// Typing filters by name, in any case. Space types a space: names have them.
// j and k type too; only the arrows move.
func TestTyping_Filters(t *testing.T) {
	m := typed(opened(), "CLIENT x")
	if rowWith(m, "bug") != "" || !strings.Contains(rowWith(m, "client x"), "▌") {
		t.Errorf("want only client x, selected:\n%s", screen(m))
	}
	if m := typed(opened(), "jk"); !strings.Contains(screen(m), "> jk") {
		t.Errorf("j and k must type:\n%s", screen(m))
	}
}

// A name no label has offers to make it, on top; enter makes it, adds it, and
// clears the line. Names match like the index matches them: ASCII letters in
// any case, other letters only as typed.
func TestTyping_NewName(t *testing.T) {
	m := typed(opened(), "  dev   docs ")
	if l := rowWith(m, "create"); !strings.Contains(l, `+ create "dev docs"`) || !strings.Contains(l, "▌") {
		t.Errorf("want the create row selected:\n%s", screen(m))
	}
	m, cmd := m.Update(enter)
	if got := msgOf(cmd); got != (ToggleMsg{Name: "dev docs"}) {
		t.Errorf("got %#v", got)
	}
	if !strings.Contains(screen(m), "search or name a new label") {
		t.Errorf("the line should be empty again:\n%s", screen(m))
	}

	for typedName, create := range map[string]bool{"WORK": false, "wor": true, "Éte": true} {
		m := opened()
		m.Open("t", append(slices.Clone(all), Label{"éte", 1}), nil)
		m = typed(m, typedName)
		if got := rowWith(m, "create") != ""; got != create {
			t.Errorf("%q: create row %v, want %v:\n%s", typedName, got, create, screen(m))
		}
	}
	m = typed(opened(), "WORK")
	if _, cmd := m.Update(enter); msgOf(cmd) != (ToggleMsg{Name: "work"}) {
		t.Errorf("WORK then enter should toggle work, got %#v", msgOf(cmd))
	}
}

// A name that can't be a label says why and sends nothing.
func TestTyping_BadName(t *testing.T) {
	for _, c := range []struct{ name, why string }{
		{"a\u202eb", "a label can't have text direction characters"},
		{"\u200b", ""}, // nothing visible: no row to make it
	} {
		m := typed(opened(), c.name)
		if c.why == "" {
			if rowWith(m, "create") != "" {
				t.Errorf("%q: offered to make it:\n%s", c.name, screen(m))
			}
			continue
		}
		m, cmd := m.Update(enter)
		if cmd != nil || !strings.Contains(screen(m), c.why) {
			t.Errorf("%q: cmd %v, want %q shown:\n%s", c.name, cmd, c.why, screen(m))
		}
	}
	m := typed(opened(), strings.Repeat("x", 20))
	if !strings.Contains(screen(m), `"`+strings.Repeat("x", 15)+`"`) || strings.Contains(screen(m), strings.Repeat("x", 16)) {
		t.Errorf("a name stops at 15 characters:\n%s", screen(m))
	}
}

// esc clears what was typed first, then closes.
func TestEsc(t *testing.T) {
	m, cmd := typed(opened(), "cl").Update(esc)
	if cmd != nil || !m.Opened() || rowWith(m, "idle") == "" {
		t.Errorf("esc with text: cmd %v, opened %v:\n%s", cmd, m.Opened(), screen(m))
	}
	m, cmd = m.Update(esc)
	if msgOf(cmd) != (ClosedMsg{}) || m.Opened() {
		t.Errorf("esc on an empty line: %#v, opened %v", msgOf(cmd), m.Opened())
	}
}

// New labels keep the cursor on the label it was on, or on one just made.
func TestSetLabels_KeepsTheCursor(t *testing.T) {
	m := opened()
	m, _ = m.Update(down)
	m, _ = m.Update(down) // idle
	m.SetLabels(append([]Label{{"aaa", 1}}, all...), []string{"idle"})
	if l := rowWith(m, " idle "); !strings.Contains(l, "▌") || !strings.Contains(l, "✓") {
		t.Errorf("want the cursor still on idle, now checked:\n%s", screen(m))
	}

	m = typed(opened(), "zebra")
	m, _ = m.Update(enter)
	m.SetLabels(append(slices.Clone(all), Label{"zebra", 1}), []string{"zebra"})
	if l := rowWith(m, "zebra"); !strings.Contains(l, "▌") {
		t.Errorf("want the cursor on the new label:\n%s", screen(m))
	}
}

// Many labels scroll, keeping the cursor in view; the arrows stop at the ends.
func TestScroll(t *testing.T) {
	var many []Label
	for i := range 20 {
		many = append(many, Label{fmt.Sprintf("label %02d", i), 1})
	}
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetSize(100, 40)
	m.Open("t", many, nil)
	m, _ = m.Update(up)
	for range 25 {
		m, _ = m.Update(down)
	}
	if !strings.Contains(rowWith(m, "label 19"), "▌") || rowWith(m, "label 00") != "" {
		t.Errorf("want the last label selected and the first scrolled away:\n%s", screen(m))
	}
	m.SetSize(100, 14)
	if v := ansi.Strip(m.View()); !strings.Contains(v, "label 19") || len(strings.Split(v, "\n")) > 14 {
		t.Errorf("a short screen still shows the cursor's row and fits:\n%s", v)
	}
}

// Without labels, the popup says how to make one.
func TestNoLabels(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetSize(100, 40)
	m.Open("t", nil, nil)
	if !strings.Contains(screen(m), "no labels yet: type a name to make one") {
		t.Errorf("want the hint:\n%s", screen(m))
	}
	if _, cmd := m.Update(enter); cmd != nil {
		t.Error("enter with nothing to pick sent something")
	}
}

// Every line of the popup is as wide as its frame, on any screen, with the
// placeholder or a long name typed.
func TestView_Width(t *testing.T) {
	for _, w := range []int{30, 60, 100, 200} {
		for _, text := range []string{"", strings.Repeat("ab ", 8)} {
			m := typed(openedAt(w, 40), text)
			lines := strings.Split(m.View(), "\n")
			want := ansi.StringWidth(lines[0])
			for _, l := range lines {
				if got := ansi.StringWidth(l); got != want || got > max(w, 24) {
					t.Errorf("width %d, typed %q: line %d wide, frame %d: %q", w, text, got, want, ansi.Strip(l))
				}
			}
		}
	}
}

// Keys that do nothing aren't offered: without rows only esc is.
func TestHints(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetSize(100, 40)
	m.Open("t", nil, nil)
	if v := screen(m); strings.Contains(v, "enter") || !strings.Contains(v, "esc close") {
		t.Errorf("want only esc:\n%s", v)
	}
	if v := screen(typed(m, "new")); !strings.Contains(v, "enter create") {
		t.Errorf("want enter create:\n%s", v)
	}
	if v := screen(opened()); !strings.Contains(v, "enter add/remove · esc close") || strings.Contains(v, "ctrl+d") {
		t.Errorf("want every key:\n%s", v)
	}
}

// A part of a name searches: enter takes the first label it matches. The row
// that makes the name comes after the matches.
func TestTyping_PartSearches(t *testing.T) {
	m := typed(opened(), "cl")
	if !strings.Contains(rowWith(m, "client x"), "▌") || strings.Contains(rowWith(m, "create"), "▌") {
		t.Errorf("want client x selected, create after it:\n%s", screen(m))
	}
	if v := screen(m); strings.Index(v, "client x") > strings.Index(v, `create "cl"`) {
		t.Errorf("create should come after the matches:\n%s", v)
	}
	if _, cmd := m.Update(enter); msgOf(cmd) != (ToggleMsg{Name: "client x"}) {
		t.Errorf("enter: %#v, want client x", msgOf(cmd))
	}
}

// The search line is drawn on its inset band from end to end: the text
// input's own padding used to leave the terminal's background showing.
func TestSearchLine_OnField(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	th := theme.Get(theme.Default, theme.Env{})
	f := th.Field.Render(" ")
	field := f[strings.Index(f, "48;"):strings.IndexByte(f, 'm')]
	for _, text := range []string{"", "wo"} {
		m := typed(opened(), text)
		var line string
		for l := range strings.SplitSeq(m.View(), "\n") {
			if strings.Contains(ansi.Strip(l), "> ") {
				line = l
			}
		}
		// Every cell from the prompt to the end of the band is on the band.
		on := false
		for _, chunk := range strings.Split(line, "\x1b[0m") {
			v := ansi.Strip(chunk)
			if strings.Contains(v, "> ") {
				on = true
			}
			if !on || v == "" {
				continue
			}
			if !strings.Contains(chunk, field) {
				if strings.TrimSpace(v) == "" && len(v) == 2 { // the padding after the band
					break
				}
				t.Errorf("typed %q: %q is drawn off the band", text, v)
			}
		}
	}
}

// A long session title is cut to one line, so the popup's height holds.
func TestView_LongLeadIsOneLine(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetSize(60, 20)
	m.Open(strings.Repeat("long title ", 20), all, nil)
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	if !strings.Contains(lines[2], "long title") || strings.Contains(lines[3], "long title") || !strings.Contains(lines[2], "…") {
		t.Errorf("want the lead on one line, cut:\n%s", strings.Join(lines, "\n"))
	}
}

// While a new label is being made, enter waits: the create row under the
// emptied line is stale until the labels come back.
func TestCreate_EnterWaitsForTheLabel(t *testing.T) {
	m, cmd := typed(opened(), "fresh").Update(enter)
	if got := msgOf(cmd); got != (ToggleMsg{Name: "fresh"}) {
		t.Fatalf("first enter = %#v", got)
	}
	m, cmd = m.Update(enter)
	if cmd != nil || strings.Contains(screen(m), "needs a name") {
		t.Errorf("second enter: cmd %v\n%s", cmd != nil, screen(m))
	}
	m.SetLabels(append(slices.Clone(all), Label{"fresh", 1}), []string{"bug", "client x", "fresh"})
	if v := screen(m); strings.Contains(v, "create") || strings.Contains(v, "needs a name") || !strings.Contains(rowWith(m, "fresh"), "▌✓ fresh") {
		t.Errorf("want fresh made and selected, no create row or error:\n%s", v)
	}
	if _, cmd := m.Update(enter); cmd == nil {
		t.Error("enter after the labels came back did nothing")
	}
}

// If making it failed, the labels come back unchanged: the stale create row
// goes, and enter works again.
func TestCreate_Failed(t *testing.T) {
	m, _ := typed(opened(), "fresh").Update(enter)
	m.SetLabels(all, []string{"bug", "client x"})
	if v := screen(m); strings.Contains(v, "create") {
		t.Errorf("stale create row:\n%s", v)
	}
	if _, cmd := typed(m, "fresh").Update(enter); msgOf(cmd) != (ToggleMsg{Name: "fresh"}) {
		t.Error("enter after a failed create did nothing")
	}
}
