// Package details is the box under the sessions list describing the selected session.
package details

import (
	"strings"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/helpers"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

type Model struct {
	theme   theme.Theme
	width   int
	session *session.Session
	resume  []string
	labels  []string
	deleted time.Time // set for a session in the trash
	expires time.Time
}

func New(t theme.Theme) Model { return Model{theme: t, width: 80} }

func (m *Model) SetWidth(w int)         { m.width = w }
func (m *Model) SetTheme(t theme.Theme) { m.theme = t }

func (m *Model) Show(s session.Session, resume, labels []string) {
	*m = Model{theme: m.theme, width: m.width, session: &s, resume: resume, labels: labels}
}

// ShowTrashed describes a session in the trash: when it was deleted and
// when it goes for good, instead of how to resume it.
func (m *Model) ShowTrashed(s session.Session, deleted, expires time.Time) {
	*m = Model{theme: m.theme, width: m.width, session: &s, deleted: deleted, expires: expires}
}

func (m *Model) Clear() {
	*m = Model{theme: m.theme, width: m.width}
}

func (m Model) View() string {
	if m.session == nil {
		return m.theme.Muted.Render(strings.Repeat(" ", theme.Gutter)+"no sessions") + strings.Repeat("\n", theme.DetailsHeight-1)
	}
	s := m.session
	t := m.theme // values take Text too: the theme sets no default foreground
	pad := strings.Repeat(" ", theme.Gutter+1)
	fit := func(v string) string {
		return ui.Fit(v, m.width-theme.Gutter-2-theme.LabelWidth, t.Glyph.Ellipsis)
	}

	when := func(at time.Time, rel string) string {
		return t.Text.Render(rel) + t.Muted.Render(" "+t.Glyph.Sep+" "+at.Format("2006-01-02 15:04"))
	}
	if !m.deleted.IsZero() {
		now := time.Now()
		return strings.Join([]string{
			pad + t.Label.Render("agent") + t.Text.Render(fit(s.Agent)),
			pad + t.Label.Render("folder") + t.Folder.Render(fit(s.Dir)),
			pad + t.Label.Render("deleted") + when(m.deleted, helpers.TimeAgo(m.deleted, now)),
			pad + t.Label.Render("expires") + when(m.expires, helpers.TimeUntil(m.expires, now)),
			"", // as tall as a listed session's
		}, "\n")
	}
	labels := "" // none: the line stays empty, so the box keeps its height
	if len(m.labels) > 0 {
		labels = pad + t.Label.Render("labels") + t.Text.Render(fit(strings.Join(m.labels, ", ")))
	}
	lines := []string{
		pad + t.Label.Render("id") + t.Text.Render(fit(s.ID)),
		pad + t.Label.Render("folder") + t.Folder.Render(fit(s.Dir)),
		pad + t.Label.Render("resume") + t.Text.Render(fit(strings.Join(m.resume, " "))),
		pad + t.Label.Render("used") + t.Text.Render(helpers.TimeAgo(s.LastUsed, time.Now())) +
			t.Muted.Render(" "+t.Glyph.Sep+" "+s.LastUsed.Format("2006-01-02 15:04")),
		labels,
	}
	return strings.Join(lines, "\n")
}
