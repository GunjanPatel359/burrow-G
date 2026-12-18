package commandbar

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/commands"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

func newBar(t *testing.T) Model {
	t.Helper()
	return newBarWith(t, []string{"dracula", "nord"})
}

func newBarWith(t *testing.T, themes []string) Model {
	t.Helper()
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	svc := commands.New(command.Env{
		Store:   store,
		Themes:  themes,
		Current: func() string { return "" },
	})
	m := New(theme.Get(theme.Default, theme.Env{}), svc)
	m.SetWidth(60)
	m.Open("", command.Selected{})
	return m
}

// newLabelBar is a bar opened at "label " on a session that has "client x",
// with the label "work" in use on another one.
func newLabelBar(t *testing.T) (Model, session.Session) {
	t.Helper()
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	s := session.Session{Agent: "claude", ID: "a"}
	other := session.Session{Agent: "claude", ID: "b"}
	if err := store.Save("claude", []session.Session{s, other}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ToggleLabel(s, "client x"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ToggleLabel(other, "work"); err != nil {
		t.Fatal(err)
	}
	m := New(theme.Get(theme.Default, theme.Env{}), commands.New(command.Env{Store: store}))
	m.SetWidth(60)
	m.Open("label ", command.Selected{Session: &s, Labels: []string{"client x"}})
	return m, s
}

func press(m Model, key tea.KeyMsg) (Model, tea.Msg) {
	m, cmd := m.Update(key)
	if cmd == nil {
		return m, nil
	}
	return m, cmd()
}

func typeText(m Model, s string) Model {
	for _, r := range s {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

var (
	keyTab   = tea.KeyMsg{Type: tea.KeyTab}
	keyDown  = tea.KeyMsg{Type: tea.KeyDown}
	keyEnter = tea.KeyMsg{Type: tea.KeyEnter}
	keyEsc   = tea.KeyMsg{Type: tea.KeyEsc}
	keyCtrlK = tea.KeyMsg{Type: tea.KeyCtrlK}
)

// inside is the suggestions without the panel's frame.
func inside(m Model) []string {
	rows := m.Rows()
	if len(rows) < 2 {
		return nil
	}
	return rows[1 : len(rows)-1]
}

func TestTypingShowsSuggestions(t *testing.T) {
	m := typeText(newBar(t), "th")
	if rows := m.Rows(); len(rows) != 3 || !strings.Contains(rows[0], "commands") || !strings.Contains(rows[1], "theme") {
		t.Errorf("rows = %q, want theme in the commands panel", rows)
	}
}

func TestTabCompletes(t *testing.T) {
	m, _ := press(typeText(newBar(t), "th"), keyTab)
	if got := m.input.Value(); got != "theme " {
		t.Errorf("input = %q", got)
	}
	m, _ = press(typeText(newBar(t), "theme d"), keyTab)
	if got := m.input.Value(); got != "theme dracula " {
		t.Errorf("input = %q", got)
	}
}

func TestDownEmitsPreview(t *testing.T) {
	m := typeText(newBar(t), "theme ")
	_, msg := press(m, keyDown)
	want := PreviewMsg{Event: event.ThemeChanged{Name: "nord", Preview: true}}
	if msg != want {
		t.Errorf("msg = %#v", msg)
	}
}

func TestEnterRuns(t *testing.T) {
	m, msg := press(typeText(newBar(t), "quit"), keyEnter)
	if msg != (RanMsg{Event: event.Quit{}}) || m.Opened() {
		t.Errorf("msg = %#v, opened = %v", msg, m.Opened())
	}
}

func TestEnterErrorKeepsOpen(t *testing.T) {
	m, _ := press(typeText(newBar(t), "nope"), keyEnter)
	if !m.Opened() || !strings.Contains(m.View(), "unknown command") {
		t.Errorf("view = %q", m.View())
	}
}

func TestEscClearsThenCloses(t *testing.T) {
	m, _ := press(typeText(newBar(t), "th"), keyEsc)
	if !m.Opened() || m.input.Value() != "" {
		t.Fatalf("opened = %v, input = %q", m.Opened(), m.input.Value())
	}
	m, msg := press(m, keyEsc)
	if msg != (ClosedMsg{}) || m.Opened() {
		t.Errorf("msg = %#v, opened = %v", msg, m.Opened())
	}
}

func TestCtrlKCloses(t *testing.T) {
	m, msg := press(newBar(t), keyCtrlK)
	if msg != (ClosedMsg{}) || m.Opened() {
		t.Errorf("msg = %#v, opened = %v", msg, m.Opened())
	}
}

func TestTabKeepsOpeningQuote(t *testing.T) {
	m, _ := press(typeText(newBar(t), `theme "d`), keyTab)
	if got := m.input.Value(); got != `theme "dracula" ` {
		t.Errorf("input = %q", got)
	}
}

// previews runs cmd and returns the PreviewMsgs it sends.
func previews(cmd tea.Cmd) []PreviewMsg {
	if cmd == nil {
		return nil
	}
	var out []PreviewMsg
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			out = append(out, previews(c)...)
		}
	case PreviewMsg:
		out = append(out, msg)
	}
	return out
}

func TestTypingPreviewsFirstRow(t *testing.T) {
	m, _ := press(typeText(newBar(t), "theme "), keyDown)
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	want := []PreviewMsg{{Event: event.ThemeChanged{Name: "dracula", Preview: true}}}
	if got := previews(cmd); len(got) != 1 || got[0] != want[0] {
		t.Errorf("after typing d: %#v", got)
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	if got := previews(cmd); len(got) != 1 || got[0] != (PreviewMsg{}) {
		t.Errorf("no rows should send a nil preview: %#v", got)
	}
}

func TestEnterRunsHighlightedCommand(t *testing.T) {
	m, _ := press(newBar(t), keyDown) // theme → refresh
	m, msg := press(m, keyEnter)
	if msg != (RanMsg{Event: event.Refresh{}}) || m.Opened() {
		t.Errorf("msg = %#v, opened = %v", msg, m.Opened())
	}
}

func TestEnterOnCommandNeedingValueShowsChoices(t *testing.T) {
	m, _ := press(newBar(t), keyEnter) // first row is theme
	if !m.Opened() || m.err != nil || m.input.Value() != "theme " {
		t.Fatalf("opened = %v, err = %v, input = %q", m.Opened(), m.err, m.input.Value())
	}
	if rows := inside(m); len(rows) != 2 || !strings.Contains(rows[0], "dracula") {
		t.Errorf("rows = %q, want the themes", rows)
	}
}

func TestEnterPicksHighlightedValue(t *testing.T) {
	m, _ := press(typeText(newBar(t), "theme "), keyDown) // dracula → nord
	m, msg := press(m, keyEnter)
	if msg != (RanMsg{Event: event.ThemeChanged{Name: "nord"}}) || m.Opened() {
		t.Errorf("msg = %#v, opened = %v", msg, m.Opened())
	}
}

func TestEnterCompletesPartWord(t *testing.T) {
	_, msg := press(typeText(newBar(t), "theme d"), keyEnter)
	if msg != (RanMsg{Event: event.ThemeChanged{Name: "dracula"}}) {
		t.Errorf("msg = %#v", msg)
	}
}

func TestEnterRunsFullLineAsTyped(t *testing.T) {
	_, msg := press(typeText(newBar(t), "theme nord "), keyEnter)
	if msg != (RanMsg{Event: event.ThemeChanged{Name: "nord"}}) {
		t.Errorf("msg = %#v", msg)
	}
}

func TestTabPreviewsCompletedValue(t *testing.T) {
	// nord isn't row 0 after the refresh, so this tells the two apart.
	for _, c := range []struct{ line, want string }{{"theme d", "dracula"}, {"theme n", "nord"}} {
		_, cmd := typeText(newBar(t), c.line).Update(keyTab)
		want := PreviewMsg{Event: event.ThemeChanged{Name: c.want, Preview: true}}
		if got := previews(cmd); len(got) != 1 || got[0] != want {
			t.Errorf("%q + tab: %#v", c.line, got)
		}
	}
}

func TestListScrollsPastSixRows(t *testing.T) {
	themes := []string{"t01", "t02", "t03", "t04", "t05", "t06", "t07", "t08", "t09", "t10"}
	m := typeText(newBarWith(t, themes), "theme ")
	if rows := inside(m); len(rows) != 6 || !strings.Contains(rows[0], "t01") {
		t.Fatalf("rows = %q, want the first six", rows)
	}
	for range 9 {
		m, _ = press(m, keyDown)
	}
	rows := inside(m)
	if len(rows) != 6 || !strings.Contains(rows[5], "t10") || !strings.Contains(rows[0], "t05") {
		t.Errorf("after 9 downs rows = %q, want t05..t10", rows)
	}
	_, msg := press(m, keyEnter)
	if msg != (RanMsg{Event: event.ThemeChanged{Name: "t10"}}) {
		t.Errorf("enter on the last row: %#v", msg)
	}
}

func TestOpenWithLine(t *testing.T) {
	m, _ := newLabelBar(t)
	rows := inside(m)
	if len(rows) != 2 || !strings.Contains(rows[0], "client x") || !strings.Contains(rows[0], "✓") ||
		!strings.Contains(rows[1], "work") || strings.Contains(rows[1], "✓") {
		t.Errorf("rows = %q, want both labels, ✓ on client x", rows)
	}
	// Nothing typed: one esc closes it. Something typed: esc clears first.
	if closed, msg := press(m, keyEsc); closed.Opened() || msg != (ClosedMsg{}) {
		t.Errorf("esc on the opening line: opened = %v, msg = %#v", closed.Opened(), msg)
	}
	if typed, _ := press(typeText(m, "wo"), keyEsc); !typed.Opened() || typed.input.Value() != "" {
		t.Errorf("esc after typing: opened = %v, input = %q", typed.Opened(), typed.input.Value())
	}
}

// A typed name runs as it is, so it can be new; a row picked with ↑/↓
// replaces all of it, spaces included. Enter on nothing takes no row: it would
// add or remove a label the user never chose.
func TestLabelTypedOrPicked(t *testing.T) {
	for _, c := range []struct {
		typed string
		keys  []tea.KeyMsg
		want  string
	}{
		{"wo", []tea.KeyMsg{keyEnter}, "wo"},
		{"", []tea.KeyMsg{keyDown, keyEnter}, "work"},
		{"client x", []tea.KeyMsg{keyDown, keyEnter}, "client x"},
		{"wo", []tea.KeyMsg{keyTab, keyDown, keyEnter}, "work"},
	} {
		m, s := newLabelBar(t)
		m = typeText(m, c.typed)
		var msg tea.Msg
		for _, k := range c.keys {
			m, msg = press(m, k)
		}
		if want := (RanMsg{Event: event.Label{Session: s, Name: c.want}}); msg != want || m.Opened() {
			t.Errorf("%q then %v: msg = %#v, want %#v", c.typed, c.keys, msg, want)
		}
	}

	m, _ := newLabelBar(t)
	if m, msg := press(m, keyEnter); msg != (PreviewMsg{}) || !m.Opened() || m.err != nil {
		t.Errorf("enter on nothing: msg = %#v, opened = %v, err = %v; want the choices still open", msg, m.Opened(), m.err)
	}
}

// Without a session the reason shows, even when the typed text matches a label.
func TestLabelWithoutSessionSaysWhy(t *testing.T) {
	m, _ := newLabelBar(t)
	m.Open("label ", command.Selected{})
	for _, typed := range []string{"", "wo", "work"} {
		if m, _ := press(typeText(m, typed), keyEnter); !m.Opened() || !strings.Contains(m.View(), "select a session first") {
			t.Errorf("%q: view = %q", typed, m.View())
		}
	}
}
