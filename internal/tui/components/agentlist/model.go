// Package agentlist is the left pane: one row per agent with its session
// count, then one per label (spec 0007), then the Trash.
package agentlist

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/helpers"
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
}

func (a Agent) FilterValue() string { return a.Name }

// Label is a label and how many sessions have it.
type Label struct {
	Name  string
	Count int
}

func (l Label) FilterValue() string { return l.Name }

// rule is the line between agents and labels. The cursor never stays on it.
type rule struct{}

func (rule) FilterValue() string { return "" }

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
	list    list.Model // the agents, then a rule and the labels if there are any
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
	items := make([]list.Item, 0, len(m.agents)+1+len(m.labels))
	for _, a := range m.agents {
		items = append(items, a)
	}
	if len(m.labels) > 0 {
		items = append(items, rule{})
		for _, l := range m.labels {
			items = append(items, l)
		}
	}
	m.list.SetItems(items)
	m.selectRow(on)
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

// SelectAgent moves the cursor to an agent without sending a SelectedMsg.
func (m *Model) SelectAgent(name string) {
	m.onTrash = false
	m.selectRow(SelectedMsg{Name: name})
	m.redraw()
}

// rowOf names the row an item is; zero for the rule and no item.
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
			m.list.Select(max(len(m.list.Items())-1, 0)) // rows may have come since
		}
	case isKey && key.Matches(k, m.list.KeyMap.CursorDown) && m.list.Index() == len(m.list.Items())-1:
		m.onTrash = true
	default:
		m.list, cmd = m.list.Update(msg)
		if _, ok := m.list.SelectedItem().(rule); ok { // on past it, the same way
			if key.Matches(k, m.list.KeyMap.CursorUp, m.list.KeyMap.PrevPage) {
				m.list.CursorUp()
			} else {
				m.list.CursorDown()
			}
		}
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

// delegate draws one row: "Claude Code ......... 59", or the rule.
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
	switch it := item.(type) {
	case rule:
		fmt.Fprint(w, ui.Divider(d.theme, m.Width()))
		return
	case Label:
		count := fmt.Sprint(it.Count)
		name := ui.Fit(it.Name, m.Width()-len(count)-3, d.theme.Glyph.Ellipsis)
		fmt.Fprint(w, ui.Row(d.theme, theme.Plain(name), theme.Plain(count), m.Width(), selected, d.active))
		return
	}
	a := item.(Agent)
	count := fmt.Sprint(a.Count)
	name := helpers.Truncate(DisplayName(a.Name), m.Width()-len(count)-3, d.theme.Glyph.Ellipsis)
	left, right := theme.Plain(name), theme.Plain(count)
	if a.Count == 0 { // grey, so the agents in use stand out
		left, right = []theme.Part{{Text: name, Style: d.theme.Muted}}, []theme.Part{{Text: count, Style: d.theme.Muted}}
	}
	fmt.Fprint(w, ui.Row(d.theme, left, right, m.Width(), selected, d.active))
}
