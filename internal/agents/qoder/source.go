package qoder

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Source reads sessions from Home, usually ~/.qoder.
type Source struct {
	Home string
}

func (Source) Name() string { return "qoder" }

func (q Source) List() ([]session.Session, error) {
	if _, err := os.Stat(filepath.Join(q.Home, "projects")); os.IsNotExist(err) {
		return nil, agents.ErrMissing
	}
	files, err := filepath.Glob(filepath.Join(agents.GlobEscape(q.Home), "projects", "*", "*.jsonl"))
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
			Agent:    "qoder",
			ID:       strings.TrimSuffix(filepath.Base(path), ".jsonl"),
			Title:    title,
			Dir:      cwd,
			LastUsed: info.ModTime(),
		})
	}
	return list, nil
}

func (Source) ResumeCommand(s session.Session) []string {
	return []string{"qodercli", "--resume", s.ID}
}

func (Source) StartCommand(prompt string) []string {
	return []string{"qodercli", "-i", prompt}
}

// Trash moves every copy of the session's .jsonl and the session's own
// folders that exist into dir, in the same layout. history.jsonl is every
// session's and stays.
func (q Source) Trash(s session.Session, dir string) error {
	copies, err := q.sessionCopies(s.ID)
	if err != nil {
		return err
	}
	var paths []string
	for _, path := range copies { // one id can sit under two project folders (#37)
		main, err := filepath.Rel(q.Home, path)
		if err != nil {
			return err
		}
		paths = append(paths, main, strings.TrimSuffix(main, ".jsonl")) // its subagents, tool results, /rename title
	}
	paths = append(paths, filepath.Join("file-history", s.ID), filepath.Join("session-env", s.ID), filepath.Join("tasks", s.ID)) // rewind checkpoints, environment
	var found []string
	for _, p := range paths {
		if _, err := os.Lstat(filepath.Join(q.Home, p)); err == nil {
			found = append(found, p)
		}
	}
	return agents.Move(q.Home, dir, found)
}

// Restore finds the session in dir the way it does at home, and moves it back.
func (q Source) Restore(s session.Session, dir string) error {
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
	paths = append(paths, filepath.Join("file-history", s.ID), filepath.Join("session-env", s.ID), filepath.Join("tasks", s.ID)) // rewind checkpoints, environment
	var found []string
	for _, p := range paths {
		if _, err := os.Lstat(filepath.Join(dir, p)); err == nil {
			found = append(found, p)
		}
	}
	return agents.Move(dir, q.Home, found)
}

// Export reads the session's JSONL file itself: Qoder has no export
// command. The reader is in export.go.
func (q Source) Export(s session.Session, w *portable.Writer) error {
	copies, err := q.sessionCopies(s.ID)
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
		Agent: "qoder", ID: s.ID, Title: title, Dir: cwd,
		Created: meta.created, Updated: meta.updated,
	}); err != nil {
		return err
	}
	return writeRecords(path, live, w)
}
