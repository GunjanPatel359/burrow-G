// Package label checks the names of the user's labels (spec 0007). It is the
// one check the labels popup and the label command share.
package label

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Max is how many characters a label may have.
const Max = 15

// ErrNoName is Name's error when nothing visible was typed.
var ErrNoName = errors.New("label needs a name")

// Name cleans a typed label name, single spaces and none around it, or says
// why it can't be one.
func Name(typed string) (string, error) {
	name := strings.Join(strings.Fields(typed), " ")
	switch {
	case !strings.ContainsFunc(name, visible):
		return "", ErrNoName
	case utf8.RuneCountInString(name) > Max:
		return "", fmt.Errorf("a label is at most %d characters", Max)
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
