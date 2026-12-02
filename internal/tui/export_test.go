package tui

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/picker"
	"github.com/GunjanPatel359/burrow-G/internal/tui/theme"
)

var eKey = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")}

// exportModel opens the sessions pane on one session of src, exporting into
// a temp folder.
func exportModel(t *testing.T, src fakeSource) model {
	t.Helper()
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	src.list = []session.Session{{Agent: src.name, ID: "aaa", Title: "From files", Dir: "/tmp", LastUsed: time.Now()}}
	m := newModel(store, []session.Source{src}, "/home/u", nil, theme.Env{}, alwaysDark)
	m.saves = filepath.Join(t.TempDir(), "exports")
	m.version = "9.9.9"
	m = deliver(m, m.Init())
	m, _ = press(m, enter)
	return m
}

// saveToFile opens the dialog and chooses Save to file; it returns the
// command that runs the export.
func saveToFile(m model) (model, tea.Cmd) {
	m, _ = press(m, eKey)
	m, cmd := press(m, enter)
	for _, msg := range run(cmd) {
		if c, ok := msg.(picker.ChoseMsg); ok {
			next, more := m.Update(c)
			return next.(model), more
		}
	}
	return m, nil
}

func writesOne(s session.Session, w *portable.Writer) error {
	if err := w.Header(portable.Header{Agent: s.Agent, ID: s.ID}); err != nil {
		return err
	}
	return w.Record(portable.Record{Kind: "message", Role: "user", Parts: []portable.Part{{Type: "text", Text: "hi"}}})
}

func TestExportKeyWritesFile(t *testing.T) {
	m := exportModel(t, fakeSource{name: "claude", export: writesOne})

	m, cmd := saveToFile(m)
	if !strings.Contains(m.status.View(), "exporting") {
		t.Errorf("status while exporting = %q", m.status.View())
	}
	m = deliver(m, cmd)

	path := filepath.Join(m.saves, "From files.jsonl")
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("file: %v, mode %v; want mode 600", err, info.Mode().Perm())
	}
	if info, _ := os.Stat(m.saves); info.Mode().Perm() != 0o700 {
		t.Errorf("folder mode = %v, want 700", info.Mode().Perm())
	}
	f, _ := os.Open(path)
	defer f.Close()
	r, err := portable.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	if r.Header().Burrow != "9.9.9" {
		t.Errorf("header burrow = %q, want the app's version", r.Header().Burrow)
	}
	if want := "saved to " + filepath.Join(m.saves, "From files.jsonl"); !strings.Contains(m.status.View(), want) {
		t.Errorf("status = %q, want %q", m.status.View(), want)
	}
}

// A done message clears itself; tests make the wait 1 ms (TestMain).
func TestExportedMessageFades(t *testing.T) {
	m := exportModel(t, fakeSource{name: "claude", export: writesOne})
	m, cmd := saveToFile(m)

	var fade tea.Cmd
	for _, msg := range run(cmd) {
		if done, ok := msg.(exportedMsg); ok {
			var next tea.Model
			next, fade = m.Update(done)
			m = next.(model)
		}
	}
	if fade == nil {
		t.Fatal("no fade command after the export finished")
	}
	next, _ := m.Update(fade())
	if strings.Contains(next.(model).status.View(), "saved to") {
		t.Errorf("status still shows the message: %q", next.(model).status.View())
	}
}

func TestExportKeyNarrowsExistingFile(t *testing.T) {
	m := exportModel(t, fakeSource{name: "claude", export: writesOne})
	path := filepath.Join(m.saves, "From files.jsonl")
	os.MkdirAll(m.saves, 0o755)
	older := `{"kind":"header","format":"burrow-session/1","agent":"claude","id":"aaa"}` + "\nan older, longer export\n\n\n"
	if err := os.WriteFile(path, []byte(older), 0o644); err != nil {
		t.Fatal(err)
	}

	m, cmd := saveToFile(m)
	m = deliver(m, cmd)

	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v (%v), want 600", info.Mode().Perm(), err)
	}
	if data, _ := os.ReadFile(path); strings.Contains(string(data), "older") {
		t.Error("old content is still in the file")
	}
}

func TestExportKeyUnsupported(t *testing.T) {
	m := exportModel(t, fakeSource{name: "claude"})

	m, cmd := saveToFile(m)
	m = deliver(m, cmd)

	if want := "error: export isn't supported for Claude Code yet"; !strings.Contains(m.status.View(), want) {
		t.Errorf("status = %q, want %q", m.status.View(), want)
	}
	if _, err := os.Stat(filepath.Join(m.saves, "From files.jsonl")); !os.IsNotExist(err) {
		t.Errorf("a file was left behind: %v", err)
	}
}

func TestExportKeyFailureRemovesFile(t *testing.T) {
	fails := func(s session.Session, w *portable.Writer) error {
		w.Header(portable.Header{Agent: s.Agent, ID: s.ID})
		return errors.New("disk full")
	}
	m := exportModel(t, fakeSource{name: "claude", export: fails})

	m, cmd := saveToFile(m)
	m = deliver(m, cmd)

	if !strings.Contains(m.status.View(), "error: ") || !strings.Contains(m.status.View(), "disk full") {
		t.Errorf("status = %q", m.status.View())
	}
	if _, err := os.Stat(filepath.Join(m.saves, "From files.jsonl")); !os.IsNotExist(err) {
		t.Errorf("half an export was left behind: %v", err)
	}
}

