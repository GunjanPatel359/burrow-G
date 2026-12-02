// Package launch opens a command in a new terminal tab.
// Each terminal lives in its own file (gnome.go, tmux.go, …) with its own
// detection; add one by writing its file and listing it in detectors.
package launch

// Terminal can open a command in a new tab.
type Terminal interface {
	Name() string
	OpenTab(dir, title string, argv []string) error
}

// detector reports whether burrow-G runs in its terminal. A match with a nil
// Terminal means "here, but no tabs" and ends the search.
type detector func(getenv func(string) string) (Terminal, bool)

// detectors in the order Detect tries them.
var detectors = []detector{
	detectTmux, // first: tmux runs inside the other terminals and IDEs
	detectIDE,  // before GNOME: an IDE started from GNOME inherits its variables
	detectGnome,
}

// Detect returns the terminal we are running in, or nil if it is not supported.
func Detect(getenv func(string) string) Terminal {
	for _, detect := range detectors {
		if term, ok := detect(getenv); ok {
			return term
		}
	}
	return nil
}

// detectIDE matches IDE terminals (GoLand: JetBrains-JediTerm). They can't
// open tabs, and the GNOME variables they inherit would open tabs in GNOME.
func detectIDE(getenv func(string) string) (Terminal, bool) {
	return nil, getenv("TERMINAL_EMULATOR") != ""
}
