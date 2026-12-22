package agentlist

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
	"github.com/GunjanPatel359/burrow-G/internal/tui/ui"
)

func newTest() Model {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetSize(20, 10)
	m.SetAgents([]Agent{{Name: "claude", Count: 59}, {Name: "qoder", Count: 7}})
	return m
}

func TestDisplayName(t *testing.T) {
	if got := DisplayName("claude"); got != "Claude Code" {
		t.Errorf("DisplayName(claude) = %q", got)
	}
	if got := DisplayName("unknown-cli"); got != "unknown-cli" {
		t.Errorf("DisplayName(unknown) = %q", got)
	}
}

func TestView(t *testing.T) {
	v := newTest().View()
	for _, want := range []string{"Claude Code", "59", "Qoder", "7"} {
		if !strings.Contains(v, want) {
			t.Errorf("view is missing %q:\n%s", want, v)
		}
	}
}

func TestMovingSendsSelectedMsg(t *testing.T) {
	m := newTest()
	if m.Selected() != "claude" {
		t.Fatalf("Selected() = %q, want claude", m.Selected())
	}

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.Selected() != "qoder" {
		t.Fatalf("after ↓ Selected() = %q, want qoder", m.Selected())
	}
	if cmd == nil {
		t.Fatal("moving to another agent should send a message")
	}
	if msg, ok := cmd().(SelectedMsg); !ok || msg.Name != "qoder" {
		t.Errorf("got %#v, want SelectedMsg{qoder}", cmd())
	}
}

func TestSetAgentsKeepsSelection(t *testing.T) {
	m := newTest()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.SetAgents([]Agent{{Name: "claude", Count: 60}, {Name: "qoder", Count: 8}})
	if m.Selected() != "qoder" {
		t.Errorf("refreshing counts moved the cursor to %q", m.Selected())
	}
}

// Like the sessions list, the agents list turns pages only with pgdown and
// pgup, not with letters like d.
func TestPageKeys(t *testing.T) {
	agents := []Agent{{Name: "claude"}, {Name: "qoder"}, {Name: "opencode"}, {Name: "copilot"}, {Name: "codex"}}
	short := func() Model {
		m := New(theme.Get(theme.Default, theme.Env{}))
		m.SetSize(20, 2)
		m.SetAgents(agents)
		return m
	}
	for _, k := range []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune("f")}, {Type: tea.KeyRunes, Runes: []rune("d")}} {
		if m, _ := short().Update(k); m.Selected() != "claude" {
			t.Errorf("%q moved the list to %q", k, m.Selected())
		}
	}
	if m, _ := short().Update(tea.KeyMsg{Type: tea.KeyPgDown}); m.Selected() == "claude" {
		t.Error("pgdown should turn the page")
	}
}

var (
	keyUp   = tea.KeyMsg{Type: tea.KeyUp}
	keyDown = tea.KeyMsg{Type: tea.KeyDown}
)

// Down from the last agent goes onto Trash and says so; down again stays;
// up goes back to the last agent.
func TestTrashRow_DownFromLastAgent(t *testing.T) {
	m := newTest()
	m, _ = m.Update(keyDown)
	m, cmd := m.Update(keyDown)
	if m.Selected() != Trash {
		t.Fatalf("Selected() = %q, want %q", m.Selected(), Trash)
	}
	if cmd == nil {
		t.Fatal("no SelectedMsg for Trash")
	}
	if msg, ok := cmd().(tea.BatchMsg); ok {
		found := false
		for _, c := range msg {
			if c != nil {
				if s, ok := c().(SelectedMsg); ok && s.Name == Trash {
					found = true
				}
			}
		}
		if !found {
			t.Error("no SelectedMsg{Trash} in the batch")
		}
	}
	m, _ = m.Update(keyDown)
	if m.Selected() != Trash {
		t.Errorf("down on Trash moved to %q", m.Selected())
	}
	m, _ = m.Update(keyUp)
	if m.Selected() != "qoder" {
		t.Errorf("up from Trash = %q, want qoder", m.Selected())
	}
}

// The last two lines are the rule and the Trash row with its count, and the
// whole view fits the height it was given.
func TestTrashRow_View(t *testing.T) {
	m := newTest()
	m.SetTrash(3)
	lines := strings.Split(m.View(), "\n")
	if len(lines) > 10 {
		t.Errorf("view is %d lines, want at most 10", len(lines))
	}
	last := lines[len(lines)-1]
	if !strings.Contains(last, "Trash") || !strings.Contains(last, "3") {
		t.Errorf("last line = %q, want the Trash row with 3", last)
	}
	if !strings.Contains(lines[len(lines)-2], "─") {
		t.Errorf("line before Trash = %q, want a rule", lines[len(lines)-2])
	}
}

