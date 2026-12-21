package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

// A pick box shows the typed line under the title, rows with their right
// column, and a note; long names are cut so every line is the same width.
func TestPick(t *testing.T) {
	th := plainTheme()
	rows := []PickRow{
		{Left: []theme.Part{{Text: "✓ "}, {Text: "client x"}}, Right: []theme.Part{{Text: "3 sessions"}}},
		{Left: []theme.Part{{Text: "  "}, {Text: strings.Repeat("long name ", 8)}}, Right: []theme.Part{{Text: "unused"}}},
	}
	box := Pick(th, "Labels", `"Fix login" · Claude Code`, "› cli", rows, 1, theme.Part{Text: "a note"}, []key.Binding{yes}, 200)
	lines := strings.Split(box, "\n")
	text := visible(box)
	if !strings.Contains(visible(lines[1]), "Labels") || !strings.Contains(visible(lines[2]), `"Fix login" · Claude Code`) {
		t.Errorf("want the lead right under the title:\n%s", text)
	}
	for _, want := range []string{"› cli", "✓ client x", "3 sessions", "long name long", "…", "unused", "a note", "y delete"} {
		if !strings.Contains(text, want) {
			t.Errorf("box lost %q:\n%s", want, text)
		}
	}
	w := ansi.StringWidth(lines[0])
	if w != 64 {
		t.Errorf("box is %d wide on a wide screen, want 64", w)
	}
	for _, l := range lines {
		if ansi.StringWidth(l) != w {
			t.Errorf("line is %d wide, want %d: %q", ansi.StringWidth(l), w, visible(l))
		}
		if strings.Contains(l, "long name") && !strings.Contains(l, th.Glyph.Marker) {
			t.Errorf("the selected row has no marker: %q", visible(l))
		}
	}
	if n := len(strings.Split(visible(Pick(th, "t", "", "›", rows, 0, theme.Part{}, nil, 30)), "\n")[0]); n == 0 {
		t.Error("no box on a narrow screen")
	}
}

// One left edge: the title, the typed line, the rows' marks and the hints
// start in the same column, the selection marker in the padding before it,
// and the right column ends two cells from the side.
func TestPick_Aligned(t *testing.T) {
	th := plainTheme()
	rows := []PickRow{
		{Left: []theme.Part{{Text: "✓ "}, {Text: "client x"}}, Right: []theme.Part{{Text: "3 sessions"}}},
		{Left: []theme.Part{{Text: "  "}, {Text: "idle"}}, Right: []theme.Part{{Text: "unused"}}},
	}
	box := visible(Pick(th, "Labels", "lead", "> cli", rows, 0, theme.Part{}, []key.Binding{yes}, 200))
	col := func(line, s string) int { return Width(line[:strings.Index(line, s)]) }
	for _, l := range strings.Split(box, "\n") {
		for _, s := range []string{"Labels", "> cli", "✓ client x", "  idle", "y delete"} {
			if strings.Contains(l, s) {
				if at := col(l, s); at != 3 {
					t.Errorf("%q starts at column %d, want 3: %q", s, at, l)
				}
			}
		}
		if strings.Contains(l, "client x") && col(l, th.Glyph.Marker) != 2 {
			t.Errorf("marker at column %d, want 2: %q", col(l, th.Glyph.Marker), l)
		}
		if strings.Contains(l, "3 sessions") && Width(l)-col(l, "3 sessions")-len("3 sessions") != 3 {
			t.Errorf("right column ends %d cells from the edge, want 3: %q", Width(l)-col(l, "3 sessions")-len("3 sessions"), l)
		}
	}
}

// The selection runs from edge to edge, the card's edge cells, padding and
// marker cell included, and the typed line sits on the Field band.
func TestPick_SelectionAndField(t *testing.T) {
	withProfile(t, termenv.TrueColor)
	th := plainTheme()
	rows := []PickRow{{Left: []theme.Part{{Text: "✓ "}, {Text: "client x"}}, Right: []theme.Part{{Text: "3 sessions"}}}}
	box := Pick(th, "Labels", "lead", th.Field.Render("> cli"), rows, 0, theme.Part{}, nil, 200)
	sel, surface, field := bgCode(t, th.Selected), bgCode(t, th.Surface), bgCode(t, th.Field)
	for _, l := range strings.Split(box, "\n") {
		switch {
		case strings.Contains(visible(l), "client x"):
			if strings.Contains(l, surface) {
				t.Errorf("selected row has Surface cells: %q", l)
			}
			if !strings.HasPrefix(visible(l), "  "+th.Glyph.Marker) || !strings.Contains(l[:strings.Index(l, "\x1b[0m")], sel) {
				t.Errorf("the edge cell before the marker is not selected: %q", l)
			}
		case strings.Contains(visible(l), "> cli"):
			fill := l[strings.Index(l, "cli"):]
			if !strings.Contains(fill, field+"m"+strings.Repeat(" ", 10)) {
				t.Errorf("the typed line's band does not run on: %q", l)
			}
		}
	}
}

// bgCode is the escape code fragment of a style's background.
func bgCode(t *testing.T, s lipgloss.Style) string {
	t.Helper()
	r := s.Render(" ")
	i := strings.Index(r, "48;")
	if i < 0 {
		t.Fatalf("style has no background: %q", r)
	}
	return r[i : strings.IndexByte(r[i:], 'm')+i]
}
