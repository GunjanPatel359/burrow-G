// Package copilot reads GitHub Copilot CLI sessions from its SQLite database.
package copilot

import (
	"database/sql"
	"os"
	"time"

	_ "modernc.org/sqlite"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Source reads sessions from DBPath, usually ~/.copilot/session-store.db.
type Source struct {
	DBPath string
}

func (Source) Name() string { return "copilot" }

func (c Source) List() ([]session.Session, error) {
	if _, err := os.Stat(c.DBPath); os.IsNotExist(err) {
		return nil, agents.ErrMissing
	} else if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", agents.ReadOnlyDSN(c.DBPath))
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// A row with no folder can't be resumed, so it is skipped, not the
	// whole list; other NULLs read as empty.
	rows, err := db.Query(`SELECT id, cwd, COALESCE(summary, ''), COALESCE(updated_at, '') FROM sessions WHERE cwd != ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []session.Session
	for rows.Next() {
		var id, cwd, title, updated string
		if err := rows.Scan(&id, &cwd, &title, &updated); err != nil {
			return nil, err
		}
		if title == "" {
			title = "(untitled)"
		}
		lastUsed, _ := time.Parse(time.RFC3339Nano, updated)

		list = append(list, session.Session{
			Agent:    "copilot",
			ID:       id,
			Title:    title,
			Dir:      cwd,
			LastUsed: lastUsed,
		})
	}
	return list, rows.Err()
}

func (Source) ResumeCommand(s session.Session) []string {
	return []string{"copilot", "--resume", s.ID}
}

func (Source) StartCommand(prompt string) []string {
	return []string{"copilot", "-i", prompt}
}

// Trash and Restore: sessions are rows in the agent's database. Not done yet.
func (Source) Trash(session.Session, string) error   { return agents.ErrUnsupported }
func (Source) Restore(session.Session, string) error { return agents.ErrUnsupported }

// Export reads the session's event log itself: Copilot has no export
// command. The reader is in export.go.
func (c Source) Export(s session.Session, w *portable.Writer) error {
	path, err := c.eventsFile(s.ID)
	if err != nil {
		return err
	}
	h, err := c.header(s.ID)
	if err != nil {
		return err
	}
	if h.Created, h.Updated, err = times(path); err != nil {
		return err
	}
	if err := w.Header(h); err != nil {
		return err
	}
	return writeEvents(path, w)
}
