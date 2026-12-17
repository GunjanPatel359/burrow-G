package sessionlist

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
	"github.com/muesli/termenv"

	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

var now = time.Now()

func newTest(width int, list ...session.Session) Model {
	m := New(theme.Get(theme.Default, theme.Env{}), "/home/u")
	m.SetSize(width, 10)
	m.SetSessions(list)
	return m
}

// send updates m and feeds back whatever its command produces, like Bubble Tea does.
func send(m Model, msg tea.Msg) Model {
	m, cmd := m.Update(msg)
	if cmd == nil {
		return m
	}
	out := cmd()
	if batch, ok := out.(tea.BatchMsg); ok {
		for _, c := range batch {
			if c != nil {
				m, _ = m.Update(c())
			}
		}
		return m
	}
	m, _ = m.Update(out)
	return m
}

func TestRow(t *testing.T) {
	s := session.Session{Title: "New title", LastUsed: now.Add(-2 * time.Hour), Bookmarked: true}
	first := strings.Split(newTest(60, s).View(), "\n")[1]

	for _, want := range []string{"✸", "New title", "2 hours ago"} {
		if !strings.Contains(first, want) {
			t.Errorf("row %q is missing %q", first, want)
		}
	}
}

func TestLongTitleFits(t *testing.T) {
	s := session.Session{Title: strings.Repeat("very long title ", 10), LastUsed: now}
	first, _, _ := strings.Cut(newTest(40, s).View(), "\n")
	if w := len([]rune(first)); w > 40 {
		t.Errorf("row is %d characters, want at most 40: %q", w, first)
	}
}

// Issue #21: GNOME Terminal and the JetBrains terminal draw every codepoint at
// its own width, so a skin tone or a Devanagari vowel sign takes columns of its
// own. A row wider than the pane wraps and corrupts the whole screen.
func TestWideTitleFits(t *testing.T) {
	drawn := func(s string) int { // columns as VTE draws them
		w := 0
		for _, r := range ansi.Strip(s) {
			w += vte.RuneWidth(r)
		}
		return w
	}
	for _, title := range []string{
		"🏼🏼🏼🏼🏼🏼🏼",
		"👍🏼 approve PR",
		"👨\u200d👩\u200d👧 family",
		"नमस्ते दुनिया",
		strings.Repeat("修", 45),
		strings.Repeat("👍🏼", 30),
	} {
		row := strings.Split(newTest(60, session.Session{Title: title, LastUsed: now}).View(), "\n")[1]
		if w := drawn(row); w > 60 {
			t.Errorf("row for %q is drawn %d columns wide, want at most 60: %q", title, w, ansi.Strip(row))
		}
		if !strings.HasSuffix(ansi.Strip(row), "just now ") {
			t.Errorf("row for %q lost its time: %q", title, ansi.Strip(row))
		}
	}
}

