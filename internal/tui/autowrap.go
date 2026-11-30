package tui

import (
	"io"

	"github.com/charmbracelet/x/ansi"
)

// noWrap turns the terminal's autowrap off until restore runs. Terminals
// disagree on how wide some emoji and scripts are, so a row can come out wider
// than the window even after ui.Width. With autowrap on it would spill onto the
// next line, push the frame down and leave Bubble Tea redrawing lines in the
// wrong places (#21); with it off, the overflow is only cut at the edge.
func noWrap(w io.Writer) (restore func()) {
	io.WriteString(w, ansi.ResetModeAutoWrap)
	return func() { io.WriteString(w, ansi.SetModeAutoWrap) }
}
