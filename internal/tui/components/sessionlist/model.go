// Package sessionlist is the right pane: one agent's sessions, with search.
package sessionlist

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/GunjanPatel359/burrow-G/internal/helpers"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

// searchKey is shown above the list; the list itself handles the key.
var searchKey = key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search"))

type item struct {
	s      session.Session
	home   string
	labels []string // all of them, for search
	shown  []string // the ones its row may show
}

// FilterValue is what search looks in. The title comes first: titleParts
// marks matches by their place in it.
func (i item) FilterValue() string {
	return i.s.Title + " " + helpers.ShortPath(i.s.Dir, i.home) + " " + strings.Join(i.labels, " ")
}

type Model struct {
	list    list.Model
	theme   theme.Theme
	focused bool
	home    string
	w, h    int
	right   func(session.Session) string // the right column; nil is how long ago it was used
	labels  map[string][]string          // by Session.Key
	open    string                       // the label whose list this is, or ""
}

func New(t theme.Theme, home string) Model {
	l := list.New(nil, delegate{theme: t}, 0, 0)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.SetShowFilter(false)
	l.DisableQuitKeybindings()
	// Pages turn only with pgdown and pgup. The list's defaults also used →
	// and ←, but ← is the app's way back to agents, so a page turned with →
	// couldn't be turned back; and letters like d stay free for commands.
	l.KeyMap.NextPage = key.NewBinding(key.WithKeys("pgdown"))
	l.KeyMap.PrevPage = key.NewBinding(key.WithKeys("pgup"))
	return Model{list: l, theme: t, home: home}
}

// SetLabels gives the labels, by Session.Key, of the sessions set next. Rows
// leave out open, the label whose list this is: every session there has it.
func (m *Model) SetLabels(labels map[string][]string, open string) {
	m.labels, m.open = labels, open
}

func (m *Model) SetSessions(sessions []session.Session) {
	items := make([]list.Item, len(sessions))
	for i, s := range sessions {
		it := item{s: s, home: m.home, labels: m.labels[s.Key()]}
		for _, l := range it.labels {
			if l != m.open {
				it.shown = append(it.shown, l)
			}
		}
		items[i] = it
	}
	// With a search applied, SetItems returns the new search results as a
	// command; run it now so the list never shows up empty.
	if cmd := m.list.SetItems(items); cmd != nil {
		m.list, _ = m.list.Update(cmd())
	}
	// A shorter list leaves its cursor past the end, with nothing selected.
	if last := len(m.list.VisibleItems()) - 1; m.list.Index() > last {
		m.list.Select(max(last, 0))
	}
}

func (m *Model) SetSize(w, h int) {
	m.w, m.h = w, h
	m.fit()
}

// fit sizes the list; the hint line above it takes the row bubbles' filter line uses.
func (m *Model) fit() {
	h := m.h
	if !m.Filtered() {
		h--
	}
	m.list.SetSize(m.w, max(h, 0))
}

func (m *Model) SetFocused(focused bool) {
	m.focused = focused
	m.redraw()
}

func (m *Model) SetTheme(t theme.Theme) {
	m.theme = t
	m.redraw()
}

// SetRight sets what the right column shows, e.g. the trash's expiry; nil
// goes back to how long ago a session was used.
func (m *Model) SetRight(right func(session.Session) string) {
	m.right = right
	m.redraw()
}

func (m *Model) redraw() {
	m.list.SetDelegate(delegate{theme: m.theme, active: m.focused, right: m.right})
}

func (m *Model) ResetCursor() { m.list.ResetSelected() }

// ClearSearch shows the whole list again, as esc does.
func (m *Model) ClearSearch() {
	m.list.ResetFilter()
	m.list.SetShowFilter(false)
	m.fit()
}

// Select moves the cursor to the session with this key, if it is shown.
func (m *Model) Select(key string) {
	for i, it := range m.list.VisibleItems() {
		if it.(item).s.Key() == key {
			m.list.Select(i)
			return
		}
	}
}

func (m Model) Selected() (session.Session, bool) {
	it, ok := m.list.SelectedItem().(item)
	return it.s, ok
}

func (m Model) Len() int { return len(m.list.Items()) }

// Searching is true while typing in the search box.
func (m Model) Searching() bool { return m.list.FilterState() == list.Filtering }

// Filtered is true while a search narrows the list (typing or applied).
func (m Model) Filtered() bool { return m.list.FilterState() != list.Unfiltered }

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	m.list.SetShowFilter(m.Filtered())
	m.fit()
	return m, cmd
}

func (m Model) View() string {
	if m.Filtered() && len(m.list.VisibleItems()) == 0 {
		// Keep the list's first line: the search box while typing.
		top, _, _ := strings.Cut(m.list.View(), "\n")
		msg := fmt.Sprintf("no matches for %q", m.list.FilterValue())
		return top + "\n" + ui.EmptyState(m.theme, msg, "esc clears the search", m.w, m.h-1)
	}
	if m.Filtered() {
		return m.list.View()
	}
	return strings.Repeat(" ", theme.Gutter) + ui.KeyHints(m.theme, searchKey) + "\n" + m.list.View()
}

