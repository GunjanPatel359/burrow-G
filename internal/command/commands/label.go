package commands

import (
	"fmt"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
	"github.com/GunjanPatel359/burrow-G/internal/label"
)

// Label makes a label no session has yet (spec 0007). It needs no session:
// l on a session opens the labels popup for that.
var Label = command.Command{
	Name: "label",
	Help: "make a new label",
	Key:  "n",
	// Not Required: label.Name says what is missing in the label's own words.
	Args: []command.Arg{{Help: "its name"}},
	Run: func(env command.Env, in command.Input) (event.Event, error) {
		name, err := label.Name(in.Value())
		if err != nil {
			return nil, err
		}
		if l, ok, err := env.Store.FindLabel(name); err != nil {
			return nil, err
		} else if ok {
			return nil, fmt.Errorf("label %q already exists", l.Name)
		}
		return event.NewLabel{Name: name}, nil
	},
}
