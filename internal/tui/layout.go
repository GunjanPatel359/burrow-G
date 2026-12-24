package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/GunjanPatel359/burrow-G/internal/tui/components/agentlist"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

// Screen layout:
//
//	Agents │ Claude Code · 59
//	list   │ sessions list
//	       │ ┏━ session ━━┓
//	       │ ┃ details    ┃
//	       │ ┗━━━━━━━━━━━━┛
//	─────────────────────────
//	status line
//
// Below NarrowWidth only the focused pane shows, at full width; below
// ShortHeight the details box is hidden; below MinWidth × MinHeight only a
// note to make the window bigger shows.
func (m model) bodyHeight() int { return max(m.height-2, 1) }
func (m model) narrow() bool    { return m.width < theme.NarrowWidth }
func (m model) short() bool     { return m.height < theme.ShortHeight }
func (m model) tooSmall() bool  { return m.width < theme.MinWidth || m.height < theme.MinHeight }

func (m model) leftWidth() int {
	if m.narrow() {
		return m.width
	}
	return theme.AgentsWidth
}

func (m model) rightWidth() int {
	if m.narrow() {
		return m.width
	}
	return max(m.width-theme.AgentsWidth-1, 20)
}

func (m model) listHeight() int {
	if m.short() {
		return max(m.bodyHeight()-1, 1)
	}
	return max(m.bodyHeight()-3-theme.DetailsHeight, 1) // header, details and the two rows of its frame
}

func (m *model) resize() {
	m.agents.SetSize(m.leftWidth(), m.bodyHeight()-1)
	m.sessions.SetSize(m.rightWidth(), m.listHeight())
	m.details.SetWidth(m.rightWidth() - 3) // inside the frame and the gap before it
	m.bar.SetWidth(m.width)
	m.labeling.SetSize(m.width, m.height)
	m.status.SetWidth(m.width)
	m.helpTop = min(m.helpTop, max(len(m.help)-m.bodyHeight(), 0))
}

func (m model) View() string {
	t := m.theme
	if m.tooSmall() {
		need := fmt.Sprintf("needs %d%s%d", theme.MinWidth, t.Glyph.Times, theme.MinHeight)
		return ui.EmptyState(t, "make the window bigger", need, m.width, m.height)
	}
	h := m.bodyHeight()

	var body string
	switch {
	case m.narrow() && m.focus == agentPane && m.help == nil:
		body = m.leftView()
	case m.narrow():
		body = m.rightView()
	default:
		body = lipgloss.JoinHorizontal(lipgloss.Top, m.leftView(), ui.VRule(t, h), m.rightView())
	}
	rows := strings.Split(body, "\n")
	rows = rows[:min(len(rows), h)]
	if m.picker.Opened() {
		rows = strings.Split(ui.Overlay(strings.Join(rows, "\n"), m.picker.View(m.width), m.width, len(rows)), "\n")
	}
	if m.labeling.Opened() {
		rows = strings.Split(ui.Overlay(strings.Join(rows, "\n"), m.labeling.View(), m.width, len(rows)), "\n")
	}
	if m.asking != nil {
		rows = strings.Split(ui.Overlay(strings.Join(rows, "\n"), m.questionView(), m.width, len(rows)), "\n")
	}

	bottom := m.status.View()
	if m.bar.Opened() {
		// The bar may take more than one line; the body gives them up.
		bottom = m.bar.View()
		rows = rows[:max(len(rows)-strings.Count(bottom, "\n"), 0)]
		sugg := m.bar.Rows()
		sugg = sugg[:min(len(sugg), len(rows))]
		copy(rows[len(rows)-len(sugg):], sugg)
	}
	rows = append(rows, ui.Divider(t, m.width))
	rows = append(rows, strings.Split(bottom, "\n")...)
	for i, row := range rows {
		rows[i] = ui.Clip(row, m.width) // a row wider than the window breaks the screen (#21)
	}
	return strings.Join(rows, "\n")
}

func (m model) leftView() string {
	h := m.bodyHeight()
	left := ui.PaneHeader(m.theme, "Agents", m.focus == agentPane) + "\n" + m.agents.View()
	return lipgloss.NewStyle().Width(m.leftWidth()).Height(h).MaxHeight(h).Render(left)
}

// rightView is the sessions list and details, or the help text when shown.
func (m model) rightView() string {
	h := m.bodyHeight()
	t := m.theme
	if m.help != nil {
		pad := strings.Repeat(" ", theme.Gutter)
		text := t.Text.Render(pad + strings.Join(m.help[m.helpTop:], "\n"+pad))
		text = lipgloss.NewStyle().MaxWidth(m.rightWidth()).Render(text) // cut, don't wrap
		return lipgloss.NewStyle().Width(m.rightWidth()).Height(h).MaxHeight(h).Render(text)
	}
	out := ui.PaneHeader(t, m.sessionsTitle(), m.focus == sessionPane) + "\n" + m.listView()
	if !m.short() {
		// A cell of space keeps the frame off the pane's rule.
		box := ui.Panel(t, "session", strings.Split(m.details.View(), "\n"), m.rightWidth()-1, false)
		out += "\n " + strings.Join(box, "\n ")
	}
	return out
}

// listView is the sessions list, or why it is empty.
func (m model) listView() string {
	w, h := m.rightWidth(), m.listHeight()
	t := m.theme
	switch {
	case m.inTrash && m.sessions.Len() == 0:
		return ui.EmptyState(t, "the trash is empty", "d on a session moves it here for 30 days", w, h)
	case m.label != "" && m.sessions.Len() == 0:
		return ui.EmptyState(t, "no sessions with this label", "l on a session adds it", w, h)
	case m.agent == nil:
		where := "burrow-g reads ~/.claude, ~/.qoder, ~/.codex, " + t.Glyph.Ellipsis
		return ui.EmptyState(t, "no agents found", where, w, h)
	case m.sessions.Len() == 0:
		name := agentlist.DisplayName(m.agent.Name())
		return ui.EmptyState(t, "no sessions yet", "start one in "+name+" and press r", w, h)
	}
	return lipgloss.NewStyle().Height(h).MaxHeight(h).Render(m.sessions.View())
}

func (m model) sessionsTitle() string {
	if m.inTrash {
		return fmt.Sprintf("Trash %s %d", m.theme.Glyph.Sep, m.sessions.Len())
	}
	if m.label != "" {
		name := ui.Fit(m.label, m.rightWidth()-10, m.theme.Glyph.Ellipsis) // room for the count
		return fmt.Sprintf("%s %s %d", name, m.theme.Glyph.Sep, m.sessions.Len())
	}
	if m.agent == nil {
		return "No agents"
	}
	return fmt.Sprintf("%s %s %d", agentlist.DisplayName(m.agent.Name()), m.theme.Glyph.Sep, m.sessions.Len())
}
