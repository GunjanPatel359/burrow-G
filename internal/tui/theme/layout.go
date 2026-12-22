package theme

// Layout sizes, in cells.
const (
	Gutter        = 1  // left padding of every row and header
	AgentsWidth   = 20 // agents pane
	DetailsHeight = 5  // details box lines
	LabelWidth    = 8  // details label column
	RowLabels     = 3  // labels shown on a session's row, at most
	RowLabelMax   = 16 // a longer label is cut there
	RowLabelMin   = 4  // a label cut shorter says nothing, so it is left out
	RowLabelsFrom = 48 // sessions pane narrower than this: no labels on rows
	NarrowWidth   = 60 // below: one pane at a time
	ShortHeight   = 13 // below: details box hidden
	MinWidth      = 40 // below MinWidth × MinHeight: only the "too small" note
	MinHeight     = 8
)
