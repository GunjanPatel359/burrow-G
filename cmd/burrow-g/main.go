package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/agents/antigravity"
	"github.com/GunjanPatel359/burrow-G/internal/agents/claude"
	"github.com/GunjanPatel359/burrow-G/internal/agents/codex"
	"github.com/GunjanPatel359/burrow-G/internal/agents/copilot"
	"github.com/GunjanPatel359/burrow-G/internal/agents/freebuff"
	"github.com/GunjanPatel359/burrow-G/internal/agents/opencode"
	"github.com/GunjanPatel359/burrow-G/internal/agents/qoder"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/helpers"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/terminal"
	"github.com/GunjanPatel359/burrow-G/internal/terminal/gnome"
	"github.com/GunjanPatel359/burrow-G/internal/terminal/kitty"
	"github.com/GunjanPatel359/burrow-G/internal/terminal/konsole"
	"github.com/GunjanPatel359/burrow-G/internal/terminal/macos"
	"github.com/GunjanPatel359/burrow-G/internal/terminal/tmux"
	"github.com/GunjanPatel359/burrow-G/internal/terminal/wezterm"
	"github.com/GunjanPatel359/burrow-G/internal/trash"
	"github.com/GunjanPatel359/burrow-G/internal/tui"
)

// terminals in the order terminal.Detect tries them.
var terminals = []terminal.Terminal{
	tmux.Terminal{Run: terminal.Run}, // first: tmux runs inside the other terminals and IDEs
	terminal.Plain{},                 // ssh, screen, IDEs: they inherit the terminal's variables
	kitty.Terminal{Run: terminal.Run, Getenv: os.Getenv},
	wezterm.Terminal{Output: terminal.Output, Getenv: os.Getenv, LookPath: exec.LookPath},
	konsole.Terminal{Run: terminal.Start, Getenv: os.Getenv, LookPath: exec.LookPath},
	gnome.Terminal{Run: terminal.Start},
	macos.Terminal{Run: terminal.RunPrompt, Getenv: os.Getenv}, // last: Terminal and iTerm2 pass TERM_PROGRAM to programs started from them
}

func main() {
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return
	case "version", "-v", "--version":
		fmt.Println(versionString())
		return
	case "setup-sudo":
		if err := runSetupSudo(); err != nil {
			fail(err)
		}
		return
	case "":
	case "list":
		if len(os.Args) > 3 || len(os.Args) == 3 && os.Args[2] != "--json" && os.Args[2] != "--stats" {
			fmt.Fprintln(os.Stderr, "usage: burrow-g list [--json | --stats]")
			os.Exit(2)
		}
	case "resume":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: burrow-g resume <id>")
			os.Exit(2)
		}
	case "export":
		if _, _, ok := parseExport(os.Args[2:]); !ok {
			fmt.Fprintln(os.Stderr, "usage: burrow-g export <id> [-o file]")
			os.Exit(2)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		printUsage(os.Stderr)
		os.Exit(2)
	}

	sudoUser := os.Getenv("SUDO_USER")
	home, err := homeDir(sudoUser, user.Current, os.UserHomeDir)
	if err != nil {
		fail(err)
	}
	if sudoUser != "" {
		os.Setenv("HOME", home) // agents we resume must use root's folders too
		// The caller's relocated folders aren't root's.
		for _, k := range []string{"CLAUDE_CONFIG_DIR", "CODEX_HOME", "XDG_DATA_HOME"} {
			os.Unsetenv(k)
		}
	}

	sources := agentSources(os.Getenv, home)

	store, err := db.Open(filepath.Join(helpers.DataDir(home), "sessions.db"), version)
	if err != nil {
		fail(err)
	}
	defer store.Close()
	// Every start, not on a timer: items wait past 30 days, never go early.
	if err := trash.Expire(store, filepath.Join(helpers.DataDir(home), "trash"), time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "burrow-g: emptying old trash:", err)
	}

	switch cmd {
	case "list":
		list := refreshAll(store, sources, os.Stderr)
		session.Sort(list, func(s session.Session) bool { return s.Bookmarked })
		if len(os.Args) == 3 && os.Args[2] == "--stats" {
			printStats(os.Stdout, list, time.Now())
			return
		}
		if len(os.Args) == 3 { // --json, checked above
			if err := printJSON(os.Stdout, list); err != nil {
				fail(err)
			}
			return
		}
		printList(os.Stdout, list, home, time.Now())

	case "resume":
		s, src, err := pickSession(store, sources, os.Args[2])
		if err != nil {
			fail(err)
		}
		store.Close()
		fail(sudoHint(session.Resume(s, src.ResumeCommand(s)), sudoUser))

	case "export":
		id, out, _ := parseExport(os.Args[2:])
		s, src, err := pickSession(store, sources, id)
		if err != nil {
			fail(err)
		}
		if out == "" {
			err = exportTo(os.Stdout, src, s)
		} else {
			err = exportToFile(out, src, s)
		}
		if err != nil {
			fail(err)
		}

	default:
		term := terminal.Detect(terminals, os.Getenv)
		if sudoUser != "" {
			term = terminal.Plain{} // a root terminal can't open tabs in the user's desktop
		}
		l, err := tui.Run(store, sources, home, term, version)
		if err != nil {
			fail(err)
		}
		if l == nil {
			return
		}
		store.Close()
		fail(sudoHint(session.Resume(session.Session{Dir: l.Dir, Title: l.Title}, l.Argv), sudoUser))
	}
}

// fail prints err and exits. session.Resume only returns on error, so it ends there too.
func fail(err error) {
	fmt.Fprintln(os.Stderr, "burrow-g:", err)
	os.Exit(1)
}

// agentSources lists the agents' folders, following the variables the agents
// themselves read to relocate them. A relative value is ignored: it would
// depend on the folder burrow-G runs in. burrow-G's own data stays in
// ~/.local/share/burrow-g whatever XDG_DATA_HOME says, so bookmarks and the
// trash don't move.
func agentSources(getenv func(string) string, home string) []agents.Source {
	dir := func(env, def string) string {
		if d := getenv(env); filepath.IsAbs(d) {
			return d
		}
		return filepath.Join(home, def)
	}
	return []agents.Source{
		claude.Source{Home: dir("CLAUDE_CONFIG_DIR", ".claude")},
		qoder.Source{Home: filepath.Join(home, ".qoder")},
		opencode.Source{DBPath: filepath.Join(dir("XDG_DATA_HOME", ".local/share"), "opencode", "opencode.db"), Run: opencode.Exec},
		copilot.Source{DBPath: filepath.Join(home, ".copilot", "session-store.db")},
		codex.Source{Home: dir("CODEX_HOME", ".codex")},
		freebuff.Source{Home: filepath.Join(home, ".config", "manicode")},
		antigravity.Source{Home: filepath.Join(home, ".gemini", "antigravity-cli")},
	}
}
