package db

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/session"
)

var codexOne = session.Session{Agent: "codex", ID: "c1", Title: "Codex one", Dir: "/tmp/c", LastUsed: now.Add(-2 * time.Hour)}

// labelTest is an index with two Claude sessions and one Codex session.
func labelTest(t *testing.T) *DB {
	t.Helper()
	d := openTest(t)
	save(t, d, "claude", older, newer)
	save(t, d, "codex", codexOne)
	return d
}

func save(t *testing.T, d *DB, agent string, list ...session.Session) {
	t.Helper()
	if err := d.Save(agent, list); err != nil {
		t.Fatal(err)
	}
}

func toggle(t *testing.T, d *DB, s session.Session, name string) LabelChange {
	t.Helper()
	c, err := d.ToggleLabel(s, name)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func labelCounts(t *testing.T, d *DB) []Label {
	t.Helper()
	list, err := d.LabelCounts()
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestToggleLabel(t *testing.T) {
	d := labelTest(t)
	for _, step := range []struct {
		s    session.Session
		name string
		want LabelChange
	}{
		{older, "work", LabelChange{Label: "work", Added: true, New: true}},
		{codexOne, "WORK", LabelChange{Label: "work", Added: true}}, // the spelling in use wins
		{older, "Work", LabelChange{Label: "work"}},
		{codexOne, "work", LabelChange{Label: "work"}},
		{codexOne, "Work", LabelChange{Label: "Work", Added: true, New: true}}, // unused since: a new spelling
	} {
		if got := toggle(t, d, step.s, step.name); got != step.want {
			t.Errorf("ToggleLabel(%s, %q) = %+v, want %+v", step.s.ID, step.name, got, step.want)
		}
	}
}

func TestLabels_AcrossAgents(t *testing.T) {
	d := labelTest(t)
	for _, s := range []session.Session{older, newer, codexOne} {
		toggle(t, d, s, "work")
	}
	toggle(t, d, newer, "Bug")
	if err := d.SetBookmark(older, true); err != nil {
		t.Fatal(err)
	}

	if got, want := labelCounts(t, d), []Label{{"Bug", 1}, {"work", 3}}; !slices.Equal(got, want) {
		t.Errorf("LabelCounts = %v, want %v", got, want)
	}

	list, err := d.ListLabel("work")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range list {
		got = append(got, s.Key())
	}
	if want := []string{"claude:old", "claude:new", "codex:c1"}; !slices.Equal(got, want) {
		t.Errorf("ListLabel = %v, want bookmarked first, then newest: %v", got, want)
	}
	if !list[0].Bookmarked || list[2].Title != "Codex one" {
		t.Errorf("ListLabel lost fields: %+v", list)
	}

	byKey, err := d.SessionLabels()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"claude:old": {"work"}, "claude:new": {"Bug", "work"}, "codex:c1": {"work"}}
	if !maps.EqualFunc(byKey, want, slices.Equal) {
		t.Errorf("SessionLabels = %v, want %v", byKey, want)
	}
}

// Like bookmarks, labels survive a refresh that misses their session, and are
// hidden until it returns.
func TestLabels_SurviveRefresh(t *testing.T) {
	d := labelTest(t)
	toggle(t, d, older, "work")

	save(t, d, "claude", newer)
	if got := labelCounts(t, d); len(got) != 0 {
		t.Errorf("label of a missing session is shown: %v", got)
	}
	save(t, d, "claude", older, newer)
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"work", 1}}) {
		t.Errorf("after the session returned: %v, want work 1", got)
	}
}

func TestLabels_InTheTrash(t *testing.T) {
	d := labelTest(t)
	toggle(t, d, older, "work")

	if err := d.Trash(older, now); err != nil {
		t.Fatal(err)
	}
	if got := labelCounts(t, d); len(got) != 0 {
		t.Errorf("label of a trashed session is shown: %v", got)
	}
	if err := d.Untrash(older); err != nil {
		t.Fatal(err)
	}
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"work", 1}}) {
		t.Errorf("after a restore: %v, want work 1", got)
	}

	if err := d.Trash(older, now); err != nil {
		t.Fatal(err)
	}
	if err := d.Purge(older); err != nil {
		t.Fatal(err)
	}
	save(t, d, "claude", older)
	if got := labelCounts(t, d); len(got) != 0 {
		t.Errorf("Purge should drop the labels: %v", got)
	}
}

// A session listed again after a failed restore keeps its labels when its
// stale trash row goes (#77).
func TestPurge_KeepsLabelsOfListedSession(t *testing.T) {
	d := labelTest(t)
	toggle(t, d, older, "work")
	if err := d.Trash(older, now); err != nil {
		t.Fatal(err)
	}
	save(t, d, "claude", older)

	if err := d.Purge(older); err != nil {
		t.Fatal(err)
	}
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"work", 1}}) {
		t.Errorf("after Purge: %v, want work 1", got)
	}
}

func TestRemove_DropsLabels(t *testing.T) {
	d := labelTest(t)
	toggle(t, d, older, "work")
	if err := d.Remove(older); err != nil {
		t.Fatal(err)
	}
	save(t, d, "claude", older)
	if got := labelCounts(t, d); len(got) != 0 {
		t.Errorf("Remove should drop the labels: %v", got)
	}
}

// An index from before labels gains the table without a patch.
func TestLabels_OlderFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.db")
	d, err := Open(path, "0.0.4")
	if err != nil {
		t.Fatal(err)
	}
	save(t, d, "claude", older)
	if _, err := d.sql.Exec(`DROP TABLE labels`); err != nil {
		t.Fatal(err)
	}
	d.Close()

	d, err = Open(path, "0.0.4")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if got := toggle(t, d, older, "work"); !got.Added {
		t.Errorf("ToggleLabel = %+v, want added", got)
	}
	if got := ids(t, d, "claude"); len(got) != 1 {
		t.Errorf("sessions = %v, want the old one kept", got)
	}
}
