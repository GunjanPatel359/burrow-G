package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

// Columns each text takes in GNOME Terminal (VTE 0.84) and the JetBrains
// terminal (reworked), measured for issue #21. Width must never count less, or
// a row comes out wider than its pane.
func TestWidth_AtLeastTerminals(t *testing.T) {
	cases := []struct {
		name, s string
		vte, jb int
	}{
		{"ascii", "Fix flaky test", 14, 14},
		{"cjk", "修复登录", 8, 8},
		{"simple emoji", "Fix 🐛", 6, 6},
		{"skin tone", "👍🏼", 4, 4},
		{"modifier run", "🏼🏼🏼🏼🏼🏼🏼", 14, 14},
		{"modifier after letter", "ok🏼🏼", 6, 6},
		{"zwj family", "👨‍👩‍👧", 6, 6},
		{"zwj profession", "👩🏽‍💻", 6, 6},
		{"devanagari", "नमस्ते दुनिया", 10, 10},
		{"keycap", "1️⃣", 1, 1},
		{"vs16 heart", "❤️", 1, 1},
		{"zero width space", "zero​width", 9, 9},
		{"combining accent", "café", 4, 4},
	}
	for _, c := range cases {
		got := Width(c.s)
		if got < c.vte || got < c.jb {
			t.Errorf("%s: Width(%q) = %d, but terminals draw it %d (VTE) and %d (JetBrains)", c.name, c.s, got, c.vte, c.jb)
		}
		if g := ansi.StringWidth(c.s); got < g {
			t.Errorf("%s: Width(%q) = %d, less than its grapheme width %d", c.name, c.s, got, g)
		}
	}
}

// Plain text must not be overcounted, or every row would lose room.
func TestWidth_Exact(t *testing.T) {
	for s, want := range map[string]int{
		"":                0,
		"Fix flaky test":  14,
		"修复登录":            8,
		"Fix 🐛 in parser": 16,
		"café résumé":     11,
	} {
		if got := Width(s); got != want {
			t.Errorf("Width(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestFit(t *testing.T) {
	cases := []struct {
		name, s string
		width   int
		want    string
	}{
		{"fits", "Fix auth", 10, "Fix auth"},
		{"exact", "Fix auth", 8, "Fix auth"},
		{"cut", "Fix auth now", 8, "Fix aut…"},
		{"spaces collapse", "Fix \n\t auth", 20, "Fix auth"},
		{"wide runes", "修复登录错误", 7, "修复登…"},
		{"keeps skin tone with its emoji", "👍🏼👍🏼👍🏼", 9, "👍🏼👍🏼…"},
		{"keeps zwj sequence whole", "👨‍👩‍👧 family", 8, "👨‍👩‍👧 …"},
		{"too narrow for tail", "Fix auth", 0, ""},
	}
	for _, c := range cases {
		got := Fit(c.s, c.width, "…")
		if got != c.want {
			t.Errorf("%s: Fit(%q, %d) = %q, want %q", c.name, c.s, c.width, got, c.want)
		}
		if w := Width(got); w > c.width {
			t.Errorf("%s: Fit(%q, %d) is %d wide", c.name, c.s, c.width, w)
		}
	}
	if got := Fit("Fix auth", 2, "..."); got != "Fi" {
		t.Errorf("a tail wider than the room is dropped: got %q, want %q", got, "Fi")
	}
}

// Issue #21: a row is padded by Width, so a title the terminal draws wider
// than its grapheme width still ends at the pane's edge.
func TestRow_WideTitleFitsWidth(t *testing.T) {
	th := plainTheme()
	for _, title := range []string{"🏼🏼🏼🏼🏼🏼🏼", "👍🏼 approve", "नमस्ते दुनिया"} {
		row := visible(Row(th, theme.Plain(title), theme.Plain("10 minutes ago"), 40, false, false))
		if w := Width(row); w != 40 {
			t.Errorf("row with %q is %d wide, want 40: %q", title, w, row)
		}
		if !strings.HasSuffix(row, "10 minutes ago ") {
			t.Errorf("row with %q lost its time: %q", title, row)
		}
	}
}

func TestClip(t *testing.T) {
	red := "\x1b[31m"
	reset := "\x1b[0m"
	cases := []struct {
		name, s string
		width   int
		want    string
	}{
		{"fits", "Fix auth", 10, "Fix auth"},
		{"cut", "Fix auth", 3, "Fix"},
		{"keeps codes after the cut", red + "Fix auth" + reset, 3, red + "Fix" + reset},
		{"padding after a skin tone", "👍🏼" + strings.Repeat(" ", 6), 6, "👍🏼  "},
		{"modifier run counts per codepoint", "🏼🏼🏼🏼🏼🏼🏼 ago", 14, "🏼🏼🏼🏼🏼🏼🏼"},
		{"never splits a character", "ab修", 3, "ab"},
		{"zero width", "abc", 0, ""},
	}
	for _, c := range cases {
		if got := Clip(c.s, c.width); got != c.want {
			t.Errorf("%s: Clip(%q, %d) = %q, want %q", c.name, c.s, c.width, got, c.want)
		}
	}
}

// Under a ja/zh/ko locale go-runewidth counts ambiguous characters (the
// frame's ─ │ ▌ … · ★) as 2. Width must not follow it, or Clip cuts every
// frame line at about half the window.
func TestWidth_IgnoresEastAsianLocale(t *testing.T) {
	old := runewidth.DefaultCondition.EastAsianWidth
	runewidth.DefaultCondition.EastAsianWidth = true // as LANG=ja_JP.UTF-8 sets it
	t.Cleanup(func() { runewidth.DefaultCondition.EastAsianWidth = old })

	if w := Width("─│▌…·★"); w != 6 {
		t.Errorf("Width of frame glyphs = %d, want 6", w)
	}
	if w := Width("café résumé"); w != 11 {
		t.Errorf("Width(café résumé) = %d, want 11", w)
	}
	line := strings.Repeat("─", 50)
	if got := Clip(line, 50); got != line {
		t.Errorf("Clip cut a 50-column divider to %d columns", Width(got))
	}
}
