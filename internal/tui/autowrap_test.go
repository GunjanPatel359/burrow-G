package tui

import (
	"strings"
	"testing"
)

func TestNoWrap(t *testing.T) {
	var out strings.Builder
	restore := noWrap(&out)
	if got := out.String(); got != "\x1b[?7l" {
		t.Fatalf("noWrap wrote %q, want autowrap off (ESC[?7l)", got)
	}
	restore()
	if got := out.String(); got != "\x1b[?7l\x1b[?7h" {
		t.Errorf("restore wrote %q, want autowrap back on (ESC[?7h)", strings.TrimPrefix(got, "\x1b[?7l"))
	}
}
