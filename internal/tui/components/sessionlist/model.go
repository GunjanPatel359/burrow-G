// Package sessionlist is the right pane: one agent's sessions, with search.
package sessionlist

import (
	"fmt"
	"io"
	"path/filepath"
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
	s    session.Session
	home string
}

func (i item) FilterValue() string {
	return i.s.Title + " " + helpers.ShortPath(i.s.Dir, i.home)
}

type Model struct {
	list    list.Model
	theme   theme.Theme
	focused bool
	home    string
	all     []session.Session
	only    string // show only sessions in or under this folder; "" shows all
	w, h    int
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

func (m *Model) SetSessions(sessions []session.Session) {
	m.all = sessions
	m.show()
}

// SetFolder limits the list to sessions in dir or inside it; "" clears it.
func (m *Model) SetFolder(dir string) {
	m.only = dir
	m.show()
}

// Folder is the folder the list is limited to, "" if none.
func (m Model) Folder() string { return m.only }

// inside reports whether dir is root or lies below it.
func inside(dir, root string) bool {
	rel, err := filepath.Rel(root, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (m *Model) show() {
	items := make([]list.Item, 0, len(m.all))
	for _, s := range m.all {
		if m.only == "" || (s.Dir != "" && inside(s.Dir, m.only)) {
			items = append(items, item{s: s, home: m.home})
		}
	}
	// With a search applied, SetItems returns the new search results as a
	// command; run it now so the list never shows up empty.
	if cmd := m.list.SetItems(items); cmd != nil {
		m.list, _ = m.list.Update(cmd())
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
	m.list.SetDelegate(delegate{theme: m.theme, active: m.focused})
}

func (m *Model) SetTheme(t theme.Theme) {
	m.theme = t
	m.list.SetDelegate(delegate{theme: m.theme, active: m.focused})
}

func (m *Model) ResetCursor() { m.list.ResetSelected() }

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
	head := strings.Repeat(" ", theme.Gutter) + ui.KeyHints(m.theme, searchKey)
	if m.only != "" {
		head += " " + m.theme.Muted.Render("folder: "+helpers.ShortPath(m.only, m.home))
	}
	return head + "\n" + m.list.View()
}

// delegate draws one row: "★ Title ......... 2 hours ago".
type delegate struct {
	theme  theme.Theme
	active bool
}

func (delegate) Height() int                         { return 1 }
func (delegate) Spacing() int                        { return 0 }
func (delegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (d delegate) Render(w io.Writer, m list.Model, index int, li list.Item) {
	s := li.(item).s
	t := d.theme
	star := theme.Part{Text: "  "}
	if s.Bookmarked {
		star = theme.Part{Text: t.Glyph.Star + " ", Style: t.Star}
	}
	ago := helpers.TimeAgo(s.LastUsed, time.Now())
	title := titleParts(t, s.Title, m.MatchesForItem(index), m.Width()-len(ago)-6)

	left := append([]theme.Part{star}, title...)
	right := []theme.Part{{Text: ago, Style: t.Muted}}
	fmt.Fprint(w, ui.Row(t, left, right, m.Width(), index == m.Index(), d.active))
}

// titleParts cuts the title to fit with ui.Fit, and draws the runes
// the search matched in Match. matches are byte offsets into the filter text,
// which starts with the title; offsets past it are in the folder and dropped.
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
