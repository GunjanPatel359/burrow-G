package commands

import (
	"fmt"

	"github.com/GunjanPatel359/burrow-G/internal/command"
	"github.com/GunjanPatel359/burrow-G/internal/command/event"
)

// DeleteLabel deletes a label from every session, after the TUI asks (spec
// 0007). The sessions stay.
var DeleteLabel = command.Command{
	Name: "delete-label",
	Help: "delete a label from every session",
	Args: []command.Arg{{Help: "a label", Suggest: suggestDeleteLabel}},
	Run: func(env command.Env, in command.Input) (event.Event, error) {
		name, err := labelName(in.Value())
		if err != nil {
			return nil, err
		}
		l, ok, err := env.Store.FindLabel(name)
		switch {
		case err != nil:
			return nil, err
		case !ok:
			return nil, fmt.Errorf("no label %q", name)
		}
		return event.DeleteLabel{Name: l.Name}, nil
	},
}

// suggestDeleteLabel lists every label with how many sessions have it.
func suggestDeleteLabel(env command.Env, typed string) []command.Suggestion {
	labels, err := env.Store.LabelCounts()
	if err != nil {
		return nil
	}
	rows := make([]command.Suggestion, len(labels))
	for i, l := range labels {
		rows[i] = command.Suggestion{Text: l.Name, Hint: fmt.Sprintf("%d sessions", l.Count)}
		switch l.Count {
		case 0:
			rows[i].Hint = "no sessions"
		case 1:
			rows[i].Hint = "1 session"
		}
	}
	return command.Match(rows, typed)
}
