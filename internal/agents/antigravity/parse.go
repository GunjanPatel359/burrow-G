package antigravity

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/helpers"
)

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

// children lists the conversations agy's helper agents started under id, and
// theirs, from the summaries database. One whose file is gone, or whose id
// could leave the folder, is left out.
func (a Source) children(id string) ([]string, error) {
	path := filepath.Join(a.Home, "conversation_summaries.db")
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	db, err := sql.Open("sqlite", agents.ReadOnlyDSN(path))
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// UNION, not UNION ALL, so a row that is its own ancestor ends the walk.
	rows, err := db.Query(`WITH RECURSIVE kids(id) AS (
			SELECT conversation_id FROM conversation_summaries WHERE parent_conversation_id = ?
			UNION SELECT c.conversation_id FROM conversation_summaries c JOIN kids ON c.parent_conversation_id = kids.id)
		SELECT id FROM kids WHERE id IS NOT NULL AND id <> ?`, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var kid string
		if err := rows.Scan(&kid); err != nil {
			return nil, err
		}
		if _, err := a.conversationFile(kid); err == nil {
			ids = append(ids, kid)
		}
	}
	return ids, rows.Err()
}

// files lists what agy keeps under Home for each of the conversations ids,
// relative to Home and the first conversation's database first: the
// database with its -wal and -shm, brain/<id>/ (uploaded files, long tool
// outputs), the /rename title in annotations/<id>.pbtxt, and the copies in
// conversations_precompact/ from before a compaction. Only those that exist.
func (a Source) files(ids []string) ([]string, error) {
	precompact, err := os.ReadDir(filepath.Join(a.Home, "conversations_precompact"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var found []string
	for _, id := range ids {
		db := filepath.Join("conversations", id+".db")
		paths := []string{db, db + "-wal", db + "-shm", filepath.Join("brain", id), filepath.Join("annotations", id+".pbtxt")}
		for _, e := range precompact {
			if rest, ok := strings.CutPrefix(e.Name(), id); ok && (rest == "" || strings.ContainsRune(".-_", rune(rest[0]))) {
				paths = append(paths, filepath.Join("conversations_precompact", e.Name()))
			}
		}
		for _, p := range paths {
			_, err := os.Lstat(filepath.Join(a.Home, p))
			if err == nil {
				found = append(found, p)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
	}
	return found, nil
}
