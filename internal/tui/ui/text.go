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
	head, _ := cut(s, room)
	return head + tail
}

// cut splits s after the most whole characters that fit in width columns.
func cut(s string, width int) (head, rest string) {
	used, i := 0, 0
	for i < len(s) {
		c, cw := cluster(s[i:])
		if used+cw > width {
			break
		}
		used += cw
		i += len(c)
	}
	return s[:i], s[i:]
}

// Clip cuts a drawn line, escape codes and all, to width columns as Width
// counts them. Escape codes after the cut are kept, so styles still end. The
// frame goes through it last: lipgloss pads panes by its own, narrower count,
// which would push a line with a skin tone past the window again.
func Clip(s string, width int) string {
	var b strings.Builder
	var state byte
	used := 0
	for s != "" {
		seq, _, n, next := ansi.DecodeSequence(s, state, nil)
		state = next
		s = s[n:]
		if seq == "" || seq[0] < 0x20 || seq[0] == 0x7f { // escape code or control
			b.WriteString(seq)
			continue
		}
		if _, cw := cluster(seq); used+cw <= width {
			b.WriteString(seq)
			used += cw
		} else {
			used = width // nothing after a cut may fill the gap
		}
	}
	return b.String()
}

// skip drops the first n columns of a drawn line, as Width counts them, and
// keeps its escape codes so styles carry on. A character the edge cuts through
// leaves a space for each of its columns past n.
func skip(s string, n int) string {
	var b strings.Builder
	var state byte
	used := 0
	for s != "" {
		seq, _, k, next := ansi.DecodeSequence(s, state, nil)
		state = next
		s = s[k:]
		if seq == "" || seq[0] < 0x20 || seq[0] == 0x7f { // escape code or control
			b.WriteString(seq)
			continue
		}
		_, cw := cluster(seq)
		switch {
		case used >= n:
			b.WriteString(seq)
		case used+cw > n:
			b.WriteString(strings.Repeat(" ", used+cw-n))
		}
		used += cw
	}
	return b.String()
}

// drawn is the Width of a drawn line, escape codes left out.
func drawn(s string) int { return Width(ansi.Strip(s)) }

// perCodepoint counts like VTE: each codepoint at its own width. Ambiguous
// characters (─ │ … ·) count 1, as lipgloss counts them: go-runewidth's own
// default would follow the locale and count them 2 under ja/zh/ko, cutting
// every frame line at about half the window.
var perCodepoint = &runewidth.Condition{EastAsianWidth: false, StrictEmojiNeutral: true}

// cluster returns the first character of s and its Width.
func cluster(s string) (string, int) {
	c, w := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
	each := 0
	for _, r := range c {
		each += perCodepoint.RuneWidth(r)
	}
	return c, max(w, each)
}
