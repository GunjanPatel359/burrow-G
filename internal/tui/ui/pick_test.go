package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/x/ansi"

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
	if lines[1] == "" || !strings.Contains(visible(lines[1]), "Labels") || !strings.Contains(visible(lines[2]), `"Fix login" · Claude Code`) {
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
