package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/trash"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/agentlist"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

// question is a yes/no dialog over the screen, asked before a delete. It is
// a dialog rather than a line in the status bar, where a job's message could
// replace it while y still answered it.
type question struct {
	title string
	body  []string
	yes   func(m *model) tea.Cmd
}

func (m *model) ask(q question) {
	m.help = nil // help would take the y
	m.asking = &q
	m.status.SetHelp(keys.Yes, hints.No)
}

// answer closes the question with k: only y runs it.
func (m *model) answer(k tea.KeyMsg) tea.Cmd {
	q := m.asking
	m.asking = nil
	m.setFocus(m.focus) // the pane's own hints again
	if !key.Matches(k, keys.Yes) {
		return nil
	}
	return q.yes(m)
}

func (m model) questionView() string {
	return ui.Dialog(m.theme, m.asking.title, m.asking.body, []key.Binding{keys.Yes, hints.No}, m.width)
}

// askDelete asks to move s to the trash.
func (m *model) askDelete(s session.Session) {
	days := int(trash.Keep.Hours() / 24)
	m.ask(question{
		title: "Move to the trash?",
		body: []string{m.titled(s), "",
			fmt.Sprintf("It stays in the trash for %d days;", days),
			keys.Restore.Help().Key + " puts it back."},
		yes: func(m *model) tea.Cmd {
			src, err := m.sourceOf(s)
			if err != nil {
				m.status.Error(err)
				return nil
			}
			busy := m.status.Busy("moving to the trash" + m.theme.Glyph.Ellipsis)
			return tea.Batch(busy, deleteSession(m.store, m.trash, src, s))
		},
	})
}

// askPurge asks to delete items for good: lead says which.
func (m *model) askPurge(items []db.Trashed, title, lead string) {
	m.ask(question{
		title: title,
		body:  []string{lead, "", "This can't be undone."},
		yes: func(m *model) tea.Cmd {
			busy := m.status.Busy("deleting" + m.theme.Glyph.Ellipsis)
			return tea.Batch(busy, purgeTrashed(m.store, m.trash, items))
		},
	})
}

// askDeleteLabel asks to delete a label. It counts what the label's row
// counts: listed sessions.
func (m *model) askDeleteLabel(name string) {
	l, ok, err := m.store.FindLabel(name)
	switch {
	case err != nil:
		m.status.Error(err)
		return
	case !ok: // another burrow-G deleted it since the row was drawn
		m.status.Error(fmt.Errorf("no label %q", name))
		return
	}
	m.ask(question{
		title: fmt.Sprintf("Delete label %q?", l.Name),
		body:  []string{sessions(l.Count, "has", "have") + " it.", "", "The sessions stay; only the label goes."},
		yes:   func(m *model) tea.Cmd { return deleteLabel(m.store, l.Name) },
	})
}

// titled names a session in a dialog: its title and its agent.
func (m model) titled(s session.Session) string {
	return fmt.Sprintf("%q %s %s", s.Title, m.theme.Glyph.Sep, agentlist.DisplayName(s.Agent))
}

// sessions counts n sessions before a verb: "No session has", "1 session
// has", "2 sessions have".
func sessions(n int, one, many string) string {
	switch n {
	case 0:
		return "No session " + one
	case 1:
		return "1 session " + one
	}
	return fmt.Sprintf("%d sessions %s", n, many)
}
