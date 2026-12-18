// Package antigravity reads conversations of Google's Antigravity CLI (agy)
// from its summaries database.
package antigravity

import (
	"database/sql"
	"os"
	"path/filepath"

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
	rows, err := db.Query(`SELECT conversation_id, COALESCE(title, ''), COALESCE(preview, ''), COALESCE(workspace_uris, ''), CAST(last_modified_time AS TEXT)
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
		if _, err := os.Stat(filepath.Join(a.Home, "conversations", id+".db")); err != nil {
			continue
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

// Trash and Restore: each conversation's row in the shared summaries
// database would stay behind. Not done yet.
func (Source) Trash(session.Session, string) error   { return agents.ErrUnsupported }
func (Source) Restore(session.Session, string) error { return agents.ErrUnsupported }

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
