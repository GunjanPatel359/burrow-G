package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

// Width is how many columns plain text may take in a terminal. Terminals
// disagree: some draw a character (grapheme cluster) as one glyph, others,
// like GNOME Terminal and the JetBrains terminal, give each codepoint its own
// width, so a skin tone or a Devanagari vowel sign takes columns of its own.
// Width counts each character as the wider of the two, because a row drawn
// wider than its pane breaks the screen while a narrower one only leaves a
// gap (#21).
func Width(s string) int {
	w := 0
	for s != "" {
		c, cw := cluster(s)
		w += cw
		s = s[len(c):]
	}
	return w
}

// Fit collapses whitespace and cuts s to width columns as Width counts them,
// ending a cut with tail. It cuts between characters, so an emoji keeps its
// skin tone. A tail wider than the room is left off.
func Fit(s string, width int, tail string) string {
	s = strings.Join(strings.Fields(s), " ")
	if Width(s) <= width {
		return s
	}
	room := width - Width(tail)
	if room < 0 {
		room, tail = width, ""
	}
	var b strings.Builder
	for used := 0; s != ""; {
		c, cw := cluster(s)
		if used+cw > room {
			break
		}
		b.WriteString(c)
		used += cw
		s = s[len(c):]
	}
	return b.String() + tail
}

// cluster returns the first character of s and its Width.
func cluster(s string) (string, int) {
	c, w := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
	each := 0
	for _, r := range c {
		each += runewidth.RuneWidth(r)
	}
	return c, max(w, each)
}
