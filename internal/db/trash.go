package db

import (
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Trashed is a session in the trash (spec 0006). Its files are in burrow-G's
// trash folder; this row is what lists it and dates it.
type Trashed struct {
	session.Session
	DeletedAt time.Time
}

// Trash records s as deleted at the given time and drops it from the
// sessions list, together. The bookmark and labels stay, so a restore brings them
// back. A row left by a failed restore is replaced, so the session can be deleted
// again (#77).
func (d *DB) Trash(s session.Session, at time.Time) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`INSERT OR REPLACE INTO trash (agent, id, title, dir, last_used, deleted_at) VALUES (?, ?, ?, ?, ?, ?)`,
		s.Agent, s.ID, s.Title, s.Dir, s.LastUsed.UnixMilli(), at.UnixMilli()); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM sessions WHERE agent = ? AND id = ?`, s.Agent, s.ID); err != nil {
		return err
	}
	return tx.Commit()
}

// Trashed lists the trash, most recently deleted first.
func (d *DB) Trashed() ([]Trashed, error) {
	rows, err := d.sql.Query(`
		SELECT t.agent, t.id, t.title, t.dir, t.last_used, b.id IS NOT NULL, t.deleted_at
		FROM trash t LEFT JOIN bookmarks b ON b.agent = t.agent AND b.id = t.id
		ORDER BY t.deleted_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Trashed
	for rows.Next() {
		var t Trashed
		var lastUsed, deletedAt int64
		if err := rows.Scan(&t.Agent, &t.ID, &t.Title, &t.Dir, &lastUsed, &t.Bookmarked, &deletedAt); err != nil {
			return nil, err
		}
		t.LastUsed, t.DeletedAt = time.UnixMilli(lastUsed), time.UnixMilli(deletedAt)
		list = append(list, t)
	}
	return list, rows.Err()
}

// Untrash forgets s's trash row after a restore and lists s again as it was
// when deleted, together, so no refresh is needed (refreshes happen only at
// startup and on r).
func (d *DB) Untrash(s session.Session) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM trash WHERE agent = ? AND id = ?`, s.Agent, s.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO sessions (agent, id, title, dir, last_used) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (agent, id) DO NOTHING`, s.Agent, s.ID, s.Title, s.Dir, s.LastUsed.UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

// Purge forgets s for good once its files are gone: the trash row, the
// bookmark and the labels, the last two unless s is listed again (a failed
// restore, #77).
func (d *DB) Purge(s session.Session) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM trash WHERE agent = ? AND id = ?`, s.Agent, s.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM bookmarks WHERE agent = ? AND id = ?
		AND NOT EXISTS (SELECT 1 FROM sessions WHERE agent = ? AND id = ?)`, s.Agent, s.ID, s.Agent, s.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM labels WHERE agent = ? AND id = ?
		AND NOT EXISTS (SELECT 1 FROM sessions WHERE agent = ? AND id = ?)`, s.Agent, s.ID, s.Agent, s.ID); err != nil {
		return err
	}
	return tx.Commit()
}
