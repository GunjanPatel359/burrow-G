// Package kitty opens sessions in new kitty tabs.
package kitty

import "errors"

// errRemoteOff points to the README's kitty.conf lines; they don't fit in the
// status line.
var errRemoteOff = errors.New("kitty: new tabs need remote control over a socket (see README)")

// Terminal opens a new tab in the kitty window burrow-G runs in, through
// kitty's remote control socket. Run runs kitty and waits for it
// (terminal.Run); Getenv finds the socket and window. Tests fake both.
type Terminal struct {
	Run    func(name string, args ...string) error
	Getenv func(string) string
}

func (Terminal) Name() string { return "kitty" }

// Detect matches a kitty window. kitty sets TERM to xterm-kitty; a terminal
// started from kitty keeps KITTY_WINDOW_ID but sets its own TERM, and must not
// open tabs in that kitty. Without a socket it still matches, so enter
// explains what to turn on instead of resuming in place.
func (Terminal) Detect(getenv func(string) string) bool {
	return getenv("KITTY_WINDOW_ID") != "" && getenv("TERM") == "xterm-kitty"
}

func (Terminal) NewTabs() bool { return true }

func (t Terminal) OpenTab(dir, title string, argv []string) error {
	// Without a socket kitty @ talks through this terminal, and the TUI reading
	// the same terminal would swallow kitty's answer.
	socket := t.Getenv("KITTY_LISTEN_ON")
	if socket == "" {
		return errRemoteOff
	}
	return t.Run("kitty", args(socket, t.Getenv("KITTY_WINDOW_ID"), dir, title, argv)...)
}

func args(socket, window, dir, title string, argv []string) []string {
	args := []string{
		"@", "--to", socket, "launch", "--type=tab",
		// The tab joins burrow-G's OS window, not whichever window is active.
		"--next-to=id:" + window,
		"--cwd=" + dir, "--tab-title=" + title, "--",
	}
	return append(args, argv...)
}
