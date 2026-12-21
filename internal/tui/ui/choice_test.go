package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

func TestChoiceMarksSelected(t *testing.T) {
	th := plainTheme()
	box := visible(Choice(th, "Move session", []string{`"Fix it" · Claude Code`}, []string{"Save to file", "Continue in Codex"}, 1, nil, 80))
	lines := strings.Split(box, "\n")

	var save, codex string
	for _, l := range lines {
		r := []rune(l)
		l = string(r[1 : len(r)-1]) // inside the sides: the card's right side is ▌ too
		switch {
		case strings.Contains(l, "Save to file"):
			save = l
		case strings.Contains(l, "Continue in Codex"):
			codex = l
		}
	}
	if !strings.Contains(codex, th.Glyph.Marker) || strings.Contains(save, th.Glyph.Marker) {
		t.Errorf("only the selected row should have the marker:\n%s", box)
	}
	if !strings.Contains(box, "Move session") || !strings.Contains(box, `"Fix it" · Claude Code`) {
		t.Errorf("title or lead missing:\n%s", box)
	}
	w := ansi.StringWidth(lines[0])
	for _, l := range lines {
		if ansi.StringWidth(l) != w || w > 50 || w < 24 {
			t.Errorf("box lines must all be %d cells, between 24 and 50: %q", w, l)
		}
	}
}

// With 16 colors a choice is selected by reverse video, and nothing paints a
// background.
func TestChoice_16Colors(t *testing.T) {
	withProfile(t, theme.Color16.Profile())
	th := theme.Get(theme.Default, theme.Env{Depth: theme.Color16})
	box := Choice(th, "Move session", nil, []string{"Save to file", "Continue in Codex"}, 1, nil, 80)
	if strings.Contains(box, "48;") || strings.Contains(box, "\x1b[4") {
		t.Errorf("16 colors painted a background: %q", box)
	}
	for _, l := range strings.Split(box, "\n") {
		if strings.Contains(l, "Codex") && !strings.Contains(l, "7m") {
			t.Errorf("selected choice is not reversed: %q", l)
		}
	}
}
