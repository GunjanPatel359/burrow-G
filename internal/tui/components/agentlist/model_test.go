package agentlist

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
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
