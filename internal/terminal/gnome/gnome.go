// Package gnome opens sessions in new GNOME Terminal tabs.
package gnome

// Terminal opens a new tab in GNOME Terminal. Run starts gnome-terminal
// (terminal.Start); tests fake it.
type Terminal struct {
	Run func(name string, args ...string) error
}

func (Terminal) Name() string { return "gnome-terminal" }

func (Terminal) Detect(getenv func(string) string) bool {
	return getenv("GNOME_TERMINAL_SCREEN") != "" || getenv("GNOME_TERMINAL_SERVICE") != ""
}

func (Terminal) NewTabs() bool { return true }

func (t Terminal) OpenTab(dir, title string, argv []string) error {
	return t.Run("gnome-terminal", args(dir, title, argv)...)
}

func args(dir, title string, argv []string) []string {
	args := []string{"--tab", "--title=" + title, "--working-directory=" + dir, "--"}
	return append(args, argv...)
}
