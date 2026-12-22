// Package agentlist is the left pane: one row per agent with its session
// count, then a rule, a Labels heading and one per label (spec 0007), then the
// Trash.
package agentlist

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

// SelectedMsg is sent when the cursor moves to another agent, label, or to
// Trash. Label tells a label called "claude" or "trash" from the real one.
type SelectedMsg struct {
	Name  string
	Label bool
}

// Trash is the name Selected and SelectedMsg carry for the Trash row under
// the agents (spec 0006).
const Trash = "trash"

type Agent struct {
	Name  string
	Count int
	Warn  bool // the last refresh failed, so the list may be stale
}

func (a Agent) FilterValue() string { return a.Name }

// Label is a label and how many sessions have it.
type Label struct {
	Name  string
	Count int
}

func (l Label) FilterValue() string { return l.Name }

// NewLabelKey makes a label. The app handles it; the pane shows it under the
// heading while there are no labels.
var NewLabelKey = key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new label"))

// rule is the line between the agents and the labels, heading the Labels
// title under it, and hint the line under that while there are no labels. The
// cursor never stays on any of them.
type (
	rule    struct{}
	heading struct{}
	hint    struct{}
)

func (rule) FilterValue() string    { return "" }
func (heading) FilterValue() string { return "" }
func (hint) FilterValue() string    { return "" }

var displayNames = map[string]string{
	"claude":      "Claude Code",
	"qoder":       "Qoder",
	"opencode":    "OpenCode",
	"copilot":     "Copilot CLI",
	"codex":       "Codex",
	"freebuff":    "Freebuff", // Codebuff chats too; the full name doesn't fit the pane
	"antigravity": "Antigravity",
}

func DisplayName(agent string) string {
	if name := displayNames[agent]; name != "" {
		return name
	}
	return agent
}

type Model struct {
	list    list.Model // the agents, the rule and heading, then the labels or the hint
	agents  []Agent
	labels  []Label
	theme   theme.Theme
	focused bool
	onTrash bool // the cursor is on the Trash row, past the list
	trash   int  // sessions in the trash
	width   int
}

func New(t theme.Theme) Model {
	l := list.New(nil, delegate{theme: t}, 0, 0)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetShowFilter(false)
	l.SetFilteringEnabled(false)
	l.SetShowPagination(false)
	l.DisableQuitKeybindings()
	// Pages turn only with pgdown and pgup, as in the sessions list: the
	// list's other page keys (→ ← l h, letters like d) are the app's or stay
	// free for commands.
	l.KeyMap.NextPage = key.NewBinding(key.WithKeys("pgdown"))
	l.KeyMap.PrevPage = key.NewBinding(key.WithKeys("pgup"))
	return Model{list: l, theme: t}
}

func (m *Model) SetAgents(agents []Agent) {
	m.agents = agents
	m.rebuild()
}

// SetLabels sets the label rows. The cursor stays on its row, by name.
func (m *Model) SetLabels(labels []Label) {
	m.labels = labels
	m.rebuild()
}

func (m *Model) rebuild() {
	on := rowOf(m.list.SelectedItem())
	items := make([]list.Item, 0, len(m.agents)+3+len(m.labels))
	for _, a := range m.agents {
		items = append(items, a)
	}
	items = append(items, rule{}, heading{})
	for _, l := range m.labels {
		items = append(items, l)
	}
	if len(m.labels) == 0 {
		items = append(items, hint{})
	}
	m.list.SetItems(items)
	m.selectRow(on)
	m.land(false)
}

// selectRow moves the list's cursor to a row, if it is there.
func (m *Model) selectRow(row SelectedMsg) {
	for i, it := range m.list.Items() {
		if row.Name != "" && rowOf(it) == row {
			m.list.Select(i)
			return
		}
	}
}

// land moves the cursor off the rule, the heading and the hint: on the way it
// went, or back if there is no row that way.
func (m *Model) land(back bool) {
	items := m.list.Items()
	step := 1
	if back {
		step = -1
	}
	for _, dir := range []int{step, -step} {
		for i := m.list.Index(); i >= 0 && i < len(items); i += dir {
			if rowOf(items[i]) != (SelectedMsg{}) {
				m.list.Select(i)
				return
			}
		}
	}
}

// lastRow is the index of the last row the cursor can be on.
func (m Model) lastRow() int {
	items := m.list.Items()
	for i := len(items) - 1; i >= 0; i-- {
		if rowOf(items[i]) != (SelectedMsg{}) {
			return i
		}
	}
	return 0
}

