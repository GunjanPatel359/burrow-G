package launch

import "strings"

// tmux opens a new window in the tmux session burrow-G runs in.
type tmux struct {
	run func(name string, args ...string) error
}

// detectTmux matches a tmux pane. tmux sets TERM to tmux* or screen* there; a
// program started from tmux (an IDE) inherits TMUX but sets its own TERM, and
// must not open windows in that hidden tmux.
func detectTmux(getenv func(string) string) (Terminal, bool) {
	term := getenv("TERM")
	if getenv("TMUX") != "" && (strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "screen")) {
		return tmux{run: run}, true
	}
	return nil, false
}

func (tmux) Name() string { return "tmux" }

func (t tmux) OpenTab(dir, title string, argv []string) error {
	return t.run("tmux", tmuxArgs(dir, title, argv)...)
}

func tmuxArgs(dir, title string, argv []string) []string {
	// tmux expands #-formats in the folder and the window name: ## is a plain #.
	args := []string{"new-window", "-c", strings.ReplaceAll(dir, "#", "##"), "-n", strings.ReplaceAll(title, "#", "##"), "--"}
	if len(argv) == 1 {
		// tmux runs a lone argument with sh -c; quote it so it stays one program.
		args = append(args, "'"+strings.ReplaceAll(argv[0], "'", `'\''`)+"'")
	} else {
		args = append(args, argv...)
	}
	for i, a := range args {
		// tmux reads an argument ending in ; as the end of a command; \; keeps the ;.
		if strings.HasSuffix(a, ";") {
			args[i] = a[:len(a)-1] + `\;`
		}
	}
	return args
}
