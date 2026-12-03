package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCopyKeyCopiesResumeLine(t *testing.T) {
	m, _ := testModelWith(t, nil, "/tmp/my proj")
	var got string
	m.clip = func(s string) { got = s }
	m = deliver(m, m.Init())
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyRight})
	press(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if want := "cd '/tmp/my proj' && "; !strings.HasPrefix(got, want) {
		t.Fatalf("copied %q, want prefix %q", got, want)
	}
}

func TestResumeLineQuotes(t *testing.T) {
	got := resumeLine("/a/it's", []string{"claude", "--resume", "x y"})
	want := `cd '/a/it'\''s' && claude --resume 'x y'`
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestOSC52(t *testing.T) {
	var b strings.Builder
	osc52(&b, "hi")
	if b.String() != "\x1b]52;c;aGk=\a" {
		t.Fatalf("got %q", b.String())
	}
}
