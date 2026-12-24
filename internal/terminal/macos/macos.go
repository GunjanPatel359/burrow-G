// Package macos opens sessions in macOS Terminal or iTerm2 through osascript.
package macos

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Terminal opens a session in macOS Terminal or iTerm2 through osascript. Run
// runs osascript and waits for it (terminal.RunPrompt); Getenv finds the app
// and its version. Tests fake both.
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

// OpenTab types the command into the new tab's shell, whose line editor
// takes a control character as a key (ctrl+u wipes the line, newline runs
// it), so a folder or argument holding one is refused.
func (t Terminal) OpenTab(dir, title string, argv []string) error {
	program := t.Getenv("TERM_PROGRAM")
	session := ""
	if program == iterm2 {
		version := t.Getenv("TERM_PROGRAM_VERSION")
		if iterm2TooOld(version) {
			return fmt.Errorf("iTerm2 3 or newer is required (found %s)", version)
		}
		session = itermSessionID(t.Getenv("ITERM_SESSION_ID"))
	}
	for _, s := range append([]string{dir}, argv...) {
		if strings.ContainsFunc(s, unicode.IsControl) {
			return fmt.Errorf("can't open a tab for %q: it holds a control character", s)
		}
	}
	return t.Run("osascript", args(program, session, dir, title, argv)...)
}

// itermSessionID returns the session UUID from ITERM_SESSION_ID (for example
// w0t1p0:UUID), or "" if the value is missing or malformed. The wNtNpN part
// is fixed when the shell starts; only the UUID follows the session.
func itermSessionID(v string) string {
	prefix, id, ok := strings.Cut(v, ":")
	if !ok || !strings.HasPrefix(prefix, "w") || id == "" {
		return ""
	}
	return id
}

// iterm2TooOld reports whether an iTerm2 version is older than 3.0. iTerm2 2.x
// uses a different AppleScript API; an empty or unreadable version is not
// rejected here.
func iterm2TooOld(version string) bool {
	major, _, _ := strings.Cut(strings.TrimSpace(version), ".")
	n, err := strconv.Atoi(major)
	return err == nil && n < 3
}

func args(program, session, dir, title string, argv []string) []string {
	if program == iterm2 {
		return []string{"-e", itermScript(command(dir, argv), title, session)}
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

// terminalScript uses do script, which has no option for a tab: it opens a new
// window, or a tab in the front window when macOS prefers tabs. It returns the
// new tab, so the title can be set.
func terminalScript(cmd, title string) string {
	return `tell application "Terminal"
	activate
	set newTab to do script ` + quote(cmd) + `
	set custom title of newTab to ` + quote(title) + `
	set title displays custom title of newTab to true
end tell`
}

// itermScript creates a tab in the window that holds burrow-G's session and
// types the command into its shell; the session name is the tab title. It starts
// from the current window and switches to the window with the UUID from
// ITERM_SESSION_ID when there is one, because the current window can be another
// iTerm2 window. If the UUID matches no session, it stays on the current window.
// "create tab … command" can't be used: iTerm2 runs that without a shell, so cd
// and && would fail. It uses the iTerm2 3.0 AppleScript syntax; OpenTab rejects
// iTerm2 2.x first. AppleScript can set the session name but cannot lock it, so a
// program in the tab can change the title later.
func itermScript(cmd, title, session string) string {
	win := "current window"
	find := ""
	if session != "" {
		win = "targetWin"
		find = `
	set targetWin to current window
	repeat with w in windows
		repeat with t in tabs of w
			repeat with s in sessions of t
				if id of s is ` + quote(session) + ` then set targetWin to contents of w
			end repeat
		end repeat
	end repeat`
	}
	return `tell application id ` + quote(itermID) + `
	activate` + find + `
	set newTab to (create tab with default profile of ` + win + `)
	tell current session of newTab
		set name to ` + quote(title) + `
		write text ` + quote(cmd) + `
	end tell
end tell`
}
