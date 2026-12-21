package ui

import "strings"

// reset ends any style a cut line left open, so it can't leak into the box
// or out of it.
const reset = "\x1b[0m"

// Overlay draws box centered over the first height lines of base, each width
// cells wide, with a margin cleared around it (two cells at the sides, a line
// above and below) where there is room, so the screen's text never touches
// it. A box bigger than that is cut to fit; base never grows. Rows are
// measured and cut with Width, as the frame is (#21), so the box starts at
// the same column on a row with a wide emoji as on any other.
func Overlay(base, box string, width, height int) string {
	lines := strings.Split(base, "\n")
	height = min(height, len(lines))
	boxLines := strings.Split(box, "\n")
	boxLines = boxLines[:min(len(boxLines), height)]

	boxWidth := 0
	for _, l := range boxLines {
		boxWidth = max(boxWidth, drawn(l))
	}
	boxWidth = min(boxWidth, width)
	mx, my := min(2, max((width-boxWidth)/2, 0)), min(1, max((height-len(boxLines))/2, 0))
	clear := strings.Repeat(" ", boxWidth+2*mx)
	margin := strings.Repeat(" ", mx)
	framed := make([]string, 0, len(boxLines)+2*my)
	for range my {
		framed = append(framed, clear)
	}
	for _, b := range boxLines {
		b = Clip(b, boxWidth)
		framed = append(framed, margin+b+strings.Repeat(" ", boxWidth-drawn(b))+reset+margin)
	}
	for range my {
		framed = append(framed, clear)
	}
	boxLines, boxWidth = framed, boxWidth+2*mx
	top, left := (height-len(boxLines))/2, (width-boxWidth)/2

	for i, b := range boxLines {
		row := lines[top+i]
		if w := drawn(row); w < width {
			row += strings.Repeat(" ", width-w)
		}
		head := Clip(row, left)
		head += strings.Repeat(" ", left-drawn(head)) // a wide character cut at the edge
		b = Clip(b, boxWidth)
		b += strings.Repeat(" ", boxWidth-drawn(b))
		tail := Clip(skip(row, left+boxWidth), width-left-boxWidth)
		lines[top+i] = head + reset + b + reset + tail
	}
	return strings.Join(lines, "\n")
}
