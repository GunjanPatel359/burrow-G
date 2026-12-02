package tui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/handoff"
	"github.com/GunjanPatel359/burrow-G/internal/launch"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/agentlist"
)

// Background jobs. Only these touch the database or the agents' files.

// openTab opens a session in a new terminal tab.
func openTab(term launch.Terminal, s session.Session, argv []string) tea.Cmd {
	return func() tea.Msg {
		if err := session.CheckDir(s); err != nil {
			return openedMsg{title: s.Title, err: err}
		}
		return openedMsg{title: s.Title, err: term.OpenTab(s.Dir, s.Title, argv)}
	}
}

// refresh re-reads one agent's sessions into the database.
func refresh(store *db.DB, src session.Source) tea.Cmd {
	return func() tea.Msg {
		return refreshedMsg{agent: src.Name(), err: store.Refresh(src)}
	}
}

// checkDirs stats each of an agent's session folders once, so drawing the
// list never touches the disk.
func checkDirs(store *db.DB, agent string) tea.Cmd {
	return func() tea.Msg {
		rows, err := store.List(agent)
		missing := map[string]bool{}
		for _, s := range rows {
			if session.CheckDir(s) != nil {
				missing[s.Key()] = true
			}
		}
		return checkedMsg{agent: agent, missing: missing, err: err}
	}
}

// bookmark turns a session's bookmark on or off.
func bookmark(store *db.DB, s session.Session, on bool) tea.Cmd {
	return func() tea.Msg {
		return bookmarkedMsg{s: s, on: on, err: store.SetBookmark(s, on)}
	}
}

// export writes a session in the portable format to <dir>/<title>.jsonl
// (titledFile).
func export(src session.Source, s session.Session, dir, version string) tea.Cmd {
	return func() tea.Msg {
		path, err := titledFile(dir, s, ".jsonl")
		if err == nil {
			_, err = exportSession(src, s, path, version)
		}
		return exportedMsg{agent: s.Agent, title: s.Title, path: path, err: err}
	}
}

// fileFor is <dir>/<agent>-<id><ext>. Ids come from agents' own files, so
// one that isn't a plain name is refused rather than allowed to lead out of
// dir.
func fileFor(dir string, s session.Session, ext string) (string, error) {
	name := s.Agent + "-" + s.ID
	if s.ID == "" || s.ID == "." || s.ID == ".." || strings.ContainsAny(name, "/\\\x00") {
		return "", fmt.Errorf("session id %q can't be a file name", s.ID)
	}
	return filepath.Join(dir, name+ext), nil
}

// maxTitleBytes keeps a file name made from a title well under the 255-byte
// limit, with room for the " (<agent>-<id>)" a clash adds.
const maxTitleBytes = 100

// titledFile is <dir>/<title><ext>, so a saved session is found by its
// name. A title that leaves nothing usable falls back to fileFor's
// <agent>-<id>. A file of that name that holds another session, or isn't a
// burrow-G export, is never overwritten: the agent and a short id are added.
func titledFile(dir string, s session.Session, ext string) (string, error) {
	fallback, err := fileFor(dir, s, ext)
	if err != nil {
		return "", err
	}
	name := fileTitle(s.Title)
	if name == "" {
		return fallback, nil
	}
	path := filepath.Join(dir, name+ext)
	if !holdsOther(path, s) {
		return path, nil
	}
	id := s.ID
	if len(id) > 8 {
		id = id[:8]
	}
	return filepath.Join(dir, fmt.Sprintf("%s (%s-%s)%s", name, s.Agent, id, ext)), nil
}

// fileTitle makes a title safe as a file name: path separators and control
// characters become spaces, runs of spaces become one, and leading or
// trailing dots go, so the name is never hidden, "." or "..".
func fileTitle(title string) string {
	clean := strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || unicode.IsControl(r) {
			return ' '
		}
		return r
	}, title)
	name := strings.Trim(strings.Join(strings.Fields(clean), " "), ". ")
	for len(name) > maxTitleBytes {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	return strings.TrimRight(name, ". ")
}

// holdsOther reports whether path is there and is anything but an earlier
// export of s.
func holdsOther(path string, s session.Session) bool {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return false
	}
	if err != nil {
		return true
	}
	defer f.Close()
	r, err := portable.NewReader(f)
	return err != nil || r.Header().Agent != s.Agent || r.Header().ID != s.ID
}

// exportSession writes the export of s to path.
func exportSession(src session.Source, s session.Session, path, version string) (portable.End, error) {
	var end portable.End
	err := writePrivate(path, func(f io.Writer) error {
		w := portable.NewWriter(f, version)
		if err := src.Export(s, w); err != nil {
			return err
		}
		var err error
		end, err = w.Close()
		return err
	})
	return end, err
}

// writePrivate writes path, readable only by its owner, in its folder
// (mode 700). It writes a hidden temp file beside it and renames it into
// place only once write succeeded, so path is always whole: a failure,
// a quit midway or two writes at once never leave half a file, and a
// failed rewrite keeps the old one.
func writePrivate(path string, write func(io.Writer) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*") // mode 600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	err = write(tmp)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// findAgents looks up which agents can be started: the first word of each
// one's StartCommand on PATH.
func findAgents(sources []session.Source, lookPath func(string) (string, error)) tea.Cmd {
	return func() tea.Msg {
		var names []string
		for _, src := range sources {
			if _, err := lookPath(src.StartCommand("")[0]); err == nil {
				names = append(names, src.Name())
			}
		}
		return agentsFoundMsg{names: names}
	}
}

// prepareHandoff prepares continuing s in target: the folder is checked
// first, so nothing is written for a session that can't be continued; then
// the export and the handoff file (spec 0004, section 2).
func prepareHandoff(src, target session.Source, s session.Session, exports, handoffs, version string, here bool) tea.Cmd {
	return func() tea.Msg {
		fail := func(err error) tea.Msg { return handedOffMsg{s: s, target: target.Name(), err: err} }
		if err := session.CheckDir(s); err != nil {
			return fail(err)
		}
		export, err := fileFor(exports, s, ".jsonl")
		if err != nil {
			return fail(err)
		}
		if _, err := exportSession(src, s, export, version); err != nil {
			return fail(err)
		}
		path, err := fileFor(handoffs, s, ".md")
		if err != nil {
			return fail(err)
		}
		agent := agentlist.DisplayName(s.Agent)
		if err := writeHandoff(export, path, agent); err != nil {
			return fail(err)
		}
		argv := target.StartCommand(handoff.Prompt(path, agent, s.Title))
		return handedOffMsg{s: s, target: target.Name(), argv: argv, here: here}
	}
}

// writeHandoff renders the export at from into path, through writePrivate
// like an export.
func writeHandoff(from, path, agent string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	r, err := portable.NewReader(in)
	if err != nil {
		return err
	}
	return writePrivate(path, func(out io.Writer) error {
		return handoff.Render(r, handoff.Options{Agent: agent, Record: from}, out)
	})
}

// continueInTab starts the target agent in a new terminal tab.
func continueInTab(term launch.Terminal, s session.Session, target string, argv []string) tea.Cmd {
	return func() tea.Msg {
		return continuedMsg{title: s.Title, target: target, err: term.OpenTab(s.Dir, s.Title, argv)}
	}
}
