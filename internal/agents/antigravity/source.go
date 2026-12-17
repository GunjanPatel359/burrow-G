// Package antigravity reads conversations of Google's Antigravity CLI (agy)
// from its summaries database.
package antigravity

import (
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/helpers"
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
	// of the parent's conversation, like Claude's subagents.
	rows, err := db.Query(`SELECT conversation_id, title, preview, workspace_uris, CAST(last_modified_time AS TEXT)
		FROM conversation_summaries WHERE parent_conversation_id = ''`)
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

// folder is the first local folder in workspace_uris, a JSON list of file:// URIs.
func folder(uris string) string {
	var list []string
	if json.Unmarshal([]byte(uris), &list) != nil {
		return ""
	}
	for _, u := range list {
		if p, err := url.Parse(u); err == nil && p.Scheme == "file" && p.Path != "" {
			return p.Path
		}
	}
	return ""
}

// titleOf takes the first title that is set: the user's /rename, agy's own
// title, then its preview (usually a short summary).
func titleOf(titles ...string) string {
	for _, t := range titles {
		if t = helpers.Truncate(t, 60, "…"); t != "" {
			return t
		}
	}
	return "(untitled)"
}

// renamed is the title /rename keeps in annotations/<id>.pbtxt, as
// title:"…" in protobuf text, not in the summaries database.
func (a Source) renamed(id string) string {
	data, err := os.ReadFile(filepath.Join(a.Home, "annotations", id+".pbtxt"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "title:")
		if !ok {
			continue
		}
		// Protobuf text escapes like Go: \" and octal UTF-8 bytes.
		if t, err := strconv.Unquote(strings.TrimSpace(value)); err == nil {
			return t
		}
	}
	return ""
}

// parseTime reads agy's times, stored as text like
// "2026-12-16 11:54:41.786483235+00:00".
func parseTime(s string) time.Time {
	for _, layout := range []string{"2006-01-02 15:04:05.999999999-07:00", time.RFC3339Nano} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t
		}
	}
	return time.Time{}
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
