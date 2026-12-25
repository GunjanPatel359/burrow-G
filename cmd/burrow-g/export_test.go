package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// exportSource exports one header and one message.
type exportSource struct{ fakeSource }

func (exportSource) Export(s session.Session, w *portable.Writer) error {
	if err := w.Header(portable.Header{Agent: "fake", ID: s.ID}); err != nil {
		return err
	}
	return w.Record(portable.Record{Kind: "message", Role: "user"})
}

func TestParseExport(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		id, out string
		md, ok  bool
	}{
		{"id", []string{"abc"}, "abc", "", false, true},
		{"id then file", []string{"abc", "-o", "f"}, "abc", "f", false, true},
		{"file then id", []string{"-o", "f", "abc"}, "abc", "f", false, true},
		{"markdown", []string{"abc", "--markdown"}, "abc", "", true, true},
		{"format md", []string{"--format", "md", "abc", "-o", "f"}, "abc", "f", true, true},
		{"format jsonl", []string{"abc", "--format", "jsonl"}, "abc", "", false, true},
		{"unknown format", []string{"abc", "--format", "html"}, "", "", false, false},
		{"format with no value", []string{"abc", "--format"}, "", "", false, false},
		{"two formats", []string{"abc", "--markdown", "--format", "md"}, "", "", false, false},
		{"nothing", nil, "", "", false, false},
		{"no id", []string{"-o", "f"}, "", "", false, false},
		{"-o with no value", []string{"abc", "-o"}, "", "", false, false},
		{"two ids", []string{"a", "b"}, "", "", false, false},
		{"empty id", []string{""}, "", "", false, false},
		{"id starting with -", []string{"-x"}, "", "", false, false},
		{"empty -o value", []string{"abc", "-o", ""}, "", "", false, false},
		{"-o twice", []string{"abc", "-o", "a", "-o", "b"}, "", "", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, out, md, ok := parseExport(tt.args)
			if id != tt.id || out != tt.out || md != tt.md || ok != tt.ok {
				t.Errorf("%q: got %q %q %v %v, want %q %q %v %v", tt.args, id, out, md, ok, tt.id, tt.out, tt.md, tt.ok)
			}
		})
	}
}

// textSource exports one user message with text in it.
type textSource struct{ fakeSource }

func (textSource) Export(s session.Session, w *portable.Writer) error {
	if err := w.Header(portable.Header{Agent: "fake", ID: s.ID}); err != nil {
		return err
	}
	return w.Record(portable.Record{Kind: "message", Role: "user", Parts: []portable.Part{{Type: "text", Text: "hello transcript"}}})
}

func TestExportTo_Markdown(t *testing.T) {
	var sb strings.Builder
	if err := exportTo(&sb, textSource{fakeSource{name: "fake"}}, session.Session{ID: "s1"}, true); err != nil {
		t.Fatal(err)
	}
	got := sb.String()
	if !strings.Contains(got, "hello transcript") || strings.Contains(got, `"kind":`) {
		t.Errorf("not a Markdown transcript:\n%s", got)
	}
	if err := exportTo(&sb, fakeSource{name: "fake"}, session.Session{ID: "s1"}, true); err == nil {
		t.Error("an unsupported agent should still fail")
	}
}

func TestExportTo(t *testing.T) {
	var sb strings.Builder
	if err := exportTo(&sb, exportSource{fakeSource{name: "fake"}}, session.Session{ID: "s1"}, false); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(sb.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], `"id":"s1"`) || !strings.Contains(lines[2], `"kind":"end"`) {
		t.Errorf("unexpected export:\n%s", sb.String())
	}
}

func TestExportToUnsupported(t *testing.T) {
	var sb strings.Builder
	err := exportTo(&sb, fakeSource{name: "fake"}, session.Session{ID: "s1"}, false)
	if err == nil || !strings.Contains(err.Error(), "can't export") {
		t.Errorf("err = %v", err)
	}
}

func TestExportToFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.jsonl")
	if err := exportToFile(path, exportSource{fakeSource{name: "fake"}}, session.Session{ID: "s1"}, false); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("stat: %v, %v", info, err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A failed export keeps the old file and leaves no temp files.
	if err := exportToFile(path, fakeSource{name: "fake"}, session.Session{}, false); err == nil {
		t.Error("want an error")
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(before) {
		t.Errorf("old file changed: %v\n%s", err, after)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("leftover files: %v", entries)
	}
}

// A folder that doesn't exist is named as the user gave it, not as the
// hidden temp file.
func TestExportToFile_MissingFolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope", "out.jsonl")
	err := exportToFile(path, exportSource{fakeSource{name: "fake"}}, session.Session{ID: "s1"}, false)
	if err == nil || !strings.Contains(err.Error(), "writing "+path) {
		t.Errorf("err = %v", err)
	}
}

// -o writes through a symlink and leaves it a symlink, and refuses a FIFO
// rather than replacing it.
func TestExportToFile_NotRegular(t *testing.T) {
	dir := t.TempDir()
	file, link := filepath.Join(dir, "file.jsonl"), filepath.Join(dir, "link.jsonl")
	if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	if err := exportToFile(link, exportSource{fakeSource{name: "fake"}}, session.Session{ID: "s1"}, false); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("link replaced: %v, %v", info, err)
	}
	if data, _ := os.ReadFile(file); !strings.Contains(string(data), `"id":"s1"`) {
		t.Errorf("file behind the link not written: %q", data)
	}

	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	err := exportToFile(fifo, exportSource{fakeSource{name: "fake"}}, session.Session{ID: "s1"}, false)
	if err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Errorf("err = %v", err)
	}
	if info, err := os.Lstat(fifo); err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		t.Errorf("fifo replaced: %v, %v", info, err)
	}
}