// delegate draws one row: "✸ Title [label] ......... 2 hours ago".
type delegate struct {
	theme  theme.Theme
	active bool
	right  func(session.Session) string
}

func (delegate) Height() int                         { return 1 }
func (delegate) Spacing() int                        { return 0 }
func (delegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (d delegate) Render(w io.Writer, m list.Model, index int, li list.Item) {
	it := li.(item)
	s, t := it.s, d.theme
	star := theme.Part{Text: "  "}
	if s.Bookmarked {
		star = theme.Part{Text: t.Glyph.Star + " ", Style: t.Star}
	}
	ago := helpers.TimeAgo(s.LastUsed, time.Now())
	if d.right != nil {
		ago = d.right(s)
	}
	room := m.Width() - len(ago) - 6
	labels := ""
	if m.Width() >= theme.RowLabelsFrom {
		// A long title still leaves a third of the room to the labels.
		title, _ := collapse(s.Title)
		labels = rowLabels(it.shown, max(room-ui.Width(title), room/3), t.Glyph.Ellipsis)
	}
	title := titleParts(t, s.Title, m.MatchesForItem(index), room-ui.Width(labels))

	left := append([]theme.Part{star}, title...)
	left = append(left, theme.Part{Text: labels, Style: t.Muted})
	right := []theme.Part{{Text: ago, Style: t.Muted}}
	fmt.Fprint(w, ui.Row(t, left, right, m.Width(), index == m.Index(), d.active))
}

// rowLabels is " [bug-123] [work] +2": as many labels as fit in width, then how
// many are left. It is empty when not even one fits.
func rowLabels(labels []string, width int, ellipsis string) string {
	draw := func(n, nameWidth int) string {
		var b strings.Builder
		for _, l := range labels[:n] {
			b.WriteString(" [" + ui.Fit(l, nameWidth, ellipsis) + "]")
		}
		if rest := len(labels) - n; rest > 0 {
			fmt.Fprintf(&b, " +%d", rest)
		}
		return b.String()
	}
	for n := min(len(labels), theme.RowLabels); n > 0; n-- {
		if s := draw(n, theme.RowLabelMax); ui.Width(s) <= width {
			return s
		}
	}
	if len(labels) > 0 {
		if name := width - ui.Width(draw(1, 0)); name >= theme.RowLabelMin {
			return draw(1, name)
		}
	}
	return ""
}

// titleParts cuts the title to fit with ui.Fit, and draws the runes
// the search matched in Match. matches are byte offsets into the filter text,
// which starts with the title; offsets past it are in the folder or labels
// and dropped.
func titleParts(t theme.Theme, raw string, matches []int, width int) []theme.Part {
	collapsed, at := collapse(raw)
	title := ui.Fit(collapsed, width, t.Glyph.Ellipsis)
	shown := []rune(title)
	kept := len(shown) // runes of the title itself, before any tail
	if title != collapsed {
		if k := len(shown) - utf8.RuneCountInString(t.Glyph.Ellipsis); k >= 0 {
			kept = k
		}
	}

	hit := make([]bool, len(shown))
	for _, b := range matches {
		if b >= len(raw) {
			continue
		}
		if i := at[utf8.RuneCountInString(raw[:b])]; i >= 0 && i < kept {
			hit[i] = true
		}
	}

	// A character is drawn as one glyph, so it is matched whole: a style
	// between an emoji and its skin tone would split it.
	for i, rest := 0, title; rest != ""; {
		c, _ := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
		n := utf8.RuneCountInString(c)
		if slices.Contains(hit[i:i+n], true) {
			for k := i; k < i+n; k++ {
				hit[k] = true
			}
		}
		i, rest = i+n, rest[len(c):]
	}

	var parts []theme.Part
	for i := 0; i < len(shown); {
		j := i
		for j < len(shown) && hit[j] == hit[i] {
			j++
		}
		p := theme.Part{Text: string(shown[i:j])}
		if hit[i] {
			p.Style = t.Match
		}
		parts = append(parts, p)
		i = j
	}
	return parts
}

// collapse joins the words of s with single spaces, as ui.Fit does,
// and maps each rune of s to its place in the result (-1 for dropped spaces).
func collapse(s string) (string, []int) {
	var b strings.Builder
	at := make([]int, 0, len(s))
	n, gap := 0, false
	for _, r := range s {
		if unicode.IsSpace(r) {
			gap = n > 0
			at = append(at, -1)
			continue
		}
		if gap {
			b.WriteRune(' ')
			n, gap = n+1, false
		}
		b.WriteRune(r)
		at = append(at, n)
		n++
	}
	return b.String(), at
}
