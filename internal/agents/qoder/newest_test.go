package qoder

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// One id under two project folders: Export must read the newest copy (the
// one List shows), not the alphabetically first.
func TestExportReadsNewestCopy(t *testing.T) {
	_, _, want, _ := exportFile(t, "testdata/export/prose.jsonl", "dup")

	home := t.TempDir()
	stale := filepath.Join(home, "projects", "-a", "dup.jsonl")
	fresh := filepath.Join(home, "projects", "-b", "dup.jsonl")
	copyFile(t, "testdata/export/segments.jsonl", stale)
	copyFile(t, "testdata/export/prose.jsonl", fresh)
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	w := portable.NewWriter(&buf, "test")
	if err := (Source{Home: home}).Export(session.Session{Agent: "qoder", ID: "dup"}, w); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := portable.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	var got []portable.Record
	for {
		rec, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, rec)
	}
	for i := range got { // exportFile drops times
		got[i].Time = time.Time{}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v want %+v", got, want)
	}
}
