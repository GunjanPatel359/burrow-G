package commands

import (
	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

// Here limits the sessions to the folder burrow-G started in, or lifts it.
var Here = command.Command{
	Name: "here",
	Help: "show only sessions in the current folder (again to clear)",
	Key:  "f",
	Run: func(command.Env, command.Input) (event.Event, error) {
		return event.ToggleHere{}, nil
	},
}
