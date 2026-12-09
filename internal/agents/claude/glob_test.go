package claude

import (
	"path/filepath"
	"testing"
)

func TestHomeWithGlobCharacters(t *testing.T) {
	home := filepath.Join(t.TempDir(), "a[b]*?")
	copyFile(t, "testdata/titled.jsonl", filepath.Join(home, "projects", "p", "aaa.jsonl"))

	got, err := Source{Home: home}.List()
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v; want 1 session", got, err)
	}
	if _, err := (Source{Home: home}).sessionCopies("aaa"); err != nil {
		t.Fatal(err)
	}
}
