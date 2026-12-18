package ui

import (
	"github.com/charmbracelet/bubbles/key"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

// PickRow is one row of a Pick box: Left at the start, Right at the end.
type PickRow struct {
	Left, Right []theme.Part
}

// Pick is a box to pick from rows that a typed line filters: title, the line
// (already drawn, as a text input draws itself), the rows, a note such as a
// question or an error, then key hints. It is up to 64 cells wide, room for a
// 40 character label and its count; the last part of a row's Left is cut to
// fit, never the rest.
func Pick(t theme.Theme, title, line string, rows []PickRow, selected int, note theme.Part, keys []key.Binding, bodyWidth int) string {
	return frame(t, title, keys, pickWidth(bodyWidth), func(b *box) {
		b.row(line)
		b.row("")
		for i, r := range rows {
			b.row(SurfaceRow(t, fitLeft(t, r, b.inner-3), r.Right, b.inner, i == selected))
		}
		if note.Text != "" {
			if len(rows) > 0 {
				b.row("")
			}
			b.text(note.Style, note.Text)
		}
	})
}

// PickLine is how many cells the typed line of a Pick box gets over an area
// bodyWidth wide. A text input pads itself, so set its width from this.
func PickLine(bodyWidth int) int { return pickWidth(bodyWidth) - 4 }

func pickWidth(bodyWidth int) int { return dialogWidth(bodyWidth, 64) }

// fitLeft cuts the last part of r.Left so Left, a space and Right fit in width.
func fitLeft(t theme.Theme, r PickRow, width int) []theme.Part {
	if len(r.Left) == 0 {
		return nil
	}
	used := 1
	for _, p := range r.Right {
		used += Width(p.Text)
	}
	left := append([]theme.Part(nil), r.Left...)
	last := len(left) - 1
	for _, p := range left[:last] {
		used += Width(p.Text)
	}
	left[last].Text = Fit(left[last].Text, max(width-used, 1), t.Glyph.Ellipsis)
	return left
}
