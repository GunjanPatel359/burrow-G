package commands

import (
	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

// EmptyTrash deletes every trashed session for good, after a confirm.
var EmptyTrash = command.Command{
	Name: "empty-trash",
	Help: "delete everything in the trash for good",
	Run: func(command.Env, command.Input) (event.Event, error) {
		return event.EmptyTrash{}, nil
	},
}
