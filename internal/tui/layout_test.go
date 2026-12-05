package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

// Issue #21: rows are fitted by ui.Width, but lipgloss pads the panes to their
// widest line by its own, narrower count, which pushed a line with a skin tone
// past the window again. No line of the frame may be wider than the window.
func TestView_WideTitlesStayInWindow(t *testing.T) {
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	now := time.Now()
	src := fakeSource{name: "claude", list: []session.Session{
		{Agent: "claude", ID: "a", Title: "Alpha task", Dir: "/tmp", LastUsed: now},
		{Agent: "claude", ID: "b", Title: "🏼🏼🏼🏼🏼🏼🏼", Dir: "/tmp/👍🏼", LastUsed: now.Add(-time.Minute)},
		{Agent: "claude", ID: "c", Title: "👨‍👩‍👧 family", Dir: "/tmp", LastUsed: now.Add(-2 * time.Minute)},
		{Agent: "claude", ID: "d", Title: "नमस्ते दुनिया", Dir: "/tmp", LastUsed: now.Add(-3 * time.Minute)},
	}}
	m := newModel(store, []agents.Source{src}, "/home/u", nil, theme.Env{}, alwaysDark)
	m = deliver(m, refresh(store, src))

	check := func(name string, m model) {
		t.Helper()
		lines := strings.Split(m.View(), "\n")
		for i, line := range lines {
			if w := ui.Width(ansi.Strip(line)); w > m.width {
				t.Errorf("%s: line %d is %d columns, window is %d: %q", name, i, w, m.width, ansi.Strip(line))
			}
		}
		// Clipping keeps lines in the window; the content must survive it too.
		if last := ansi.Strip(lines[len(lines)-1]); m.width >= 120 && !strings.Contains(last, "ctrl+k commands") {
			t.Errorf("%s: key hints lost from the status line: %q", name, last)
		}
	}
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 30}, {Width: 50, Height: 20}} {
		next, _ := m.Update(size)
		m := next.(model)
		check("list", m)
		m, _ = press(m, tea.KeyMsg{Type: tea.KeyRight})
		m, _ = press(m, down) // the skin tone row, its folder in the details box
		check("selected", m)
		m, _ = press(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
		check("export dialog", m)
	}
}
