package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

func TestPrintList(t *testing.T) {
	now := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	s := session.Session{
		Agent:    "claude",
		ID:       "2b3f3fde-f377-462d-8448-c0ddeed18392",
		Title:    "New title",
		Dir:      "/home/u/proj",
		LastUsed: now.Add(-2 * time.Hour),
	}
	marked := session.Session{Agent: "claude", ID: "bbb", Title: "Starred", LastUsed: now, Bookmarked: true}

	var out bytes.Buffer
	printList(&out, []session.Session{marked, s}, "/home/u", now)
	lines := strings.Split(out.String(), "\n")

	if !strings.HasPrefix(lines[0], "★ Starred") {
		t.Errorf("bookmarked row should start with ★: %q", lines[0])
	}
	order := regexp.MustCompile(`New title.*claude.*~/proj.*2 hours ago.*2b3f3fde`)
	if !order.MatchString(lines[1]) {
		t.Errorf("row has wrong content or order: %q", lines[1])
	}
}

func TestPrintStats(t *testing.T) {
	now := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	list := []session.Session{
		{Agent: "codex", ID: "c1", LastUsed: now.Add(-2 * day)},
		{Agent: "claude", ID: "a", LastUsed: now.Add(-40 * day)},
		{Agent: "claude", ID: "b", LastUsed: now.Add(-31 * day)},
		{Agent: "claude", ID: "c", LastUsed: now.Add(-1 * day)},
	}
	var out bytes.Buffer
	printStats(&out, list, now)
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("want one line per agent:\n%s", out.String())
	}
	if !regexp.MustCompile(`^claude\s+3 sessions\s+oldest 1 month ago\s+newest 1 day ago\s+2 older`).MatchString(lines[0]) {
		t.Errorf("claude line: %q", lines[0])
	}
	if !regexp.MustCompile(`^codex\s+1 sessions.*\s0 older`).MatchString(lines[1]) {
		t.Errorf("codex line: %q", lines[1])
	}
}

func TestPrintJSON(t *testing.T) {
	used := time.Date(2026, 11, 13, 10, 0, 0, 0, time.UTC)
	list := []session.Session{
		{Agent: "claude", ID: "2b3f3fde-f377-462d-8448-c0ddeed18392", Title: "Fix <auth> & tests", Dir: "/home/u/proj", LastUsed: used, Bookmarked: true},
		{Agent: "codex", ID: "c1", Title: "Other", Dir: "/tmp", LastUsed: used},
	}
	var out bytes.Buffer
	if err := printJSON(&out, list); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want one per session:\n%s", len(lines), out.String())
	}
	// Full id and path, and the title as typed: no \u003c for < in titles.
	want := `{"agent":"claude","id":"2b3f3fde-f377-462d-8448-c0ddeed18392","title":"Fix <auth> & tests","dir":"/home/u/proj","last_used":"2026-11-13T10:00:00Z","bookmarked":true}`
	if lines[0] != want {
		t.Errorf("got  %s\nwant %s", lines[0], want)
	}
	var row map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &row); err != nil || row["id"] != "c1" || row["bookmarked"] != false {
		t.Errorf("second line %s: %v", lines[1], err)
	}
}

type fakeSource struct {
	name string
	list []session.Session
	err  error
}

func (f fakeSource) Name() string                           { return f.name }
func (f fakeSource) List() ([]session.Session, error)       { return f.list, f.err }
func (f fakeSource) ResumeCommand(session.Session) []string { return nil }
func (f fakeSource) StartCommand(string) []string           { return nil }
func (f fakeSource) Trash(session.Session, string) error    { return agents.ErrUnsupported }
func (f fakeSource) Restore(session.Session, string) error  { return agents.ErrUnsupported }
func (fakeSource) Export(session.Session, *portable.Writer) error {
	return agents.ErrUnsupported
}

func TestRefreshAll_SkipsBrokenSource(t *testing.T) {
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	broken := fakeSource{name: "fake", err: errors.New("db missing")}
	good := fakeSource{name: "good", list: []session.Session{{Agent: "good", ID: "a"}}}

	var warn bytes.Buffer
	got := refreshAll(store, []agents.Source{broken, good}, &warn)

	if len(got) != 1 || got[0].ID != "a" {
		t.Errorf("got %+v, want the one session from 'good'", got)
	}
	if !strings.Contains(warn.String(), "warning: fake: db missing") {
		t.Errorf("warning = %q", warn.String())
	}
}

func TestPickSession(t *testing.T) {
	store, err := db.Open(filepath.Join(t.TempDir(), "sessions.db"), "0.0.2")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save("claude", []session.Session{
		{Agent: "claude", ID: "2b3f3fde-1111", Title: "One"},
		{Agent: "claude", ID: "2b3f9999-2222", Title: "Two"},
	}); err != nil {
		t.Fatal(err)
	}
	sources := []agents.Source{fakeSource{name: "claude"}}

	s, src, err := pickSession(store, sources, "2b3f3")
	if err != nil || s.Title != "One" || src.Name() != "claude" {
		t.Errorf("unique prefix: got %+v, %v, %v", s, src, err)
	}
	if _, _, err := pickSession(store, sources, "2b3f"); err == nil || !strings.Contains(err.Error(), "2 sessions match") {
		t.Errorf("ambiguous prefix: err = %v", err)
	}
	for _, blank := range []string{"", "  "} {
		if _, _, err := pickSession(store, sources, blank); err == nil || !strings.Contains(err.Error(), "empty") {
			t.Errorf("blank prefix %q: err = %v", blank, err)
		}
	}
	if _, _, err := pickSession(store, sources, "zzz"); err == nil || !strings.Contains(err.Error(), "no session") {
		t.Errorf("no match: err = %v", err)
	}
}

func TestUsage(t *testing.T) {
	var out bytes.Buffer
	printUsage(&out)
	for _, want := range []string{"burrow-G", "burrow-g list", "burrow-g resume <id>", "burrow-g version", "burrow-g setup-sudo", "enter", "~/.local/share/burrow-g"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("usage is missing %q:\n%s", want, out.String())
		}
	}
}

func TestVersionString(t *testing.T) {
	if got := versionString(); got != "burrow-G "+version {
		t.Errorf("versionString() = %q, want %q", got, "burrow-G "+version)
	}
}

func TestUsageKeyColumnsAligned(t *testing.T) {
	_, ui, _ := strings.Cut(usage, "In the UI:\n")
	ui, _, _ = strings.Cut(ui, "\n\n")
	field := regexp.MustCompile(`\S+( \S+)*`)
	col := -1
	for row := range strings.SplitSeq(ui, "\n") {
		idx := field.FindAllStringIndex(row, -1)
		if len(idx) < 3 {
			t.Fatalf("row %q has fewer than 3 columns", row)
		}
		c := utf8.RuneCountInString(row[:idx[2][0]])
		if col == -1 {
			col = c
		}
		if c != col {
			t.Errorf("row %q: second key at column %d, want %d", row, c, col)
		}
	}
}
