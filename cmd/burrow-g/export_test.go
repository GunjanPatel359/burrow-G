package main

import (
	"os"
	"path/filepath"
	"strings"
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
		args    []string
		id, out string
		ok      bool
	}{
		{[]string{"abc"}, "abc", "", true},
		{[]string{"abc", "-o", "f"}, "abc", "f", true},
		{[]string{"-o", "f", "abc"}, "abc", "f", true},
		{nil, "", "", false},
		{[]string{"-o", "f"}, "", "", false},
		{[]string{"abc", "-o"}, "", "", false},
		{[]string{"a", "b"}, "", "", false},
	}
	for _, tt := range tests {
		id, out, ok := parseExport(tt.args)
		if id != tt.id || out != tt.out || ok != tt.ok {
			t.Errorf("%v: got %q %q %v", tt.args, id, out, ok)
		}
	}
}

func TestExportTo(t *testing.T) {
	var sb strings.Builder
	if err := exportTo(&sb, exportSource{fakeSource{name: "fake"}}, session.Session{ID: "s1"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(sb.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], `"id":"s1"`) || !strings.Contains(lines[2], `"kind":"end"`) {
		t.Errorf("unexpected export:\n%s", sb.String())
	}
}

func TestExportToUnsupported(t *testing.T) {
	var sb strings.Builder
	err := exportTo(&sb, fakeSource{name: "fake"}, session.Session{ID: "s1"})
	if err == nil || !strings.Contains(err.Error(), "can't export") {
		t.Errorf("err = %v", err)
	}
}

func TestExportToFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.jsonl")
	if err := exportToFile(path, exportSource{fakeSource{name: "fake"}}, session.Session{ID: "s1"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("stat: %v, %v", info, err)
	}
	// A failed export keeps the old file and leaves no temp files.
	if err := exportToFile(path, fakeSource{name: "fake"}, session.Session{}); err == nil {
		t.Error("want an error")
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("leftover files: %v", entries)
	}
}
