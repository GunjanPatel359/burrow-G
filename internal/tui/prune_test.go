package tui

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPrune_RemovesOnlyOldFiles(t *testing.T) {
	root := t.TempDir()
	exports, handoffs := filepath.Join(root, "exports"), filepath.Join(root, "handoffs")
	for _, d := range []string{exports, handoffs} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	day := 24 * time.Hour
	write := func(path string, age time.Duration) {
		t.Helper()
		if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(exports, "old.jsonl"), 40*day)
	write(filepath.Join(exports, "new.jsonl"), day)
	write(filepath.Join(handoffs, "old.md"), 31*day)

	dirs := []string{exports, handoffs, filepath.Join(root, "missing")}
	msg := prune(dirs, 30*day, func() time.Time { return now })().(prunedMsg)
	if msg.err != nil || msg.files != 2 || msg.bytes != 10 {
		t.Fatalf("msg = %+v", msg)
	}
	if _, err := os.Stat(filepath.Join(exports, "new.jsonl")); err != nil {
		t.Errorf("recent file removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(handoffs, "old.md")); !os.IsNotExist(err) {
		t.Errorf("old file kept: %v", err)
	}
}
