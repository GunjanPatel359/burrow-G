package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

// Dialog is a framed box for a question: title, body, then key hints. bodyWidth
// is the width of the area it is shown over. The box is 24 to 50 cells wide and
// never cuts its body; long lines wrap.
func Dialog(t theme.Theme, title string, body []string, keys []key.Binding, bodyWidth int) string {
	return frame(t, title, keys, dialogWidth(bodyWidth, 50), func(b *box) {
		b.row("")
		for _, line := range body {
			b.text(t.Text, line)
		}
	})
}

// Choice is a Dialog that offers choices: lead lines, then one row per
// choice, the selected one marked and highlighted like a list row.
func Choice(t theme.Theme, title string, lead, choices []string, selected int, keys []key.Binding, bodyWidth int) string {
	return frame(t, title, keys, dialogWidth(bodyWidth, 50), func(b *box) {
		b.row("")
		for _, line := range lead {
			b.text(t.Text, line)
		}
		if len(lead) > 0 {
			b.row("")
		}
		for i, c := range choices {
			b.item([]theme.Part{{Text: c}}, nil, i == selected)
		}
	})
}

// box collects a dialog's rows between its sides.
type box struct {
	t           theme.Theme
	inner       int    // cells between the padding
	card        bool   // edges of plain Surface cells, not a line
	left, right string // the sides, drawn
	rows        []string
}

// pad is the cells between a side and the text, on each side.
const pad = 2

func (b *box) row(styled string) {
	fill := b.t.Surface
	rest := strings.Repeat(" ", max(b.inner-Width(ansi.Strip(styled)), 0)+pad)
	b.rows = append(b.rows, b.left+fill.Render(strings.Repeat(" ", pad))+styled+fill.Render(rest)+b.right)
}

// field is a typed line on the inset band, which runs on to the padding.
func (b *box) field(styled string) {
	rest := b.t.Field.Render(strings.Repeat(" ", max(b.inner-Width(ansi.Strip(styled)), 0)))
	b.row(styled + rest)
}

// item is a row to pick, drawn from edge to edge: when selected, the
// highlight also covers the padding (and a card's edge cells), and the marker
// sits in the cell before the text, so the text starts where the title does.
func (b *box) item(left, right []theme.Part, selected bool) {
	lead, base, mark := b.t.Surface, b.t.Surface.Inherit(b.t.Text), " "
	if selected {
		lead, base, mark = b.t.Surface.Background(b.t.Selected.GetBackground()), b.t.Selected, b.t.Glyph.Marker
	}
	l, r := b.left, b.right
	if b.card {
		l, r = lead.Render(" "), base.Render(" ")
	}
	row := lead.Render(strings.Repeat(" ", pad-1)) + b.t.Marker.Inherit(lead).Render(mark) +
		line(base, left, right, b.inner+2) + base.Render(strings.Repeat(" ", pad))
	b.rows = append(b.rows, l+row+r)
}

// text wraps plain text first, so a color never spans a line break. ansi.Wrap
// counts like lipgloss, so a line it leaves too wide by Width (a skin tone, a
// Devanagari vowel sign) is split again rather than cut (#21).
func (b *box) text(style lipgloss.Style, s string) {
	for l := range strings.SplitSeq(ansi.Wrap(s, b.inner, ""), "\n") {
		for {
			head, rest := cut(l, b.inner)
			if head == "" && rest != "" { // one character wider than the box
				c, _ := cluster(rest)
				head, rest = c, rest[len(c):]
			}
			b.row(style.Inherit(b.t.Surface).Render(head))
			if rest == "" {
				break
			}
			l = rest
		}
	}
}

// dialogWidth is a box's width over an area bodyWidth wide: at least 24, at
// most widest, and 4 less than the area.
func dialogWidth(bodyWidth, widest int) int { return max(24, min(widest, bodyWidth-4)) }

// frame draws the dialog, width cells wide: title, the rows body adds, key
// hints. Over a painted window it is a card, its edge a ring of Surface cells:
// no glyph, which some terminals draw short of the cell and leave a seam. On
// an unpainted one (16 colors, no color) the Surface is plain, so it is a
// rounded line, and none of its cells carries a background.
func frame(t theme.Theme, title string, keys []key.Binding, width int, body func(*box)) string {
	b := &box{t: t, inner: width - 2 - 2*pad, card: t.Background != ""}
	var top, bottom string
	if b.card {
		top = t.Surface.Render(strings.Repeat(" ", width))
		bottom = top
		b.left, b.right = t.Surface.Render(" "), t.Surface.Render(" ")
	} else {
		c, h := t.Glyph.Corners, strings.Repeat(t.Glyph.HLine, width-2)
		top, bottom = t.Border.Render(c[0]+h+c[1]), t.Border.Render(c[2]+h+c[3])
		b.left, b.right = t.Border.Render(t.Glyph.VLine), t.Border.Render(t.Glyph.VLine)
	}

	b.text(t.Header, title)
	body(b)
	b.row("")
	for _, line := range hintLines(t.Glyph, keys, b.inner) {
		b.row(keyHints(t, t.Surface, line))
	}
	return top + "\n" + strings.Join(b.rows, "\n") + "\n" + bottom
}

// hintLines splits bindings into lines no wider than width, whole hints only.
func hintLines(g theme.GlyphSet, keys []key.Binding, width int) [][]key.Binding {
	var lines [][]key.Binding
	used := 0
	for _, b := range keys {
		w := ansi.StringWidth(HintText(g, b))
		if len(lines) == 0 || used+3+w > width {
			lines = append(lines, nil)
			used = -3 // no separator before the first hint
		}
		lines[len(lines)-1] = append(lines[len(lines)-1], b)
		used += 3 + w
	}
	return lines
}
