package details

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

func TestView_Session(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetWidth(80)
	s := session.Session{ID: "aaa-111", Dir: "/tmp/proj", LastUsed: time.Now().Add(-2 * time.Hour)}
	m.Show(s, []string{"claude", "--resume", "aaa-111"}, []string{"burrow-g", "client x"})

	v := m.View()
	for _, want := range []string{"burrow-g, client x", "aaa-111", "/tmp/proj", "claude --resume aaa-111", "2 hours ago"} {
		if !strings.Contains(v, want) {
			t.Errorf("view is missing %q:\n%s", want, v)
		}
	}
	if n := strings.Count(v, "\n") + 1; n != theme.DetailsHeight {
		t.Errorf("view has %d lines, want %d", n, theme.DetailsHeight)
	}
}

// Without labels the line is left out, and the box keeps its height.
func TestView_NoLabels(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.Show(session.Session{ID: "a", LastUsed: time.Now()}, nil, nil)
	v := ansi.Strip(m.View())
	if n := strings.Count(v, "\n") + 1; n != theme.DetailsHeight || strings.Contains(v, "labels") || strings.Contains(v, "none") {
		t.Errorf("%d lines, want %d and no labels line:\n%s", n, theme.DetailsHeight, v)
	}
}

func TestView_Trashed(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.ShowTrashed(session.Session{ID: "a", Agent: "claude"}, time.Now(), time.Now())
	if n := strings.Count(m.View(), "\n") + 1; n != theme.DetailsHeight {
		t.Errorf("trashed view has %d lines, want %d", n, theme.DetailsHeight)
	}
}

func TestView_Empty(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.Clear()

	v := m.View()
	if !strings.Contains(v, "no sessions") {
		t.Errorf("empty view = %q", v)
	}
	if n := strings.Count(v, "\n") + 1; n != theme.DetailsHeight {
		t.Errorf("empty view has %d lines, want %d", n, theme.DetailsHeight)
	}
}

// A folder or command of wide characters is cut by columns, not runes, so its
// line ends inside the pane (issue #21).
func TestView_WideTextFits(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetWidth(40)
	dir := "/home/u/" + strings.Repeat("项目", 20)
	m.Show(session.Session{ID: "aaa-111", Dir: dir, LastUsed: time.Now()}, []string{"claude", "--resume", "👍🏼👍🏼👍🏼👍🏼👍🏼👍🏼👍🏼👍🏼👍🏼👍🏼"}, []string{strings.Repeat("👍🏼", 30)})

	for _, line := range strings.Split(m.View(), "\n") {
		w := 0
		for _, r := range ansi.Strip(line) {
			w += vte.RuneWidth(r) // as VTE draws it
		}
		if w > 40 {
			t.Errorf("line is drawn %d columns wide, want at most 40: %q", w, ansi.Strip(line))
		}
	}
}

// vte counts each codepoint at its own width, like VTE. Ambiguous characters
// count 1 whatever the locale (go-runewidth's default follows it).
// Keep in step with perCodepoint in internal/tui/ui/text.go.
var vte = &runewidth.Condition{EastAsianWidth: false, StrictEmojiNeutral: true}
