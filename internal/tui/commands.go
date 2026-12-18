package tui

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/handoff"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/terminal"
	"github.com/GunjanPatel359/burrow-G/internal/trash"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/agentlist"
)

// Background jobs. Only these touch the database or the agents' files.

// openTab opens a session in a new terminal tab.
func openTab(term terminal.Terminal, s session.Session, argv []string, lookPath func(string) (string, error)) tea.Cmd {
	return func() tea.Msg {
		if _, err := session.Check(s, argv, lookPath); err != nil {
			return openedMsg{title: s.Title, err: err}
		}
		return openedMsg{title: s.Title, err: term.OpenTab(s.Dir, s.Title, argv)}
	}
}

// refresh re-reads one agent's sessions into the database.
func refresh(store *db.DB, src agents.Source) tea.Cmd {
	return func() tea.Msg {
		return refreshedMsg{agent: src.Name(), err: store.Refresh(src)}
	}
}

// bookmark turns a session's bookmark on or off.
func bookmark(store *db.DB, s session.Session, on bool) tea.Cmd {
	return func() tea.Msg {
		return bookmarkedMsg{s: s, on: on, err: store.SetBookmark(s, on)}
	}
}

// toggleLabel adds a label to a session, or removes it if it has it.
func toggleLabel(store *db.DB, s session.Session, name string) tea.Cmd {
	return func() tea.Msg {
		change, err := store.ToggleLabel(s, name)
		return labeledMsg{s: s, change: change, err: err}
	}
}

// newLabel makes a label no session has yet.
func newLabel(store *db.DB, name string) tea.Cmd {
	return func() tea.Msg {
		return labelMadeMsg{name: name, err: store.CreateLabel(name)}
	}
}

// deleteLabel takes a label off every session and forgets it.
func deleteLabel(store *db.DB, name string) tea.Cmd {
	return func() tea.Msg {
		return labelDeletedMsg{name: name, err: store.DeleteLabel(name)}
	}
}

// export writes a session in the portable format to a new file in dir
// (exportFile).
func export(src agents.Source, s session.Session, dir, version string) tea.Cmd {
	return func() tea.Msg {
		path, err := exportFile(dir, s)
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
// limit, with room for the " (<agent>-<id>)" and counter exportFile adds.
const maxTitleBytes = 100

// exportFile is <dir>/<title> (<agent>-<id>).jsonl, without the title if
// nothing usable is left of it. Agent and full id name one session, so only
// saving the same session again finds the name taken; then " (1)", " (2)"
// and so on are added, so no file is ever overwritten.
func exportFile(dir string, s session.Session) (string, error) {
	if _, err := fileFor(dir, s, ""); err != nil {
		return "", err
	}
	name := "(" + s.Agent + "-" + s.ID + ")"
	if title := fileTitle(s.Title); title != "" {
		name = title + " " + name
	}
	path := filepath.Join(dir, name+".jsonl")
	for n := 1; ; n++ {
		if _, err := os.Lstat(path); err != nil {
			return path, nil
		}
		path = filepath.Join(dir, fmt.Sprintf("%s (%d).jsonl", name, n))
	}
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

// exportSession writes the export of s to path.
func exportSession(src agents.Source, s session.Session, path, version string) (portable.End, error) {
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
func findAgents(sources []agents.Source, lookPath func(string) (string, error)) tea.Cmd {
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
func prepareHandoff(src, target agents.Source, s session.Session, exports, handoffs, version string, here bool) tea.Cmd {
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
func continueInTab(term terminal.Terminal, s session.Session, target string, argv []string) tea.Cmd {
	return func() tea.Msg {
		return continuedMsg{title: s.Title, target: target, err: term.OpenTab(s.Dir, s.Title, argv)}
	}
}

// deleteSession moves s into the trash at dir (spec 0006).
func deleteSession(store *db.DB, dir string, src agents.Source, s session.Session) tea.Cmd {
	return func() tea.Msg {
		return deletedMsg{s: s, err: trash.Delete(store, dir, src, s, time.Now())}
	}
}

// purgeTrashed deletes the given trashed items for good.
func purgeTrashed(store *db.DB, dir string, items []db.Trashed) tea.Cmd {
	return func() tea.Msg {
		pick := map[string]bool{}
		for _, t := range items {
			pick[t.Key()] = true
		}
		err := trash.Empty(store, dir, func(t db.Trashed) bool { return pick[t.Key()] })
		return purgedMsg{n: len(items), err: err}
	}
}

// restoreSession moves t back from the trash at dir into its agent.
func restoreSession(store *db.DB, dir string, src agents.Source, t db.Trashed) tea.Cmd {
	return func() tea.Msg {
		return restoredMsg{t: t, err: trash.Restore(store, dir, src, t)}
	}
}
