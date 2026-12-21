package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestOverlay(t *testing.T) {
	base := strings.Join([]string{"aaaaaaaaaa", "bbbbbbbbbb", "cccccccccc", "dddddddddd", "eeeeeeeeee"}, "\n")
	got := visible(Overlay(base, "XX\nYY", 10, 5))
	want := strings.Join([]string{"aa      aa", "bb  XX  bb", "cc  YY  cc", "dd      dd", "eeeeeeeeee"}, "\n")
	if got != want {
		t.Errorf("Overlay =\n%s\nwant\n%s", got, want)
	}
}

// The margin is dropped where the screen has no room for it.
func TestOverlay_MarginOnlyWhereItFits(t *testing.T) {
	base := strings.Join([]string{"aaaaaaa", "bbbbbbb", "ccccccc"}, "\n")
	got := visible(Overlay(base, "XXXXX\nYYYYY\nZZZZZ", 7, 3))
	want := strings.Join([]string{" XXXXX ", " YYYYY ", " ZZZZZ "}, "\n")
	if got != want {
		t.Errorf("Overlay =\n%s\nwant\n%s", got, want)
	}
}

func TestOverlay_ClampsToBase(t *testing.T) {
	base := "1234\n5678"
	got := Overlay(base, "ABCDEFG\nHIJKLMN\nOPQRSTU", 4, 2)
	lines := strings.Split(got, "\n")
	if len(lines) != 2 {
		t.Fatalf("overlay grew the base to %d lines", len(lines))
	}
	for _, l := range lines {
		if w := ansi.StringWidth(l); w != 4 {
			t.Errorf("line %q is %d wide, want 4", visible(l), w)
		}
	}
}

func TestOverlay_ShortLinesAndStyles(t *testing.T) {
	withProfile(t, termenv.TrueColor)
	th := plainTheme()
	base := th.Muted.Render("muted line here") + "\nab"
	got := Overlay(base, "XY", 10, 2)
	if lines := strings.Split(visible(got), "\n"); lines[0] != "mu  XY  ne" || lines[1] != "ab" {
		t.Errorf("overlay = %q", lines)
	}
	if !strings.Contains(got, "\x1b[0m  XY\x1b[0m  \x1b[0m") { // the margin too
		t.Errorf("box should be fenced by resets so styles don't leak: %q", got)
	}
}

// Issue #21: the box starts at the same column on every row, a row with a
// skin tone left of it too, and the row keeps its full width.
func TestOverlay_WideRowsKeepBoxInPlace(t *testing.T) {
	rows := []string{
		strings.Repeat("a", 20),
		"👍🏼👍🏼" + strings.Repeat("x", 12),
		"नमस्ते " + strings.Repeat("y", 20-Width("नमस्ते ")),
	}
	got := strings.Split(Overlay(strings.Join(rows, "\n"), "AB\nCD\nEF", 20, 3), "\n")
	for i, line := range got {
		plain := ansi.Strip(line)
		at := strings.IndexAny(plain, "ACE")
		if at < 0 {
			t.Fatalf("row %d lost the box: %q", i, plain)
		}
		if col := Width(plain[:at]); col != 9 {
			t.Errorf("row %d: box at column %d, want 9: %q", i, col, plain)
		}
		if w := Width(plain); w != 20 {
			t.Errorf("row %d is %d columns, want 20: %q", i, w, plain)
		}
	}
}

func TestSkip(t *testing.T) {
	for _, c := range []struct {
		in   string
		n    int
		want string
	}{
		{"abcdef", 2, "cdef"},
		{"ab👍🏼cd", 2, "👍🏼cd"},
		{"ab👍🏼cd", 3, "   cd"}, // the emoji (4 columns) cut at its first column
		{"abc", 5, ""},
	} {
		if got := skip(c.in, c.n); got != c.want {
			t.Errorf("skip(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
	}
	styled := "\x1b[31mred\x1b[0m"
	if got := skip(styled, 1); got != "\x1b[31med\x1b[0m" {
		t.Errorf("skip kept styles wrong: %q", got)
	}
}
