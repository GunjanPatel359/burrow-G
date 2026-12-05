package tui

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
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

// bookmark turns a session's bookmark on or off.
func bookmark(store *db.DB, s session.Session, on bool) tea.Cmd {
	return func() tea.Msg {
		return bookmarkedMsg{s: s, on: on, err: store.SetBookmark(s, on)}
	}
}

// export writes a session in the portable format to a new file in dir,
// named by exportName. An earlier file is never replaced (writeNew).
func export(src session.Source, s session.Session, dir, version string) tea.Cmd {
	return func() tea.Msg {
		name, err := exportName(s)
		path := ""
		if err == nil {
			path, err = writeNew(dir, name, ".jsonl", exportTo(src, s, version))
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
// limit, with room for the " (<agent>-<id>)" exportName adds and a counter.
const maxTitleBytes = 100

// exportName is "<title> (<agent>-<id>)", or "(<agent>-<id>)" when the
// title leaves nothing usable. Agent and full id name one session, so two
// sessions never share a name.
func exportName(s session.Session) (string, error) {
	if _, err := fileFor("", s, ""); err != nil {
		return "", err
	}
	tag := "(" + s.Agent + "-" + s.ID + ")"
	if title := fileTitle(s.Title); title != "" {
		return title + " " + tag, nil
	}
	return tag, nil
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

// exportTo returns a write func that exports s in the portable format.
func exportTo(src session.Source, s session.Session, version string) func(io.Writer) error {
	return func(f io.Writer) error {
		w := portable.NewWriter(f, version)
		if err := src.Export(s, w); err != nil {
			return err
		}
		_, err := w.Close()
		return err
	}
}

// writePrivate writes path, readable only by its owner, in its folder
// (mode 700). It renames a whole temp file into place, so path is never half
// written and a failed rewrite keeps the old one.
func writePrivate(path string, write func(io.Writer) error) error {
	tmp, err := writeTemp(filepath.Dir(path), filepath.Base(path), write)
	if err != nil {
		return err
	}
	defer os.Remove(tmp) // a no-op once renamed
	return os.Rename(tmp, path)
}

// writeNew writes <dir>/<name><ext>, or "<name> (1)<ext>", "(2)" and on when
// that is taken, and returns the path. A hard link puts the file in place
// only if the name is free, so nothing is replaced, even by two saves at
// once.
func writeNew(dir, name, ext string, write func(io.Writer) error) (string, error) {
	tmp, err := writeTemp(dir, name+ext, write)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	for n := 0; ; n++ {
		path := filepath.Join(dir, name+ext)
		if n > 0 {
			path = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", name, n, ext))
		}
		err := os.Link(tmp, path)
		if err == nil {
			return path, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
}

// writeTemp writes a hidden temp file (mode 600) named after base in dir,
// which it makes mode 700, and returns its path for the caller to move into
// place.
func writeTemp(dir, base string, write func(io.Writer) error) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "."+base+".*")
	if err != nil {
		return "", err
	}
	err = write(tmp)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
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
		if err := writePrivate(export, exportTo(src, s, version)); err != nil {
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
