// Package macos opens sessions in new macOS Terminal or iTerm2 tabs.
package macos

import "strings"

// Terminal opens a new tab in macOS Terminal or iTerm2 through osascript. Run
// runs osascript and waits for it (terminal.Run); Getenv finds the app. Tests
// fake both.
type Terminal struct {
	Run    func(name string, args ...string) error
	Getenv func(string) string
}

const (
	appleTerminal = "Apple_Terminal"
	iterm2        = "iTerm.app"
	// itermID is iTerm2's bundle id, which stays the same if the app is renamed.
	itermID = "com.googlecode.iterm2"
)

func (Terminal) Name() string { return "macos" }

// Detect matches macOS Terminal and iTerm2 by TERM_PROGRAM.
func (Terminal) Detect(getenv func(string) string) bool {
	return getenv("TERM_PROGRAM") == appleTerminal || getenv("TERM_PROGRAM") == iterm2
}

func (Terminal) NewTabs() bool { return true }

func (t Terminal) OpenTab(dir, title string, argv []string) error {
	return t.Run("osascript", args(t.Getenv("TERM_PROGRAM"), dir, title, argv)...)
}

func args(program, dir, title string, argv []string) []string {
	if program == iterm2 {
		return []string{"-e", itermScript(command(dir, argv), title)}
	}
	return []string{"-e", terminalScript(command(dir, argv), title)}
}

// command is the shell command the new tab runs: change to the session's
// folder, then replace the shell with the agent.
func command(dir string, argv []string) string {
	parts := []string{"cd --", shellQuote(dir), "&&", "exec"}
	for _, arg := range argv {
		parts = append(parts, shellQuote(arg))
	}
	return strings.Join(parts, " ")
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// quote makes s an AppleScript text literal; escapes are \ \n \r \t and ".
func quote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	return `"` + r.Replace(s) + `"`
}

// terminalScript opens a new Terminal window: do script has no option for a
// tab. It returns the window's tab, so the title can be set.
func terminalScript(cmd, title string) string {
	return `tell application "Terminal"
	activate
	set newTab to do script ` + quote(cmd) + `
	set custom title of newTab to ` + quote(title) + `
	set title displays custom title of newTab to true
end tell`
}

// itermScript creates a tab in the current iTerm2 window and types the command
// into its shell; the session name is the tab title. "create tab … command"
// can't be used: iTerm2 runs that without a shell, so cd and && would fail. It
// uses the iTerm2 3.0 AppleScript syntax; older iTerm 2.x uses a different one.
func itermScript(cmd, title string) string {
	return `tell application id ` + quote(itermID) + `
	activate
	tell current window
		set newTab to (create tab with default profile)
		tell current session of newTab
			set name to ` + quote(title) + `
			write text ` + quote(cmd) + `
		end tell
	end tell
end tell`
}
