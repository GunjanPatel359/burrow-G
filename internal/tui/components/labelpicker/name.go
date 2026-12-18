package labelpicker

import (
	"errors"
	"strings"
	"unicode"
)

// maxName is how many characters a label may have; the line stops there.
const maxName = 40

// cleanName is a typed name with single spaces and none around it. The error
// says why it can't be a label; "" with no error means nothing was typed.
func cleanName(typed string) (string, error) {
	name := strings.Join(strings.Fields(typed), " ")
	switch {
	case !strings.ContainsFunc(name, visible):
		return "", nil
	case strings.ContainsFunc(name, unicode.IsControl):
		return "", errors.New("a label can't have control characters")
	case strings.ContainsFunc(name, setsDirection):
		return "", errors.New("a label can't have text direction characters")
	}
	return name, nil
}

// visible leaves out spaces and characters that draw nothing, like a pasted
// zero-width space. They are fine inside a name: emoji are joined with one.
func visible(r rune) bool { return r != ' ' && unicode.IsGraphic(r) }

// setsDirection finds characters like U+202E, which would also reorder what a
// row draws after the label. Other invisible ones stay: flag emoji use them.
func setsDirection(r rune) bool { return unicode.Is(unicode.Bidi_Control, r) }

// sameName compares names as the index does (COLLATE NOCASE): ASCII letters
// in any case, every other character as it is. strings.EqualFold folds more,
// and would hide the row that makes "Éte" next to "éte".
func sameName(a, b string) bool { return asciiLower(a) == asciiLower(b) }

func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}
