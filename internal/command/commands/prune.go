package commands

import (
	"fmt"
	"strconv"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

// DefaultPruneDays is how old an export or handoff file must be to go when
// prune is given no number.
const DefaultPruneDays = 30

// Prune deletes old export and handoff files, which hold whole conversations.
var Prune = command.Command{
	Name: "prune",
	Help: "delete exports and handoffs older than days (default 30)",
	Args: []command.Arg{{
		Help:  "days",
		Check: checkDays,
	}},
	Run: func(_ command.Env, in command.Input) (event.Event, error) {
		days := DefaultPruneDays
		if v := in.Value(); v != "" {
			days, _ = strconv.Atoi(v)
		}
		return event.Prune{Days: days}, nil
	},
}

func checkDays(_ command.Env, v string) error {
	if n, err := strconv.Atoi(v); err != nil || n < 0 {
		return fmt.Errorf("days must be a whole number, not %q", v)
	}
	return nil
}
