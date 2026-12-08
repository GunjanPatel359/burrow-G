// Package kitty opens sessions in new kitty tabs.
package kitty

import "errors"

// errRemoteOff points to the README's kitty.conf lines; they don't fit in the
// status line.
var errRemoteOff = errors.New("kitty: new tabs need remote control over a socket (see README)")

// Terminal opens a new tab in the kitty window burrow-G runs in, through
// kitty's remote control socket. Run runs kitty and waits for it
// (terminal.Run); Getenv finds the socket and PATH. Tests fake both.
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
	return t.Run("kitty", args(socket, t.Getenv("PATH"), dir, title, argv)...)
}

// The tab opens in kitty's active window: burrow-G's, as enter was just
// pressed there (--next-to would need kitty 0.40). It gets burrow-G's PATH,
// where the agent was found, not kitty's own, which may lack it.
func args(socket, path, dir, title string, argv []string) []string {
	args := []string{
		"@", "--to", socket, "launch", "--type=tab", "--env=PATH=" + path,
		"--cwd=" + dir, "--tab-title=" + title, "--",
	}
	return append(args, argv...)
}
