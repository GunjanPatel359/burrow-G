// Package agentlist is the left pane: one row per agent with its session count.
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

// SelectedMsg is sent when the cursor moves to another agent, or to Trash.
type SelectedMsg struct{ Name string }

// Trash is the name Selected and SelectedMsg carry for the Trash row under
// the agents (spec 0006).
const Trash = "trash"

type Agent struct {
	Name  string
	Count int
	Warn  bool // the last refresh failed, so the list may be stale
}

func (a Agent) FilterValue() string { return a.Name }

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
	list    list.Model
	theme   theme.Theme
	focused bool
	onTrash bool // the cursor is on the Trash row, past the agents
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
	items := make([]list.Item, len(agents))
	for i, a := range agents {
		items[i] = a
	}
	m.list.SetItems(items)
}

func (m *Model) SetTrash(count int) { m.trash = count }

// SetSize leaves two lines under the agents: a rule and the Trash row.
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

// Selected is the name of the agent under the cursor, or Trash.
func (m Model) Selected() string {
	if m.onTrash {
		return Trash
	}
	if a, ok := m.list.SelectedItem().(Agent); ok {
		return a.Name
	}
	return ""
}

// Update moves the cursor. Down from the last agent goes onto Trash; on
// Trash only up does anything, back to the last agent.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	before := m.Selected()
	var cmd tea.Cmd
	k, isKey := msg.(tea.KeyMsg)
	switch {
	case isKey && m.onTrash:
		if key.Matches(k, m.list.KeyMap.CursorUp) {
			m.onTrash = false
		}
	case isKey && key.Matches(k, m.list.KeyMap.CursorDown) && m.list.Index() == len(m.list.Items())-1:
		m.onTrash = true
	default:
		m.list, cmd = m.list.Update(msg)
	}
	m.redraw()

	if now := m.Selected(); now != before {
		selected := func() tea.Msg { return SelectedMsg{Name: now} }
		return m, tea.Batch(cmd, selected)
	}
	return m, cmd
}

func (m Model) View() string {
	trash := ui.Row(m.theme, theme.Plain("Trash"), theme.Plain(fmt.Sprint(m.trash)), m.width, m.onTrash, m.focused)
	return m.list.View() + "\n" + ui.Divider(m.theme, m.width) + "\n" + trash
}

// delegate draws one row: "Claude Code ......... 59".
type delegate struct {
	theme   theme.Theme
	active  bool
	onTrash bool // the cursor is on Trash, so no agent row is selected
}

func (delegate) Height() int                         { return 1 }
func (delegate) Spacing() int                        { return 0 }
func (delegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (d delegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	a := item.(Agent)
	count := fmt.Sprint(a.Count)
	warn := ""
	if a.Warn {
		warn = d.theme.Glyph.Warn + " "
	}
	name := helpers.Truncate(DisplayName(a.Name), m.Width()-len(count)-3-len(warn), d.theme.Glyph.Ellipsis)
	left, right := theme.Plain(name), theme.Plain(count)
	if a.Count == 0 { // grey, so the agents in use stand out
		left, right = []theme.Part{{Text: name, Style: d.theme.Muted}}, []theme.Part{{Text: count, Style: d.theme.Muted}}
	}
	if a.Warn {
		left = append([]theme.Part{{Text: warn, Style: d.theme.Error}}, left...)
	}
	fmt.Fprint(w, ui.Row(d.theme, left, right, m.Width(), index == m.Index() && !d.onTrash, d.active))
}
