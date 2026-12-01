package launch

import "strings"

// tmux opens a new window in the tmux session burrow-G runs in.
type tmux struct {
	run func(name string, args ...string) error
}

func (tmux) Name() string { return "tmux" }

func (t tmux) OpenTab(dir, title string, argv []string) error {
	return t.run("tmux", tmuxArgs(dir, title, argv)...)
}

func tmuxArgs(dir, title string, argv []string) []string {
	args := []string{"new-window", "-c", dir, "-n", title, "--"}
	if len(argv) == 1 {
		// tmux runs a lone argument with sh -c; quote it so it stays one program.
		return append(args, "'"+strings.ReplaceAll(argv[0], "'", `'\''`)+"'")
	}
	return append(args, argv...)
}
