package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestMissingResumeProgramBlocksEnter(t *testing.T) {
	m, _ := handoffModel(t, nil, claudeSource(), "qoder")
	if !strings.Contains(m.View(), "claude not found on PATH") {
		t.Fatalf("details don't say claude is missing:\n%s", m.View())
	}
	for _, k := range []tea.KeyMsg{enter, keyO} {
		next, cmd := press(m, k)
		if quits(cmd) || next.launch != nil {
			t.Fatalf("%v resumed an agent that isn't on PATH", k)
		}
		if !strings.Contains(next.View(), "error: claude not found on PATH") {
			t.Fatalf("no status message for %v", k)
		}
	}
}

func TestInstalledResumeProgramStillResumes(t *testing.T) {
	m, _ := handoffModel(t, nil, claudeSource(), "claude")
	if strings.Contains(m.View(), "not found on PATH") {
		t.Fatal("claude is on PATH but reported missing")
	}
	next, cmd := press(m, enter)
	if !quits(cmd) || next.launch == nil {
		t.Fatal("enter didn't resume")
	}
}
