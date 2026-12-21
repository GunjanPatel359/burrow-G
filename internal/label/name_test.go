package label

import (
	"errors"
	"testing"
)

// Name cleans a typed name and says why one can't be a label.
func TestName(t *testing.T) {
	for typed, want := range map[string]string{
		"work":                "work",
		"  client   x ":       "client x",
		"👨\u200d👩\u200d👧 fam": "👨\u200d👩\u200d👧 fam", // joined with a zero-width joiner
		"abcdefghijklmno":     "abcdefghijklmno",
	} {
		if got, err := Name(typed); err != nil || got != want {
			t.Errorf("Name(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}
	for typed, want := range map[string]string{
		"":                 ErrNoName.Error(),
		" \u200b ":         ErrNoName.Error(),
		"abcdefghijklmnop": "a label is at most 15 characters",
		"a\u0007b":         "a label can't have control characters",
		"a\u202eb":         "a label can't have text direction characters",
	} {
		if got, err := Name(typed); err == nil || err.Error() != want {
			t.Errorf("Name(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}
	if _, err := Name("  "); !errors.Is(err, ErrNoName) {
		t.Errorf("nothing typed: %v, want ErrNoName", err)
	}
}
