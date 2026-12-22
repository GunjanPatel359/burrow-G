package db

import (
	"database/sql"
	"errors"

	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// ErrLabelExists is CreateLabel's error for a name in use, in any case.
var ErrLabelExists = errors.New("label already exists")

// Label is a label and how many listed sessions have it.
type Label struct {
	Name  string
	Count int
}

// withCount starts a query for labels with how many listed sessions have each;
// add GROUP BY n.name.
const withCount = `SELECT n.name, COUNT(s.id) FROM label_names n
	LEFT JOIN labels l ON l.label = n.name
	LEFT JOIN sessions s ON s.agent = l.agent AND s.id = l.id`

// LabelChange is what ToggleLabel did. Label is in the spelling it was made
// with; New means it was made now.
type LabelChange struct {
	Label      string
	Added, New bool
}

// ToggleLabel removes the label from s, or adds it if s doesn't have it, making
// the label if needed. Names ignore case, so "Work" is "work" when that was
// made first. A label left on no session stays. Only a listed session gets
// one.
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

	// The session the popup was opened on: a refresh may have dropped it since.
	var listed bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM sessions WHERE agent = ? AND id = ?)`, s.Agent, s.ID).Scan(&listed); err != nil {
		return LabelChange{}, err
	}
	if !listed {
		return LabelChange{}, errors.New("the session is no longer listed")
	}

	c.Added = true
	err = tx.QueryRow(`SELECT name FROM label_names WHERE name = ?`, name).Scan(&c.Label)
	if errors.Is(err, sql.ErrNoRows) {
		c.New = true
		_, err = tx.Exec(`INSERT INTO label_names (name) VALUES (?)`, name)
	}
	if err != nil {
		return LabelChange{}, err
	}
	if _, err := tx.Exec(`INSERT INTO labels (agent, id, label) VALUES (?, ?, ?)`, s.Agent, s.ID, c.Label); err != nil {
		return LabelChange{}, err
	}
	return c, tx.Commit()
}

// LabelCounts lists every label, alphabetical, with how many listed sessions
// have it: sessions in the trash or missing aren't counted.
func (d *DB) LabelCounts() ([]Label, error) {
	rows, err := d.sql.Query(withCount + ` GROUP BY n.name ORDER BY n.name`)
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

// FindLabel finds a label by name, in any case; ok is false if there is none.
func (d *DB) FindLabel(name string) (l Label, ok bool, err error) {
	err = d.sql.QueryRow(withCount+` WHERE n.name = ? GROUP BY n.name`, name).Scan(&l.Name, &l.Count)
	if errors.Is(err, sql.ErrNoRows) {
		return Label{}, false, nil
	}
	return l, err == nil, err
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

// CreateLabel makes a label that no session has yet.
func (d *DB) CreateLabel(name string) error {
	res, err := d.sql.Exec(`INSERT INTO label_names (name) VALUES (?) ON CONFLICT DO NOTHING`, name)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrLabelExists
	}
	return nil
}

// DeleteLabel takes the label off every session, trashed ones too, and
// forgets it.
func (d *DB) DeleteLabel(name string) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM labels WHERE label = ?`, name); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM label_names WHERE name = ?`, name); err != nil {
		return err
	}
	return tx.Commit()
}
