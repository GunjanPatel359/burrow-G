package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

var (
	yes = key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "delete"))
	no  = key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "cancel"))
)

func TestDialog(t *testing.T) {
	th := plainTheme()
	body := []string{`"Fix the flaky login test that fails on CI every other run"`, "~/work/app"}
	box := Dialog(th, "delete session", body, []key.Binding{yes, no}, 80)
	lines := strings.Split(box, "\n")

	for i, l := range lines {
		if w := ansi.StringWidth(l); w != 50 {
			t.Errorf("line %d is %d wide, want 50: %q", i, w, visible(l))
		}
	}
	text := visible(box)
	if !strings.Contains(visible(lines[1]), "delete session") || !strings.Contains(visible(lines[len(lines)-2]), "y delete") {
		t.Errorf("want the title under the top edge, the hints over the bottom one:\n%s", text)
	}
	for _, want := range []string{"delete session", "flaky login", "every other run", "~/work/app", "y delete · n cancel"} {
		if !strings.Contains(text, want) {
			t.Errorf("dialog lost %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "…") {
		t.Errorf("the body must wrap, never cut:\n%s", text)
	}
}

func TestDialog_Width(t *testing.T) {
	th := plainTheme()
	for _, c := range []struct{ body, want int }{{200, 50}, {40, 36}, {10, 24}} {
		first := strings.Split(Dialog(th, "t", nil, nil, c.body), "\n")[0]
		if w := ansi.StringWidth(first); w != c.want {
			t.Errorf("body width %d: box %d wide, want %d", c.body, w, c.want)
		}
	}
}

func TestDialog_FilledWithSurface(t *testing.T) {
	withProfile(t, termenv.TrueColor)
	th := plainTheme()
	row := strings.Split(Dialog(th, "delete session", []string{"x"}, []key.Binding{yes}, 80), "\n")[1]
	surface := palette(t, th)
	if strings.Count(row, surface) < 3 {
		t.Errorf("title row is not filled with Surface %q: %q", surface, row)
	}

	withProfile(t, theme.NoColor.Profile())
	plain := theme.Get(theme.Default, theme.Env{Depth: theme.NoColor})
	if box := Dialog(plain, "delete session", []string{"x"}, []key.Binding{yes}, 80); !strings.Contains(box, "╭") || strings.Contains(box, "48;") {
		t.Errorf("without color the dialog keeps its frame and no fill: %q", box)
	}
}

// palette is the escape code fragment of the theme's Surface background.
func palette(t *testing.T, th theme.Theme) string {
	t.Helper()
	s := th.Surface.Render(" ")
	i := strings.Index(s, "48;")
	if i < 0 {
		t.Fatalf("Surface has no background: %q", s)
	}
	return s[i : strings.IndexByte(s[i:], 'm')+i]
}

// Issue #21: a session title the terminal draws wider than its grapheme width
// must not push the frame's right side out, and wrapping must not drop text.
func TestDialog_WideTitleKeepsFrame(t *testing.T) {
	th := plainTheme()
	lead := `"🏼🏼🏼🏼🏼🏼🏼" · Claude Code ` + strings.Repeat("👍🏼", 20)
	box := Choice(th, "export", []string{lead}, []string{"Save to file"}, 0, []key.Binding{yes}, 80)
	for i, l := range strings.Split(box, "\n") {
		if w := Width(visible(l)); w != 50 {
			t.Errorf("line %d is %d wide, want 50: %q", i, w, visible(l))
		}
	}
	if got := strings.Count(visible(box), "👍🏼"); got != 20 {
		t.Errorf("wrapped body kept %d of 20 emoji:\n%s", got, visible(box))
	}
}

// With a painted window the frame is a card: its edge is whole cells of the
// Surface, no glyph, so no terminal can leave a seam or a band of another
// color around it. Every cell is painted. The title sits right under the top
// edge, three cells in, and the hints right over the bottom one. ASCII needs
// no glyph for it either.
func TestFrame_Card(t *testing.T) {
	withProfile(t, termenv.TrueColor)
	for _, env := range []theme.Env{{}, {ASCII: true}} {
		th := theme.Get(theme.Default, env)
		surface := palette(t, th)
		lines := strings.Split(Dialog(th, "delete session", []string{"x"}, []key.Binding{yes}, 80), "\n")
		last := len(lines) - 1
		for i, l := range lines {
			if strings.ContainsAny(visible(l), "▗▄▖▐▌▝▀▘│╭╮╰╯+|") {
				t.Errorf("ascii %v, line %d draws an edge glyph: %q", env.ASCII, i, visible(l))
			}
			for _, chunk := range strings.Split(l, "\x1b[0m") {
				if chunk != "" && !strings.Contains(chunk, "48;") {
					t.Errorf("ascii %v, line %d: %q is not painted", env.ASCII, i, visible(chunk))
				}
			}
		}
		for _, i := range []int{0, last} {
			if strings.TrimSpace(visible(lines[i])) != "" || !strings.Contains(lines[i], surface) {
				t.Errorf("ascii %v: edge line %d is not a Surface row: %q", env.ASCII, i, lines[i])
			}
		}
		if v := visible(lines[1]); !strings.HasPrefix(v, "   delete session") {
			t.Errorf("ascii %v: title not right under the edge, three cells in: %q", env.ASCII, v)
		}
		if v := visible(lines[last-1]); !strings.HasPrefix(v, "   y delete") {
			t.Errorf("ascii %v: hints not right over the bottom edge: %q", env.ASCII, v)
		}
	}
}

// Without a painted window the frame is the rounded line, drawn on the window
// too: no frame cell carries a background.
func TestFrame_LineWithoutPaint(t *testing.T) {
	for name, depth := range map[string]theme.Depth{"16 colors": theme.Color16, "no color": theme.NoColor} {
		withProfile(t, depth.Profile())
		th := theme.Get(theme.Default, theme.Env{Depth: depth})
		lines := strings.Split(Dialog(th, "delete session", []string{"x"}, []key.Binding{yes}, 80), "\n")
		if !strings.HasPrefix(visible(lines[0]), "╭") || strings.Contains(lines[0], "48;") {
			t.Errorf("%s: top = %q, want ╭ and no background", name, lines[0])
		}
		if v := visible(lines[1]); !strings.HasPrefix(v, "│  delete session") {
			t.Errorf("%s: title not right under the line, two cells in: %q", name, v)
		}
	}
}
