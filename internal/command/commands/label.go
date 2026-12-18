package commands

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

// maxLabel is how many characters a label may have.
const maxLabel = 40

// Label adds a label to the selected session, or removes it if it's there.
var Label = command.Command{
	Name: "label",
	Help: "add or remove a label on the session",
	Key:  "l",
	// Not Required: without a session that is the error to show, not the name.
	// NoGuess: a stray enter would add or remove the first label.
	Args: []command.Arg{{Help: "a label", Suggest: suggestLabel, NoGuess: true}},
	Run: func(env command.Env, in command.Input) (event.Event, error) {
		switch {
		case env.Selected.InTrash:
			return nil, errors.New("restore the session first")
		case env.Selected.Session == nil:
			return nil, errors.New("select a session first")
		}
		name, err := labelName(in.Value())
		if err != nil {
			return nil, err
		}
		return event.Label{Session: *env.Selected.Session, Name: name}, nil
	},
}

// suggestLabel lists every label and marks the session's own. Without a
// session there are none: the bar hides an error while it has rows to offer.
func suggestLabel(env command.Env, typed string) []command.Suggestion {
	if env.Selected.Session == nil || env.Selected.InTrash {
		return nil
	}
	labels, err := env.Store.LabelCounts()
	if err != nil {
		return nil
	}
	rows := make([]command.Suggestion, len(labels))
	for i, l := range labels {
		rows[i] = command.Suggestion{Text: l.Name}
		if slices.Contains(env.Selected.Labels, l.Name) {
			rows[i].Hint = "✓"
		}
	}
	return command.Match(rows, typed)
}

// labelName cleans a typed name: single spaces, none around it.
func labelName(typed string) (string, error) {
	name := strings.Join(strings.Fields(typed), " ")
	switch {
	case !strings.ContainsFunc(name, visible):
		return "", errors.New("label needs a name")
	case utf8.RuneCountInString(name) > maxLabel:
		return "", fmt.Errorf("a label is at most %d characters", maxLabel)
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
