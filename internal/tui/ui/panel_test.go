package ui

import (
	"strings"
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

func TestPanel(t *testing.T) {
	for _, env := range []theme.Env{{}, {ASCII: true}} {
		th := theme.Get(theme.Default, env)
		box := Panel(th, "session", []string{"id  abc", ""}, 20, false)
		if len(box) != 4 {
			t.Fatalf("ASCII %v: %d rows, want the 2 lines and 2 frame rows", env.ASCII, len(box))
		}
		for i, row := range box {
			if w := Width(visible(row)); w != 20 {
				t.Errorf("ASCII %v: row %d is %d cells, want 20: %q", env.ASCII, i, w, visible(row))
			}
		}
		b := th.Glyph.Box
		if top := visible(box[0]); !strings.HasPrefix(top, b[0]+b[4]+" session ") || !strings.HasSuffix(top, b[1]) {
			t.Errorf("ASCII %v: top = %q, want the title set into the edge", env.ASCII, top)
		}
		if mid := visible(box[1]); mid != b[5]+"id  abc"+strings.Repeat(" ", 11)+b[5] {
			t.Errorf("ASCII %v: line = %q, want it filled to the frame", env.ASCII, mid)
		}
	}
}