// sent is the SelectedMsg cmd sends, zero if none.
func sent(cmd tea.Cmd) SelectedMsg {
	if cmd == nil {
		return SelectedMsg{}
	}
	switch msg := cmd().(type) {
	case SelectedMsg:
		return msg
	case tea.BatchMsg:
		for _, c := range msg {
			if s := sent(c); s != (SelectedMsg{}) {
				return s
			}
		}
	}
	return SelectedMsg{}
}

// Labels sit between the agents and Trash; the cursor skips the rule and the
// heading, two lines in a row. A label named like an agent or the Trash row is
// still a label.
func TestLabelRows_Moving(t *testing.T) {
	m := newTest()
	m.SetLabels([]Label{{Name: "claude", Count: 3}, {Name: "trash", Count: 1}})
	step := func(k tea.KeyMsg, want SelectedMsg) {
		t.Helper()
		var cmd tea.Cmd
		m, cmd = m.Update(k)
		if got := sent(cmd); got != want {
			t.Fatalf("%s sent %+v, want %+v", k, got, want)
		}
	}
	step(keyDown, SelectedMsg{Name: "qoder"})
	step(keyDown, SelectedMsg{Name: "claude", Label: true})
	step(keyDown, SelectedMsg{Name: "trash", Label: true})
	step(keyDown, SelectedMsg{Name: Trash})
	step(keyUp, SelectedMsg{Name: "trash", Label: true})
	step(keyUp, SelectedMsg{Name: "claude", Label: true})
	step(keyUp, SelectedMsg{Name: "qoder"})
}

// Labels come after a rule, under their own heading. Without any, the heading
// says how to make one.
func TestLabelRows_View(t *testing.T) {
	m := newTest()
	before := m.View()
	lines := strings.Split(ansi.Strip(before), "\n")
	if !strings.Contains(lines[2], "───") || strings.TrimRight(lines[3], " ") != " Labels" || strings.TrimSpace(lines[4]) != "n new label" {
		t.Errorf("without labels:\n%s", strings.Join(lines, "\n"))
	}

	m.SetLabels([]Label{{Name: "burrow-g", Count: 7}, {Name: "a label too long for the pane", Count: 12}})
	lines = strings.Split(ansi.Strip(m.View()), "\n")
	if !strings.Contains(lines[2], "───") || strings.TrimRight(lines[3], " ") != " Labels" ||
		!strings.Contains(lines[4], "burrow-g") || !strings.HasSuffix(lines[4], "7 ") ||
		!strings.Contains(lines[5], "a label too lo…") || !strings.HasSuffix(lines[5], "12 ") {
		t.Errorf("view:\n%s", strings.Join(lines, "\n"))
	}
	m.SetLabels(nil)
	if m.View() != before {
		t.Errorf("without labels the pane changed:\n%s\nwant\n%s", m.View(), before)
	}
}

// A label no session has is grey, like an agent with none.
func TestLabelRows_EmptyIsMuted(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	m := newTest()
	m.SetLabels([]Label{{Name: "idle", Count: 0}, {Name: "work", Count: 2}})
	muted := termenv.TrueColor.Color(string(m.theme.Muted.GetForeground().(lipgloss.Color))).Sequence(false)
	rows := map[string]string{}
	for _, l := range strings.Split(m.View(), "\n") {
		for _, name := range []string{"idle", "work"} {
			if strings.Contains(ansi.Strip(l), name) {
				rows[name] = l
			}
		}
	}
	if !strings.Contains(rows["idle"], muted) || strings.Contains(rows["work"], muted) {
		t.Errorf("want only idle muted:\n%q\n%q", rows["idle"], rows["work"])
	}
}