func TestExportKeyTypedWhileSearching(t *testing.T) {
	m := exportModel(t, fakeSource{name: "claude", export: writesOne})
	m, _ = press(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})

	m, cmd := saveToFile(m)
	m = deliver(m, cmd)

	if _, err := os.Stat(m.saves); !os.IsNotExist(err) {
		t.Error("e while searching exported instead of typing into the search box")
	}
}

func TestExportKeyHint(t *testing.T) {
	if lines := keyLines(false, theme.Unicode); !slices.Contains(lines, "e export") {
		t.Errorf("key list %q has no %q", lines, "e export")
	}
}

// A failed re-export must not take the earlier good export with it.
func TestExportFailureKeepsEarlierExport(t *testing.T) {
	failing := false
	src := fakeSource{name: "claude", export: func(s session.Session, w *portable.Writer) error {
		if failing {
			w.Header(portable.Header{Agent: s.Agent, ID: s.ID})
			return errors.New("disk full")
		}
		return writesOne(s, w)
	}}
	m := exportModel(t, src)
	m, cmd := saveToFile(m)
	m = deliver(m, cmd)

	failing = true
	m, cmd = saveToFile(m)
	m = deliver(m, cmd)

	f, err := os.Open(filepath.Join(m.saves, "From files.jsonl"))
	if err != nil {
		t.Fatalf("the earlier export is gone: %v", err)
	}
	defer f.Close()
	r, err := portable.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := r.Next(); err != nil {
			if !errors.Is(err, io.EOF) {
				t.Errorf("the earlier export was damaged: %v", err)
			}
			break
		}
	}
	if left, _ := os.ReadDir(m.saves); len(left) != 1 {
		t.Errorf("exports folder holds %d files, want only the export", len(left))
	}
}

// An id from an agent's data must not lead the export out of its folder.
func TestExportRefusesIDThatLeavesFolder(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "a", "b", "exports")
	src := fakeSource{name: "codex", export: writesOne}
	for _, id := range []string{"x/../../../victim", `x\y`, "..", "."} {
		msg := export(src, session.Session{Agent: "codex", ID: id}, dir, "v")().(exportedMsg)
		if msg.err == nil {
			t.Errorf("id %q was exported", id)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "victim.jsonl")); !os.IsNotExist(err) {
		t.Error("a file was written outside the exports folder")
	}
}

// Save to file names the file after the session's title, in ~/burrow-g/exports.
func TestSaveToFileGoesToHomeFolder(t *testing.T) {
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	m := newModel(store, nil, "/home/u", nil, theme.Env{}, alwaysDark)
	if want := filepath.Join("/home/u", "burrow-g", "exports"); m.saves != want {
		t.Errorf("saves = %q, want %q", m.saves, want)
	}
}

func TestFileTitle(t *testing.T) {
	long := strings.Repeat("é", 80)
	for title, want := range map[string]string{
		"Fix flaky test":             "Fix flaky test",
		"a/b\\c":                     "a b c",
		"line one\nline\ttwo  three": "line one line two three",
		"../../etc/passwd":           "etc passwd",
		".hidden.":                   "hidden",
		"..":                         "",
		"   ":                        "",
		long:                         strings.Repeat("é", maxTitleBytes/2),
	} {
		if got := fileTitle(title); got != want {
			t.Errorf("fileTitle(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestTitledFile(t *testing.T) {
	dir := t.TempDir()
	s := session.Session{Agent: "claude", ID: "0123456789abcdef", Title: "Fix bug"}

	if got, _ := titledFile(dir, s, ".jsonl"); got != filepath.Join(dir, "Fix bug.jsonl") {
		t.Errorf("free name: %q", got)
	}
	untitled := s
	untitled.Title = "//"
	if got, _ := titledFile(dir, untitled, ".jsonl"); got != filepath.Join(dir, "claude-0123456789abcdef.jsonl") {
		t.Errorf("no usable title: %q", got)
	}

	// Its own earlier export is replaced.
	mine := `{"kind":"header","format":"burrow-session/1","agent":"claude","id":"0123456789abcdef"}` + "\n"
	os.WriteFile(filepath.Join(dir, "Fix bug.jsonl"), []byte(mine), 0o600)
	if got, _ := titledFile(dir, s, ".jsonl"); got != filepath.Join(dir, "Fix bug.jsonl") {
		t.Errorf("own export: %q", got)
	}

	// Another session's export, or a file that isn't an export, is kept.
	other := `{"kind":"header","format":"burrow-session/1","agent":"codex","id":"zzz"}` + "\n"
	for _, content := range []string{other, "my notes\n"} {
		os.WriteFile(filepath.Join(dir, "Fix bug.jsonl"), []byte(content), 0o600)
		if got, _ := titledFile(dir, s, ".jsonl"); got != filepath.Join(dir, "Fix bug (claude-01234567).jsonl") {
			t.Errorf("name taken by %q: %q", content, got)
		}
	}

	// A second session whose id shares the first 8 characters must not take
	// the short name from the one already saved there.
	second := `{"kind":"header","format":"burrow-session/1","agent":"claude","id":"01234567zzzz"}` + "\n"
	os.WriteFile(filepath.Join(dir, "Fix bug (claude-01234567).jsonl"), []byte(second), 0o600)
	if got, _ := titledFile(dir, s, ".jsonl"); got != filepath.Join(dir, "Fix bug (claude-0123456789abcdef).jsonl") {
		t.Errorf("shared prefix: %q", got)
	}
}
