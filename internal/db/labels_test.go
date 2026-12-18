package db

import (
	"errors"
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
		{codexOne, "Work", LabelChange{Label: "work", Added: true}}, // on no session now, but still a label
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

// Like bookmarks, labels survive a refresh that misses their session. The
// label stays, at 0 until the session returns.
func TestLabels_SurviveRefresh(t *testing.T) {
	d := labelTest(t)
	toggle(t, d, older, "work")

	save(t, d, "claude", newer)
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"work", 0}}) {
		t.Errorf("with the session missing: %v, want work 0", got)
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
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"work", 0}}) {
		t.Errorf("with the session in the trash: %v, want work 0", got)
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
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"work", 0}}) {
		t.Errorf("Purge should take the label off the session, not delete it: %v", got)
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
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"work", 0}}) {
		t.Errorf("Remove should take the label off the session, not delete it: %v", got)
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
	if _, err := d.sql.Exec(`DROP TABLE labels; DROP TABLE label_names`); err != nil {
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

// A label can be made before any session has it, and keeps the spelling it
// was made with.
func TestCreateLabel(t *testing.T) {
	d := labelTest(t)
	if err := d.CreateLabel("Work"); err != nil {
		t.Fatal(err)
	}
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"Work", 0}}) {
		t.Errorf("LabelCounts = %v, want Work 0", got)
	}
	if err := d.CreateLabel("work"); !errors.Is(err, ErrLabelExists) {
		t.Errorf("CreateLabel(work) = %v, want ErrLabelExists", err)
	}
	if got := toggle(t, d, older, "WORK"); got != (LabelChange{Label: "Work", Added: true}) {
		t.Errorf("ToggleLabel = %+v, want Work added, not new", got)
	}
	toggle(t, d, older, "work")
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"Work", 0}}) {
		t.Errorf("after its last session lost it: %v, want Work 0", got)
	}
}

// Deleting a label takes it off every session, also one in the trash, and
// leaves the sessions and other labels alone.
func TestDeleteLabel(t *testing.T) {
	d := labelTest(t)
	for _, s := range []session.Session{older, newer, codexOne} {
		toggle(t, d, s, "work")
	}
	toggle(t, d, older, "bug")
	if err := d.Trash(newer, now); err != nil {
		t.Fatal(err)
	}

	if err := d.DeleteLabel("WORK"); err != nil {
		t.Fatal(err)
	}
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"bug", 1}}) {
		t.Errorf("LabelCounts = %v, want only bug", got)
	}
	if err := d.Untrash(newer); err != nil {
		t.Fatal(err)
	}
	byKey, err := d.SessionLabels()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string][]string{"claude:old": {"bug"}}; !maps.EqualFunc(byKey, want, slices.Equal) {
		t.Errorf("SessionLabels = %v, want %v", byKey, want)
	}
	if got := ids(t, d, "claude"); len(got) != 2 {
		t.Errorf("claude sessions = %v, want both kept", got)
	}
	if got := toggle(t, d, older, "work"); !got.New {
		t.Errorf("a deleted label used again = %+v, want new", got)
	}
}

// FindLabel finds a label whatever its case, with its count.
func TestFindLabel(t *testing.T) {
	d := labelTest(t)
	toggle(t, d, older, "Work")
	if err := d.CreateLabel("idle"); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]Label{"work": {"Work", 1}, "IDLE": {"idle", 0}} {
		if got, ok, err := d.FindLabel(name); err != nil || !ok || got != want {
			t.Errorf("FindLabel(%q) = %v, %v, %v; want %v", name, got, ok, err, want)
		}
	}
	if got, ok, err := d.FindLabel("none"); err != nil || ok {
		t.Errorf("FindLabel(none) = %v, %v, %v; want not found", got, ok, err)
	}
}

// An index whose sessions have labels but no label_names, as earlier builds of
// labels made, keeps them as labels.
func TestLabels_NamesFromSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.db")
	d, err := Open(path, "0.0.4")
	if err != nil {
		t.Fatal(err)
	}
	save(t, d, "claude", older)
	toggle(t, d, older, "work")
	if _, err := d.sql.Exec(`DROP TABLE label_names`); err != nil {
		t.Fatal(err)
	}
	d.Close()

	d, err = Open(path, "0.0.4")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if got := labelCounts(t, d); !slices.Equal(got, []Label{{"work", 1}}) {
		t.Errorf("LabelCounts = %v, want work 1", got)
	}
}

// A session a refresh dropped while the bar was open gets no label, and no
// label is made for it.
func TestToggleLabel_SessionGone(t *testing.T) {
	d := labelTest(t)
	gone := session.Session{Agent: "claude", ID: "gone"}
	if c, err := d.ToggleLabel(gone, "work"); err == nil || err.Error() != "the session is no longer listed" {
		t.Errorf("ToggleLabel = %+v, %v; want the session gone", c, err)
	}
	if got := labelCounts(t, d); len(got) != 0 {
		t.Errorf("labels made: %v", got)
	}
}
