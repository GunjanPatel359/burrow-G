// Package labelpicker is the popup l opens on a session (spec 0007): every
// label, filtered by what is typed, to add to the session or take off it, or
// to make. While open it takes every key; typing always goes to its line, so
// only the arrows move. Labels are deleted from the agents pane.
package labelpicker

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/label"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

// Label is a label and how many listed sessions have it.
type Label struct {
	Name  string
	Count int
}

// ToggleMsg adds the label to the session, or takes it off if it has it. A
// name no label has is made first. The popup stays open.
type ToggleMsg struct{ Name string }

// ClosedMsg is sent when the popup closes.
type ClosedMsg struct{}

// maxRows is how many labels show at once; more scroll.
const maxRows = 8

var keys = struct {
	Up, Down, Toggle, Create, Close key.Binding
}{
	Up:     key.NewBinding(key.WithKeys("up")),
	Down:   key.NewBinding(key.WithKeys("down")),
	Toggle: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "add/remove")),
	Create: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "create")),
	Close:  key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close")),
}

var move = key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("up/down", "move"))

// row is one line under the input: a label, or the offer to make one.
type row struct {
	Label
	has    bool
	create bool
}

type Model struct {
	theme  theme.Theme
	input  textinput.Model
	lead   string // which session, under the title
	all    []Label
	has    []string // the session's labels
	rows   []row    // what the line leaves of all
	cursor int
	top    int    // first row shown
	err    error  // why the typed name can't be a label
	want   string // the label the cursor goes to when SetLabels brings it
	opened bool
	w, h   int // the screen
}

func New(t theme.Theme) Model {
	in := textinput.New()
	in.Prompt = "> "
	in.Placeholder = "search or name a new label"
	in.CharLimit = label.Max
	m := Model{input: in}
	m.SetTheme(t)
	return m
}

func (m *Model) SetTheme(t theme.Theme) {
	m.theme = t
	// On the line's inset band; unset, the input would draw in the terminal's colors.
	m.input.PromptStyle = t.Accent.Inherit(t.Field)
	m.input.TextStyle = t.Text.Inherit(t.Field)
	m.input.PlaceholderStyle = t.Muted.Inherit(t.Field)
	m.input.Cursor.Style = t.Accent.Inherit(t.Field)
	m.input.Cursor.TextStyle = t.Text.Inherit(t.Field)
}

// SetSize is the screen's size: the popup sits over it, and shows fewer rows
// when it is short.
func (m *Model) SetSize(w, h int) {
	m.w, m.h = w, h
	// The prompt and the cursor take the rest of the line.
	m.input.Width = max(ui.PickLine(w)-ui.Width(m.input.Prompt)-1, 1)
}

// Open shows every label, ✓ on the ones the session has. lead says which
// session, under the title.
func (m *Model) Open(lead string, all []Label, has []string) {
	m.lead = strings.Join(strings.Fields(lead), " ")
	m.opened, m.err, m.want = true, nil, ""
	m.input.SetValue("")
	m.input.Focus()
	m.all, m.has = all, has
	m.filter()
}

// SetLabels brings the labels back after a change. The cursor stays on its
// label, or goes to the one just added.
func (m *Model) SetLabels(all []Label, has []string) {
	on := m.want
	if on == "" && m.cursor < len(m.rows) && !m.rows[m.cursor].create {
		on = m.rows[m.cursor].Name
	}
	m.all, m.has, m.want = all, has, ""
	m.filter()
	for i, r := range m.rows {
		if !r.create && sameName(r.Name, on) {
			m.cursor = i
		}
	}
	m.scroll()
}

func (m Model) Opened() bool { return m.opened }

func (m Model) Update(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Close):
		if m.input.Value() != "" {
			m.input.SetValue("")
			m.err = nil
			m.filter()
			return m, nil
		}
		m.opened = false
		m.input.Blur()
		return m, func() tea.Msg { return ClosedMsg{} }
	case key.Matches(msg, keys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(msg, keys.Down):
		m.cursor = max(min(m.cursor+1, len(m.rows)-1), 0)
	case key.Matches(msg, keys.Toggle):
		return m.toggle()
	default:
		before := m.input.Value()
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		if m.input.Value() != before {
			m.err = nil
			m.filter()
		}
		return m, cmd
	}
	m.scroll()
	return m, nil
}

