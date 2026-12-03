package commands

import (
	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

// Copy puts the selected session's resume command on the clipboard.
var Copy = command.Command{
	Name: "copy",
	Help: "copy the selected session's resume command",
	Key:  "y",
	Run: func(command.Env, command.Input) (event.Event, error) {
		return event.Copy{}, nil
	},
}
