package db

import (
	"database/sql"
	"errors"

	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Label is a label in use and how many listed sessions have it.
type Label struct {
	Name  string
	Count int
}

// LabelChange is what ToggleLabel did. Label is in the spelling in use; New
// means no listed session had it before.
type LabelChange struct {
	Label      string
	Added, New bool
}

// ToggleLabel removes the label from s, or adds it if s doesn't have it. The
// column ignores case, so "Work" is "work" when that is already in use.
func (d *DB) ToggleLabel(s session.Session, name string) (LabelChange, error) {
	tx, err := d.sql.Begin()
	if err != nil {
		return LabelChange{}, err
	}
	defer tx.Rollback()

	c := LabelChange{Label: name}
	err = tx.QueryRow(`DELETE FROM labels WHERE agent = ? AND id = ? AND label = ? RETURNING label`,
		s.Agent, s.ID, name).Scan(&c.Label)
	if err == nil {
		return c, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return LabelChange{}, err
	}

	c.Added = true
	if err := tx.QueryRow(`SELECT NOT EXISTS (SELECT 1 FROM labels l JOIN sessions s ON s.agent = l.agent AND s.id = l.id
		WHERE l.label = ?)`, name).Scan(&c.New); err != nil {
		return LabelChange{}, err
	}
	err = tx.QueryRow(`INSERT INTO labels (agent, id, label)
		VALUES (?, ?, COALESCE((SELECT label FROM labels WHERE label = ? LIMIT 1), ?)) RETURNING label`,
		s.Agent, s.ID, name, name).Scan(&c.Label)
	if err != nil {
		return LabelChange{}, err
	}
	return c, tx.Commit()
}

// LabelCounts lists the labels of listed sessions, alphabetical. A label whose
// sessions are all in the trash or missing is hidden until one comes back.
func (d *DB) LabelCounts() ([]Label, error) {
	rows, err := d.sql.Query(`
		SELECT l.label, COUNT(*) FROM labels l JOIN sessions s ON s.agent = l.agent AND s.id = l.id
		GROUP BY l.label ORDER BY l.label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Label
	for rows.Next() {
		var l Label
		if err := rows.Scan(&l.Name, &l.Count); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

// SessionLabels returns each listed session's labels, alphabetical, by
// Session.Key. They aren't a field of Session: readers never fill one, and a
// slice would make sessions impossible to compare.
func (d *DB) SessionLabels() (map[string][]string, error) {
	rows, err := d.sql.Query(`
		SELECT l.agent, l.id, l.label FROM labels l JOIN sessions s ON s.agent = l.agent AND s.id = l.id
		ORDER BY l.label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	labels := map[string][]string{}
	for rows.Next() {
		var s session.Session
		var label string
		if err := rows.Scan(&s.Agent, &s.ID, &label); err != nil {
			return nil, err
		}
		labels[s.Key()] = append(labels[s.Key()], label)
	}
	return labels, rows.Err()
}

// ListLabel returns the sessions with a label from every agent, bookmarked
// first, then newest first, like List.
func (d *DB) ListLabel(name string) ([]session.Session, error) {
	rows, err := d.sql.Query(withBookmark+`
		JOIN labels l ON l.agent = s.agent AND l.id = s.id
		WHERE l.label = ? ORDER BY b.id IS NOT NULL DESC, s.last_used DESC`, name)
	if err != nil {
		return nil, err
	}
	return scan(rows)
}