// SelectAgent moves the cursor to an agent without sending a SelectedMsg.
func (m *Model) SelectAgent(name string) {
	m.onTrash = false
	m.selectRow(SelectedMsg{Name: name})
	m.redraw()
}

// rowOf names the row an item is; zero for the rule, the heading, the hint and
// no item.
func rowOf(it list.Item) SelectedMsg {
	switch it := it.(type) {
	case Agent:
		return SelectedMsg{Name: it.Name}
	case Label:
		return SelectedMsg{Name: it.Name, Label: true}
	}
	return SelectedMsg{}
}

func (m *Model) SetTrash(count int) { m.trash = count }

// SetSize leaves two lines under the list: a rule and the Trash row.
func (m *Model) SetSize(w, h int) {
	m.width = w
	m.list.SetSize(w, max(h-2, 1))
}

func (m *Model) SetFocused(focused bool) {
	m.focused = focused
	m.redraw()
}

func (m *Model) SetTheme(t theme.Theme) {
	m.theme = t
	m.redraw()
}

func (m *Model) redraw() {
	m.list.SetDelegate(delegate{theme: m.theme, active: m.focused, onTrash: m.onTrash})
}

// Selected is the name of the agent or label under the cursor, or Trash.
func (m Model) Selected() string { return m.current().Name }

func (m Model) current() SelectedMsg {
	if m.onTrash {
		return SelectedMsg{Name: Trash}
	}
	return rowOf(m.list.SelectedItem())
}

// Update moves the cursor. Down from the last row goes onto Trash; on Trash
// only up does anything, back to the last row.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	before := m.current()
	var cmd tea.Cmd
	k, isKey := msg.(tea.KeyMsg)
	switch {
	case isKey && m.onTrash:
		if key.Matches(k, m.list.KeyMap.CursorUp) {
			m.onTrash = false
			m.list.Select(m.lastRow()) // rows may have come since
		}
	case isKey && key.Matches(k, m.list.KeyMap.CursorDown) && m.list.Index() >= m.lastRow():
		m.onTrash = true
	default:
		m.list, cmd = m.list.Update(msg)
		m.land(key.Matches(k, m.list.KeyMap.CursorUp, m.list.KeyMap.PrevPage))
	}
	m.redraw()

	if now := m.current(); now != before {
		selected := func() tea.Msg { return now }
		return m, tea.Batch(cmd, selected)
	}
	return m, cmd
}

func (m Model) View() string {
	trash := ui.Row(m.theme, theme.Plain("Trash"), theme.Plain(fmt.Sprint(m.trash)), m.width, m.onTrash, m.focused)
	return m.list.View() + "\n" + ui.Divider(m.theme, m.width) + "\n" + trash
}

// delegate draws one row: "Claude Code ......... 59", the rule, the heading or
// the hint.
type delegate struct {
	theme   theme.Theme
	active  bool
	onTrash bool // the cursor is on Trash, so no list row is selected
}

func (delegate) Height() int                         { return 1 }
func (delegate) Spacing() int                        { return 0 }
func (delegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (d delegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	selected := index == m.Index() && !d.onTrash
	var name string
	var count int
	var warn string // the agent's last refresh failed, so its list may be stale
	switch it := item.(type) {
	case rule:
		fmt.Fprint(w, ui.Divider(d.theme, m.Width()))
		return
	case heading:
		fmt.Fprint(w, ui.PaneHeader(d.theme, "Labels", d.active)) // like the Agents heading
		return
	case hint:
		fmt.Fprint(w, strings.Repeat(" ", theme.Gutter)+ui.KeyHints(d.theme, NewLabelKey))
		return
	case Label:
		name, count = it.Name, it.Count
	case Agent:
		name, count = DisplayName(it.Name), it.Count
		if it.Warn {
			warn = d.theme.Glyph.Warn + " " // beside the count, so names stay lined up
		}
	}
	n := fmt.Sprint(count)
	name = ui.Fit(name, m.Width()-len(n)-3-ui.Width(warn), d.theme.Glyph.Ellipsis)
	left, right := theme.Plain(name), theme.Plain(n)
	if count == 0 { // grey, so the ones in use stand out
		left, right = []theme.Part{{Text: name, Style: d.theme.Muted}}, []theme.Part{{Text: n, Style: d.theme.Muted}}
	}
	if warn != "" {
		right = append([]theme.Part{{Text: warn, Style: d.theme.Error}}, right...)
	}
	fmt.Fprint(w, ui.Row(d.theme, left, right, m.Width(), selected, d.active))
}
