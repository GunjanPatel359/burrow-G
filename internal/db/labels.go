package db

import (
	"database/sql"
	"errors"

	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Label is a label and how many listed sessions have it.
type Label struct {
	Name  string
	Count int
}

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
	rows, err := d.sql.Query(`SELECT n.name, COUNT(s.id) FROM label_names n
		LEFT JOIN labels l ON l.label = n.name
		LEFT JOIN sessions s ON s.agent = l.agent AND s.id = l.id
		GROUP BY n.name ORDER BY n.name`)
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