// Without labels, the rule, the heading and its hint are skipped too: by
// arrows, and by a page that holds nothing else.
func TestNoLabels_CursorSkipsHeading(t *testing.T) {
	m := New(theme.Get(theme.Default, theme.Env{}))
	m.SetSize(20, 5) // three rows a page: claude, qoder, the rule
	m.SetAgents([]Agent{{Name: "claude"}, {Name: "qoder"}})
	if m, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgDown}); m.Selected() != "qoder" {
		t.Errorf("pgdown onto the heading's page = %q, want qoder", m.Selected())
	}
	m, _ = m.Update(keyDown)
	if m.Selected() != Trash {
		t.Errorf("down from the last agent = %q, want Trash", m.Selected())
	}
	if m, _ = m.Update(keyUp); m.Selected() != "qoder" {
		t.Errorf("up from Trash = %q, want qoder", m.Selected())
	}
}

// Rows added or removed around the cursor don't move it to another label.
func TestSetLabels_KeepsCursor(t *testing.T) {
	m := newTest()
	m.SetLabels([]Label{{Name: "work", Count: 1}})
	m, _ = m.Update(keyDown)
	m, _ = m.Update(keyDown)
	m.SetLabels([]Label{{Name: "bug", Count: 1}, {Name: "work", Count: 2}})
	if got := m.current(); got != (SelectedMsg{Name: "work", Label: true}) {
		t.Errorf("a label added above moved the cursor to %+v", got)
	}

	m, _ = m.Update(keyDown) // Trash
	m.SetLabels([]Label{{Name: "bug", Count: 1}, {Name: "work", Count: 2}, {Name: "zoo", Count: 1}})
	if m.Selected() != Trash {
		t.Errorf("cursor left Trash for %q", m.Selected())
	}
	if m, _ = m.Update(keyUp); m.Selected() != "zoo" {
		t.Errorf("up from Trash = %q, want the last label", m.Selected())
	}
}

func TestSelectAgent(t *testing.T) {
	m := newTest()
	m.SetLabels([]Label{{Name: "qoder", Count: 1}})
	m, _ = m.Update(keyDown)
	m, _ = m.Update(keyDown)
	m.SelectAgent("qoder")
	if got := m.current(); got != (SelectedMsg{Name: "qoder"}) {
		t.Errorf("SelectAgent(qoder) = %+v", got)
	}
}

// More rows than fit turn pages; every one can be reached, and the rule and
// Trash stay at the bottom.
func TestLabelRows_MoreThanFit(t *testing.T) {
	for h := 3; h <= 10; h++ {
		m := newTest()
		m.SetSize(20, h)
		var labels []Label
		for _, name := range strings.Split("abcdefghijkl", "") {
			labels = append(labels, Label{Name: name, Count: 1})
		}
		m.SetLabels(labels)
		var seen []string
		for m.Selected() != Trash && len(seen) < 20 {
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			if len(lines) > h || !strings.Contains(lines[len(lines)-1], "Trash") {
				t.Fatalf("height %d: view is %d lines:\n%s", h, len(lines), strings.Join(lines, "\n"))
			}
			if !strings.Contains(strings.Join(lines, "\n"), "▌") {
				t.Fatalf("height %d: %q is selected but not on screen", h, m.Selected())
			}
			m, _ = m.Update(keyDown)
			seen = append(seen, m.Selected())
		}
		if got, want := strings.Join(seen, ""), "qoderabcdefghijkltrash"; got != want {
			t.Errorf("height %d: down went through %q, want %q", h, got, want)
		}
		// Pages both ways never stop on the heading.
		for _, k := range []tea.KeyMsg{{Type: tea.KeyPgUp}, {Type: tea.KeyPgUp}, {Type: tea.KeyPgDown}, {Type: tea.KeyPgDown}} {
			if m.Selected() == Trash {
				m, _ = m.Update(keyUp)
			}
			if m, _ = m.Update(k); m.Selected() == "" {
				t.Errorf("height %d: %s stopped on the heading", h, k)
			}
		}
	}
}

// The Labels heading is drawn like the Agents heading: Accent bold while the
// pane has focus, so it never looks like an unused label's grey row.
func TestLabelsHeading_LikeAgentsHeading(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	th := theme.Get(theme.Default, theme.Env{})
	m := newTest()
	m.SetLabels([]Label{{Name: "idle", Count: 0}})
	for _, focused := range []bool{true, false} {
		m.SetFocused(focused)
		var line string
		for l := range strings.SplitSeq(m.View(), "\n") {
			if strings.Contains(ansi.Strip(l), "Labels") {
				line = l
			}
		}
		if want := ui.PaneHeader(th, "Labels", focused); !strings.HasPrefix(line, want) {
			t.Errorf("focused %v: heading %q, want it to start like %q", focused, line, want)
		}
	}
}