func TestSelected(t *testing.T) {
	m := newTest(60)
	if _, ok := m.Selected(); ok {
		t.Error("empty list should have no selection")
	}

	m.SetSessions([]session.Session{{ID: "aaa", LastUsed: now}, {ID: "bbb", LastUsed: now}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if s, ok := m.Selected(); !ok || s.ID != "bbb" {
		t.Errorf("Selected() = %+v, %v; want bbb", s, ok)
	}
	if m.Len() != 2 {
		t.Errorf("Len() = %d, want 2", m.Len())
	}
}

func TestSearchBoxOnlyWhileSearching(t *testing.T) {
	m := newTest(60, session.Session{Title: "Fix auth", Dir: "/home/u/proj", LastUsed: now})

	if !strings.Contains(strings.Split(m.View(), "\n")[1], "Fix auth") {
		t.Fatalf("second line should be the first session, got %q", m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	if !m.Searching() || !strings.Contains(m.View(), "Filter:") {
		t.Error("search box should appear after /")
	}
}

func TestSearchMatchesFolder(t *testing.T) {
	m := newTest(60,
		session.Session{ID: "a", Title: "One", Dir: "/home/u/alpha", LastUsed: now},
		session.Session{ID: "b", Title: "Two", Dir: "/home/u/beta", LastUsed: now},
	)
	for _, r := range "/beta" {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyEnter})
	if s, ok := m.Selected(); !ok || s.ID != "b" {
		t.Errorf("searching a folder name should find it, got %+v", s)
	}
}

func TestSelect(t *testing.T) {
	a := session.Session{Agent: "claude", ID: "a", LastUsed: now}
	b := session.Session{Agent: "claude", ID: "b", LastUsed: now}
	c := session.Session{Agent: "claude", ID: "c", LastUsed: now}
	m := newTest(60, a, b, c)

	m.Select(c.Key())
	if s, _ := m.Selected(); s.ID != "c" {
		t.Errorf("Select(c) left the cursor on %q", s.ID)
	}
	m.Select("claude:gone")
	if s, _ := m.Selected(); s.ID != "c" {
		t.Errorf("Select(unknown) moved the cursor to %q", s.ID)
	}
}

func TestSetSessions_KeepsSearchResults(t *testing.T) {
	one := session.Session{ID: "a", Title: "One", Dir: "/home/u/alpha", LastUsed: now}
	two := session.Session{ID: "b", Title: "Two", Dir: "/home/u/beta", LastUsed: now}
	m := newTest(60, one, two)
	for _, r := range "/beta" {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyEnter})

	m.SetSessions([]session.Session{one, two})
	if s, ok := m.Selected(); !ok || s.ID != "b" {
		t.Errorf("after reloading, the search should still show beta; selected %+v, %v", s, ok)
	}
}

func TestSearchLineAlwaysShown(t *testing.T) {
	m := newTest(60,
		session.Session{ID: "a", Title: "One", LastUsed: now},
		session.Session{ID: "b", Title: "Two", LastUsed: now},
	)
	if first, _, _ := strings.Cut(m.View(), "\n"); !strings.Contains(first, "/ search") {
		t.Fatalf("first line should be the search hint, got %q", first)
	}
	before := strings.Count(m.View(), "\n")
	for _, r := range "/x" {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if strings.Contains(m.View(), "/ search") {
		t.Error("hint should give way to the filter line")
	}
	if got := strings.Count(m.View(), "\n"); got != before {
		t.Errorf("height changed: %d -> %d lines", before, got)
	}
}

func TestTitleParts(t *testing.T) {
	th := theme.Get(theme.Default, theme.Env{})
	// Filter text is Title + " " + folder; offsets are bytes into it.
	cases := []struct {
		name, title string
		matches     []int
		width       int
		want        []string // parts, matched ones in [brackets]
	}{
		{"no search", "Fix auth", nil, 40, []string{"Fix auth"}},
		{"match", "Fix auth", []int{4, 5}, 40, []string{"Fix ", "[au]", "th"}},
		{"spaces collapse", "Fix   auth", []int{0, 6}, 40, []string{"[F]", "ix ", "[a]", "uth"}},
		{"folder match dropped", "Fix", []int{0, 4, 5}, 40, []string{"[F]", "ix"}},
		{"cut match dropped", "Fix auth now", []int{0, 9}, 8, []string{"[F]", "ix aut…"}},
		{"wide runes", "日本 test", []int{3, 7}, 40, []string{"日", "[本]", " ", "[t]", "est"}},
		{"skin tone matched whole", "👍🏼 ok", []int{0}, 40, []string{"[👍🏼]", " ok"}},
		{"conjunct matched whole", "नमस्ते", []int{0}, 40, []string{"[न]", "मस्ते"}},
	}
	for _, c := range cases {
		var got []string
		for _, p := range titleParts(th, c.title, c.matches, c.width) {
			if p.Style.GetForeground() == th.Match.GetForeground() {
				got = append(got, "["+p.Text+"]")
			} else {
				got = append(got, p.Text)
			}
		}
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%s: parts = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSearchHighlightsTitle(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	m := newTest(60, session.Session{Title: "Fix auth", Dir: "/home/u/proj", LastUsed: now})
	for _, r := range "/auth" {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyEnter})

	// The renderer's own code for the color: it rounds some channels down.
	seq := termenv.TrueColor.Color(string(m.theme.Match.GetForeground().(lipgloss.Color))).Sequence(false)
	drawn := func(text string) *regexp.Regexp {
		return regexp.MustCompile(seq + `[;0-9]*m` + text)
	}
	row := strings.Split(m.View(), "\n")[1]
	if !drawn("auth").MatchString(row) {
		t.Errorf("the matched runes should be drawn in Match: %q", row)
	}
	if drawn("Fix").MatchString(row) {
		t.Errorf("unmatched runes should keep the row color: %q", row)
	}
}

func TestNoMatches(t *testing.T) {
	m := newTest(60, session.Session{Title: "Fix auth", LastUsed: now})
	for _, r := range "/zzz" {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	v := m.View()
	if !strings.Contains(v, `no matches for "zzz"`) || !strings.Contains(v, "esc clears the search") {
		t.Errorf("empty search should say so:\n%s", v)
	}
	if !strings.Contains(v, "Filter:") {
		t.Errorf("the search box should stay while typing:\n%s", v)
	}
	if got := strings.Count(v, "\n") + 1; got != 10 {
		t.Errorf("view is %d lines, want the 10 it was given", got)
	}
}

// Pages turn only with pgdown and pgup: → and ← belong to the app (← goes
// back to the agents pane, so a page turned with → couldn't be turned back),
// and single letters like d stay free for commands. ↓ still scrolls past a page.
func TestPageKeys(t *testing.T) {
	var list []session.Session
	for i := range 30 {
		list = append(list, session.Session{ID: fmt.Sprintf("s%02d", i), Title: fmt.Sprintf("title %02d", i), LastUsed: now})
	}
	for _, k := range []tea.KeyMsg{
		{Type: tea.KeyRight}, {Type: tea.KeyLeft},
		{Type: tea.KeyRunes, Runes: []rune("l")}, {Type: tea.KeyRunes, Runes: []rune("h")},
		{Type: tea.KeyRunes, Runes: []rune("f")}, {Type: tea.KeyRunes, Runes: []rune("d")},
		{Type: tea.KeyRunes, Runes: []rune("b")}, {Type: tea.KeyRunes, Runes: []rune("u")},
	} {
		m := send(newTest(60, list...), k)
		if s, _ := m.Selected(); s.ID != "s00" || !strings.Contains(m.View(), "title 00") {
			t.Errorf("%q moved the list: selected %q\n%s", k, s.ID, m.View())
		}
	}

	m := send(newTest(60, list...), tea.KeyMsg{Type: tea.KeyPgDown})
	if s, _ := m.Selected(); s.ID == "s00" || strings.Contains(m.View(), "title 00") {
		t.Errorf("pgdown should turn the page: selected %q\n%s", s.ID, m.View())
	}
	m = send(m, tea.KeyMsg{Type: tea.KeyPgUp})
	if !strings.Contains(m.View(), "title 00") {
		t.Errorf("pgup should turn the page back:\n%s", m.View())
	}

	m = newTest(60, list...)
	for range 12 {
		m = send(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	if s, _ := m.Selected(); s.ID != "s12" || !strings.Contains(m.View(), "title 12") {
		t.Errorf("↓ should still move past a page: selected %q\n%s", s.ID, m.View())
	}
}

// vte counts each codepoint at its own width, like VTE. Ambiguous characters
// count 1 whatever the locale (go-runewidth's default follows it).
// Keep in step with perCodepoint in internal/tui/ui/text.go.
var vte = &runewidth.Condition{EastAsianWidth: false, StrictEmojiNeutral: true}

// Search finds a session by its labels. Only letters of the title are marked.
func TestSearchFindsLabels(t *testing.T) {
	m := newTest(60)
	a := session.Session{Agent: "claude", ID: "a", Title: "Alpha", LastUsed: now}
	b := session.Session{Agent: "codex", ID: "b", Title: "Beta", LastUsed: now}
	m.SetLabels(map[string][]string{"codex:b": {"client-x", "urgent"}}, "")
	m.SetSessions([]session.Session{a, b})
	m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	for _, r := range "urgent" {
		m = send(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Beta") || strings.Contains(view, "Alpha") {
		t.Errorf("searching a label shows:\n%s", view)
	}
	if s, ok := m.Selected(); !ok || s != b {
		t.Errorf("selected = %+v, want Beta", s)
	}
}

// When the list gets shorter than the cursor, after the last row was deleted
// or lost its label, the cursor moves to the new last row.
func TestSetSessions_ShorterKeepsCursorInList(t *testing.T) {
	a := session.Session{ID: "a", Title: "Alpha", LastUsed: now}
	b := session.Session{ID: "b", Title: "Beta", LastUsed: now}
	m := newTest(60, a, b)
	m.Select(b.Key())
	m.SetSessions([]session.Session{a})
	if s, ok := m.Selected(); !ok || s.ID != "a" {
		t.Errorf("selected = %+v, %v; want Alpha", s, ok)
	}
	m.SetSessions(nil)
	m.SetSessions([]session.Session{a})
	if s, ok := m.Selected(); !ok || s.ID != "a" {
		t.Errorf("after an empty list: selected = %+v, %v; want Alpha", s, ok)
	}
}

// labeledRow is the row of a session with these labels, as plain text.
func labeledRow(width int, title, open string, labels ...string) string {
	s := session.Session{Agent: "claude", ID: "a", Title: title, LastUsed: now}
	m := newTest(width)
	m.SetLabels(map[string][]string{s.Key(): labels}, open)
	m.SetSessions([]session.Session{s})
	return ansi.Strip(strings.Split(m.View(), "\n")[1])
}

// Labels follow the title. They take the room it leaves, or a third of the
// row when it is long, and +N counts the ones that aren't shown.
func TestRowLabels(t *testing.T) {
	long := strings.Repeat("very long title ", 10)
	for _, c := range []struct {
		name, title, open string
		width             int
		labels            []string
		want              string // the row between its marker and the gap before the time
	}{
		{"all fit", "Fix login", "", 60, []string{"bug-123", "work"}, "Fix login [bug-123] [work]"},
		{"three at most", "Fix login", "", 60, []string{"a", "b", "c", "d", "e"}, "Fix login [a] [b] [c] +2"},
		{"fewer when they don't fit", "Fix login", "", 60, []string{"client-one", "client-three", "client-two"}, "Fix login [client-one] [client-three] +1"},
		{"long title", long, "", 60, []string{"bug-123", "work"}, "very long title very long title … [bug-123] +1"},
		{"long name", "Fix login", "", 60, []string{"abcdefghijklmnopqrstuvwxyz"}, "Fix login [abcdefghijklmno…]"},
		{"long title and name", long, "", 60, []string{"abcdefghijklmnopqrstuvwxyz"}, "very long title very long titl… [abcdefghijk…]"},
		{"open label left out", "Fix login", "work", 60, []string{"bug-123", "work"}, "Fix login [bug-123]"},
		{"only the open label", "Fix login", "work", 60, []string{"work"}, "Fix login"},
		{"no labels", "Fix login", "", 60, nil, "Fix login"},
		{"narrowest with labels", "Fix login", "", 48, []string{"work"}, "Fix login [work]"},
		{"too narrow", "Fix login", "", 47, []string{"work"}, "Fix login"},
	} {
		row := labeledRow(c.width, c.title, c.open, c.labels...)
		got, ok := strings.CutSuffix(row, "just now ")
		if got = strings.TrimSpace(strings.TrimPrefix(got, "▌")); !ok || got != c.want {
			t.Errorf("%s: row %q, want %q and the time", c.name, row, c.want)
		}
	}
}

// Wide label names are measured like wide titles, so the row can't wrap (#21).
func TestWideLabelsFit(t *testing.T) {
	for _, name := range []string{strings.Repeat("🏼", 12), strings.Repeat("修", 30), "नमस्ते दुनिया", "👨\u200d👩\u200d👧 family"} {
		for _, title := range []string{"Fix", strings.Repeat("修", 45)} {
			row := labeledRow(60, title, "", name, name+"2", name+"3")
			w := 0
			for _, r := range row {
				w += vte.RuneWidth(r)
			}
			if w > 60 || !strings.HasSuffix(row, "just now ") || !strings.Contains(row, "[") {
				t.Errorf("row is drawn %d columns wide, want at most 60, with a label and the time: %q", w, row)
			}
		}
	}
}

// Leaving the open label out of the rows must not change the caller's labels:
// the details box and search still use all of them.
func TestSetLabels_KeepsTheCallersLabels(t *testing.T) {
	labels := map[string][]string{"claude:a": {"alpha", "work"}}
	m := newTest(60)
	m.SetLabels(labels, "alpha")
	m.SetSessions([]session.Session{{Agent: "claude", ID: "a", Title: "Fix", LastUsed: now}})
	if got := labels["claude:a"]; got[0] != "alpha" || got[1] != "work" {
		t.Errorf("labels are now %q", got)
	}
}
