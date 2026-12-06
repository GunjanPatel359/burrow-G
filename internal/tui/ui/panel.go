package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

// Panel boxes lines in a heavy frame with the title set into its top edge,
// filling each line to the frame. The focused panel's frame takes the accent.
// The result is width cells wide and two rows taller than lines.
func Panel(t theme.Theme, title string, lines []string, width int, active bool) []string {
	b := t.Glyph.Box
	frame, head := t.Border, t.Muted
	if active {
		frame, head = t.Accent, t.Accent.Bold(true)
	}
	name := " " + title + " "
	rest := max(width-3-lipgloss.Width(name), 0)
	out := []string{frame.Render(b[0]+b[4]) + head.Render(name) + frame.Render(strings.Repeat(b[4], rest)+b[1])}
	side := frame.Render(b[5])
	for _, l := range lines {
		out = append(out, side+l+strings.Repeat(" ", max(width-2-lipgloss.Width(l), 0))+side)
	}
	return append(out, frame.Render(b[2]+strings.Repeat(b[4], max(width-2, 0))+b[3]))
}
