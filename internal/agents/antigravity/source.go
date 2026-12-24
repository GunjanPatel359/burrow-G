// Package antigravity reads conversations of Google's Antigravity CLI (agy)
// from its summaries database.
package antigravity

import (
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Source reads conversations from Home, usually ~/.gemini/antigravity-cli.
// Each conversation is conversations/<id>.db; conversation_summaries.db
// indexes them all with title, folder and time.
type Source struct {
	Home string
}

func (Source) Name() string { return "antigravity" }

func (a Source) List() ([]session.Session, error) {
	path := filepath.Join(a.Home, "conversation_summaries.db")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, agents.ErrMissing
	} else if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", agents.ReadOnlyDSN(path))
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// Child conversations (agy's helper agents) have a parent; they are part
	// of the parent's conversation, like Claude's subagents. One opened
	// but never used is dated year 1 and has nothing to resume.
	rows, err := db.Query(`SELECT conversation_id, title, preview, workspace_uris, CAST(last_modified_time AS TEXT)
		FROM conversation_summaries WHERE parent_conversation_id = '' AND last_modified_time NOT LIKE '0001-01-01%'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []session.Session
	for rows.Next() {
		var id, title, preview, uris, modified string
		if err := rows.Scan(&id, &title, &preview, &uris, &modified); err != nil {
			return nil, err
		}
		dir := folder(uris)
		if dir == "" {
			continue // no local folder to resume in
		}
		// A row can outlive its conversation file; agy couldn't resume it.
		if _, err := os.Stat(filepath.Join(a.Home, "conversations", id+".db")); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err // an unreadable folder isn't an empty one
		}
		list = append(list, session.Session{
			Agent:    "antigravity",
			ID:       id,
			Title:    titleOf(a.renamed(id), title, preview),
			Dir:      dir,
			LastUsed: parseTime(modified),
		})
	}
	return list, rows.Err()
}

func (Source) ResumeCommand(s session.Session) []string {
	return []string{"agy", "--conversation", s.ID}
}

func (Source) StartCommand(prompt string) []string {
	return []string{"agy", "--prompt-interactive", prompt}
}

// Trash moves the conversation into dir with its child conversations (agy's
// helper agents) and the files agy keeps for each (see files). The shared
// summaries database isn't touched: agy itself drops the row of a
// conversation whose file is gone on its next start, and adds it back once
// the file returns. So after a restore, a refresh lists the conversation
// again only once agy has started, if it started while it was in the trash.
func (a Source) Trash(s session.Session, dir string) error {
	if _, err := a.conversationFile(s.ID); err != nil {
		return err
	}
	kids, err := a.children(s.ID)
	if err != nil {
		return err
	}
	paths, err := a.files(append([]string{s.ID}, kids...))
	if err != nil {
		return err
	}
	return agents.Move(a.Home, dir, paths)
}

// Restore moves back what Trash put in dir: the conversation and the child
// conversations beside it there, which the summaries database at home may
// no longer list.
func (a Source) Restore(s session.Session, dir string) error {
	trashed := Source{Home: dir}
	if _, err := trashed.conversationFile(s.ID); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(dir, "conversations"))
	if err != nil {
		return err
	}
	ids := []string{s.ID}
	for _, e := range entries {
		if id, ok := strings.CutSuffix(e.Name(), ".db"); ok && id != s.ID {
			ids = append(ids, id)
		}
	}
	paths, err := trashed.files(ids)
	if err != nil {
		return err
	}
	return agents.Move(dir, a.Home, paths)
}

// Export reads the conversation's own database: agy has no export command.
// The reader is in export.go.
func (a Source) Export(s session.Session, w *portable.Writer) error {
	path, err := a.conversationFile(s.ID)
	if err != nil {
		return err
	}
	h, err := a.header(s.ID)
	if err != nil {
		return err
	}
	// The header comes first but its times come from the steps, so they are
	// read twice; the first pass only looks at each step's time.
	if err := a.eachStep(path, func(_ int, s step) {
		if !s.at.IsZero() {
			if h.Created.IsZero() {
				h.Created = s.at
			}
			h.Updated = s.at
		}
	}); err != nil {
		return err
	}
	if err := w.Header(h); err != nil {
		return err
	}
	return a.writeSteps(path, s.ID, w)
}
