package commands

import (
	"fmt"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

// NewLabel makes a label before any session has it (spec 0007).
var NewLabel = command.Command{
	Name: "new-label",
	Help: "make a label for sessions to have later",
	Key:  "n",
	// Not Required: labelName says what is missing in the label's own words.
	Args: []command.Arg{{Help: "its name", NoGuess: true}},
	Run: func(env command.Env, in command.Input) (event.Event, error) {
		name, err := labelName(in.Value())
		if err != nil {
			return nil, err
		}
		l, ok, err := env.Store.FindLabel(name)
		switch {
		case err != nil:
			return nil, err
		case ok:
			return nil, fmt.Errorf("label %q already exists", l.Name)
		}
		return event.NewLabel{Name: name}, nil
	},
}