// toggle sends the row under the cursor; a new name is checked first, and the
// line cleared so the whole list shows it added.
func (m Model) toggle() (Model, tea.Cmd) {
	// A label being made leaves the rows stale until SetLabels: its create row
	// stays under the emptied line. Filtering now would put the cursor on the
	// first label, and a quick second enter would change that one instead.
	if m.cursor >= len(m.rows) || m.want != "" {
		return m, nil
	}
	r := m.rows[m.cursor]
	if r.create {
		name, err := label.Name(m.input.Value())
		if err != nil {
			m.err = err
			return m, nil
		}
		m.input.SetValue("")
		m.want = name
	}
	return m, func() tea.Msg { return ToggleMsg{Name: r.Name} }
}

// filter keeps the labels whose name holds the typed text, in any case. A
// name no label has comes last, as the row that makes it: typing part of a
// name searches, and enter takes the first match. The cursor goes to the
// label the line names, or the first row.
func (m *Model) filter() {
	shown := strings.Join(strings.Fields(m.input.Value()), " ")
	name, err := label.Name(shown)
	if errors.Is(err, label.ErrNoName) { // nothing visible typed: no row to make it
		name, err = "", nil
	}
	typed := strings.ToLower(shown) // a bad name still filters: nothing matches it
	m.rows = m.rows[:0]
	m.cursor, m.top = 0, 0
	exact := -1
	for _, l := range m.all {
		if !strings.Contains(strings.ToLower(l.Name), typed) {
			continue
		}
		if name != "" && sameName(l.Name, name) {
			exact = len(m.rows)
		}
		m.rows = append(m.rows, row{Label: l, has: slices.Contains(m.has, l.Name)})
	}
	switch {
	case exact >= 0:
		m.cursor = exact
	case name != "" || err != nil:
		m.rows = append(m.rows, row{Label: Label{Name: shown}, create: true})
	}
	m.scroll()
}

// scroll keeps the cursor's row among the maxRows shown.
func (m *Model) scroll() {
	m.top = min(m.top, m.cursor)
	if m.cursor >= m.top+maxRows {
		m.top = m.cursor - maxRows + 1
	}
}

// View is the popup, to draw over the screen.
func (m Model) View() string {
	t := m.theme
	// 11 lines go around the rows (edges, title, lead, line, note, hints and
	// the blanks between); two keep the status bar in view and two more leave
	// room for the margin.
	shown := max(1, min(maxRows, m.h-15))
	top := m.top
	if m.cursor >= top+shown {
		top = m.cursor - shown + 1
	}
	end := min(top+shown, len(m.rows))
	rows := make([]ui.PickRow, 0, end-top)
	for _, r := range m.rows[top:end] {
		rows = append(rows, m.drawRow(r))
	}

	hints := []key.Binding{move, keys.Toggle, keys.Close}
	switch {
	case len(m.rows) == 0:
		hints = []key.Binding{keys.Close}
	case m.rows[m.cursor].create:
		hints = []key.Binding{move, keys.Create, keys.Close}
	}
	var note theme.Part
	switch {
	case m.err != nil:
		note = theme.Part{Text: m.err.Error(), Style: t.Error}
	case len(m.all) == 0 && len(m.rows) == 0:
		note = theme.Part{Text: "no labels yet: type a name to make one", Style: t.Muted}
	}
	lead := ui.Fit(m.lead, ui.PickLine(m.w), t.Glyph.Ellipsis) // one line: shown counts on it
	// The input pads its placeholder with spaces in no color, which would
	// show the terminal's background through the band; the box pads instead.
	line := strings.TrimRight(m.input.View(), " ")
	return ui.Pick(t, "Labels", lead, line, rows, m.cursor-top, note, hints, m.w)
}

func (m Model) drawRow(r row) ui.PickRow {
	t := m.theme
	if r.create {
		return ui.PickRow{Left: []theme.Part{{Text: "+ ", Style: t.Accent}, {Text: fmt.Sprintf("create %q", r.Name)}}}
	}
	mark := theme.Part{Text: "  "}
	if r.has {
		mark = theme.Part{Text: t.Glyph.Check + " ", Style: t.Accent}
	}
	count := "unused"
	switch {
	case r.Count == 1:
		count = "1 session"
	case r.Count > 1:
		count = fmt.Sprintf("%d sessions", r.Count)
	}
	return ui.PickRow{Left: []theme.Part{mark, {Text: r.Name}}, Right: []theme.Part{{Text: count, Style: t.Muted}}}
}

// sameName compares names as the index does (COLLATE NOCASE): ASCII letters
// in any case, every other character as it is. strings.EqualFold folds more,
// and would hide the row that makes "Éte" next to "éte".
func sameName(a, b string) bool { return asciiLower(a) == asciiLower(b) }

func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}
