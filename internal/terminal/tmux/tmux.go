// Package tmux opens sessions in new tmux windows.
package tmux

import "strings"

// Terminal opens a new window in the tmux session burrow-G runs in. Run runs
// tmux and waits for it (terminal.Run); tests fake it.
type Terminal struct {
	Run func(name string, args ...string) error
}

func (Terminal) Name() string { return "tmux" }

// Detect matches a tmux pane. tmux sets TERM to tmux* or screen* there; a
// program started from tmux (an IDE) inherits TMUX but sets its own TERM, and
// must not open windows in that hidden tmux.
func (Terminal) Detect(getenv func(string) string) bool {
	term := getenv("TERM")
	return getenv("TMUX") != "" && (strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "screen"))
}

func (Terminal) NewTabs() bool { return true }

func (t Terminal) OpenTab(dir, title string, argv []string) error {
	return t.Run("tmux", args(dir, title, argv)...)
}

func args(dir, title string, argv []string) []string {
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
