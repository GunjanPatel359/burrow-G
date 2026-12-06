package db

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/session"
)

func trashedIDs(t *testing.T, d *DB) []string {
	t.Helper()
	list, err := d.Trashed()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, x := range list {
		out = append(out, x.ID)
	}
	return out
}

func bookmarked(t *testing.T, d *DB, s session.Session) bool {
	t.Helper()
	var n int
	if err := d.sql.QueryRow(`SELECT COUNT(*) FROM bookmarks WHERE agent = ? AND id = ?`, s.Agent, s.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

// Trash moves the row out of the list and keeps the bookmark for a restore.
func TestTrash_MovesRowAndKeepsBookmark(t *testing.T) {
	d := openTest(t)
	if err := d.Save("claude", []session.Session{older, newer}); err != nil {
		t.Fatal(err)
	}
	if err := d.SetBookmark(older, true); err != nil {
		t.Fatal(err)
	}
	if err := d.Trash(older, now); err != nil {
		t.Fatal(err)
	}

	if got := ids(t, d, "claude"); !slices.Equal(got, []string{"new"}) {
		t.Errorf("list = %v, want [new]", got)
	}
	list, err := d.Trashed()
	if err != nil {
		t.Fatal(err)
	}
	want := Trashed{Session: older, DeletedAt: now}
	want.Bookmarked = true
	if len(list) != 1 || list[0].Agent != want.Agent || list[0].ID != want.ID || list[0].Title != want.Title ||
		list[0].Dir != want.Dir || !list[0].LastUsed.Equal(older.LastUsed.Truncate(time.Millisecond)) ||
		!list[0].DeletedAt.Equal(now.Truncate(time.Millisecond)) || !list[0].Bookmarked {
		t.Errorf("Trashed() = %+v, want %+v", list, want)
	}
	if !bookmarked(t, d, older) {
		t.Error("bookmark dropped; a restore should bring it back")
	}
}

func TestTrashed_NewestFirst(t *testing.T) {
	d := openTest(t)
	if err := d.Trash(older, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := d.Trash(newer, now); err != nil {
		t.Fatal(err)
	}
	if got := trashedIDs(t, d); !slices.Equal(got, []string{"new", "old"}) {
		t.Errorf("Trashed() = %v, want [new old]", got)
	}
}

// Untrash keeps the bookmark (the session is back); Purge drops it (gone).
func TestUntrashAndPurge(t *testing.T) {
	d := openTest(t)
	for _, s := range []session.Session{older, newer} {
		if err := d.SetBookmark(s, true); err != nil {
			t.Fatal(err)
		}
		if err := d.Trash(s, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.Untrash(older); err != nil {
		t.Fatal(err)
	}
	if err := d.Purge(newer); err != nil {
		t.Fatal(err)
	}
	if got := trashedIDs(t, d); len(got) != 0 {
		t.Errorf("Trashed() = %v, want empty", got)
	}
	if !bookmarked(t, d, older) {
		t.Error("Untrash dropped the bookmark")
	}
	if got := ids(t, d, "claude"); !slices.Equal(got, []string{"old"}) {
		t.Errorf("list after Untrash = %v, want [old] back without a refresh", got)
	}
	if bookmarked(t, d, newer) {
		t.Error("Purge kept the bookmark")
	}
}

// A failed restore can leave a row while the session is listed again (#77):
// deleting it again replaces the row, and Purge keeps its bookmark.
func TestTrash_StaleRow(t *testing.T) {
	d := openTest(t)
	if err := d.SetBookmark(older, true); err != nil {
		t.Fatal(err)
	}
	if err := d.Trash(older, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := d.Save("claude", []session.Session{older}); err != nil { // listed again
		t.Fatal(err)
	}
	if err := d.Purge(older); err != nil {
		t.Fatal(err)
	}
	if !bookmarked(t, d, older) {
		t.Error("Purge dropped the bookmark of a session that is listed again")
	}

	if err := d.Trash(older, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := d.Trash(older, now); err != nil {
		t.Fatalf("Trash over a stale row: %v", err)
	}
	if list, err := d.Trashed(); err != nil || len(list) != 1 || !list[0].DeletedAt.Equal(now.Truncate(time.Millisecond)) {
		t.Errorf("Trashed() = %+v, %v; want one row deleted now", list, err)
	}
}

// A file made before the trash existed (0.0.2, the latest patch) gains the
// table on Open, with no patch: schema runs on every start.
func TestOpen_AddsTrashToOlderFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(`CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		INSERT INTO meta VALUES ('version', '0.0.2');
		CREATE TABLE sessions (agent TEXT NOT NULL, id TEXT NOT NULL, title TEXT NOT NULL, dir TEXT NOT NULL,
			last_used INTEGER NOT NULL, PRIMARY KEY (agent, id));
		CREATE TABLE bookmarks (agent TEXT NOT NULL, id TEXT NOT NULL, PRIMARY KEY (agent, id));
		INSERT INTO bookmarks VALUES ('claude', 'kept');`)
	conn.Close()
	if err != nil {
		t.Fatal(err)
	}

	d, err := Open(path, "0.0.3")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Trash(older, now); err != nil {
		t.Fatalf("trash table missing after Open: %v", err)
	}
	if !bookmarked(t, d, session.Session{Agent: "claude", ID: "kept"}) {
		t.Error("existing bookmark lost")
	}
}
