package claude

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Source reads sessions from Home, usually ~/.claude.
type Source struct {
	Home string
}

func (Source) Name() string { return "claude" }

func (c Source) List() ([]session.Session, error) {
	if _, err := os.Stat(filepath.Join(c.Home, "projects")); os.IsNotExist(err) {
		return nil, agents.ErrMissing
	}
	files, err := filepath.Glob(filepath.Join(agents.GlobEscape(c.Home), "projects", "*", "*.jsonl"))
	if err != nil {
		return nil, err
	}

	var list []session.Session
	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		title, cwd, err := parseFile(path)
		if err != nil || cwd == "" {
			continue
		}
		list = append(list, session.Session{
			Agent:    "claude",
			ID:       strings.TrimSuffix(filepath.Base(path), ".jsonl"),
			Title:    title,
			Dir:      cwd,
			LastUsed: info.ModTime(),
		})
	}
	return list, nil
}

func (Source) ResumeCommand(s session.Session) []string {
	return []string{"claude", "--resume", s.ID}
}

func (Source) StartCommand(prompt string) []string {
	return []string{"claude", prompt}
}

// Trash moves every copy of the session's .jsonl and the session's own
// folders that exist into dir, in the same layout. history.jsonl is every
// session's and stays.
func (c Source) Trash(s session.Session, dir string) error {
	copies, err := c.sessionCopies(s.ID)
	if err != nil {
		return err
	}
	var paths []string
	for _, path := range copies { // one id can sit under two project folders (#37)
		main, err := filepath.Rel(c.Home, path)
		if err != nil {
			return err
		}
		paths = append(paths, main, strings.TrimSuffix(main, ".jsonl")) // its subagents, tool results, /rename title
	}
	paths = append(paths, filepath.Join("file-history", s.ID), filepath.Join("session-env", s.ID)) // rewind checkpoints, environment
	var found []string
	for _, p := range paths {
		if _, err := os.Lstat(filepath.Join(c.Home, p)); err == nil {
			found = append(found, p)
		}
	}
	return agents.Move(c.Home, dir, found)
}

// Restore finds the session in dir the way it does at home, and moves it back.
func (c Source) Restore(s session.Session, dir string) error {
	copies, err := Source{Home: dir}.sessionCopies(s.ID)
	if err != nil {
		return err
	}
	var paths []string
	for _, path := range copies { // one id can sit under two project folders (#37)
		main, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		paths = append(paths, main, strings.TrimSuffix(main, ".jsonl")) // its subagents, tool results, /rename title
	}
	paths = append(paths, filepath.Join("file-history", s.ID), filepath.Join("session-env", s.ID)) // rewind checkpoints, environment
	var found []string
	for _, p := range paths {
		if _, err := os.Lstat(filepath.Join(dir, p)); err == nil {
			found = append(found, p)
		}
	}
	return agents.Move(dir, c.Home, found)
}

// Export reads the session's JSONL file itself: Claude has no structured
// export of its own (/export saves the terminal view). The reader is in
// export.go.
func (c Source) Export(s session.Session, w *portable.Writer) error {
	copies, err := c.sessionCopies(s.ID)
	if err != nil {
		return err
	}
	path := copies[0]
	title, cwd, err := parseFile(path)
	if err != nil {
		return err
	}
	live, meta, err := liveLines(path)
	if err != nil {
		return err
	}
	if err := w.Header(portable.Header{
		Agent: "claude", ID: s.ID, Title: title, Dir: cwd,
		Created: meta.created, Updated: meta.updated,
	}); err != nil {
		return err
	}
	return writeRecords(path, live, w)
}
