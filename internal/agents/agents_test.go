package agents

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func write(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A failed rename puts back what already moved.
func TestMove_UndoesOnFailure(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	write(t, filepath.Join(from, "a/one"))
	write(t, filepath.Join(from, "b/two"))
	write(t, filepath.Join(to, "b")) // a file where the folder b/ must go

	if err := Move(from, to, []string{"a/one", "b/two"}); err == nil {
		t.Fatal("want an error")
	}
	for _, p := range []string{"a/one", "b/two"} {
		if _, err := os.Stat(filepath.Join(from, p)); err != nil {
			t.Errorf("%s not back in place: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(to, "a/one")); err == nil {
		t.Error("a/one left in the target")
	}
}

// Across disks the files are copied, then the source goes.
func TestMove_CopiesAcrossDisks(t *testing.T) {
	old := renameFn
	renameFn = func(string, string) error { return &os.LinkError{Op: "rename", Err: syscall.EXDEV} }
	t.Cleanup(func() { renameFn = old })

	from, to := t.TempDir(), t.TempDir()
	write(t, filepath.Join(from, "a/one"))
	write(t, filepath.Join(from, "d/sub/two"))

	if err := Move(from, to, []string{"a/one", "d"}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"a/one", "d/sub/two"} {
		if _, err := os.Stat(filepath.Join(to, p)); err != nil {
			t.Errorf("%s not copied: %v", p, err)
		}
		if _, err := os.Stat(filepath.Join(from, p)); err == nil {
			t.Errorf("%s left in the source", p)
		}
	}
}

// An existing target stops the move before anything changes.
func TestMove_OverwritesNothing(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	write(t, filepath.Join(from, "a"))
	write(t, filepath.Join(from, "b"))
	write(t, filepath.Join(to, "b"))

	err := Move(from, to, []string{"a", "b"})
	if err == nil || !strings.Contains(err.Error(), filepath.Join(to, "b")) {
		t.Fatalf("err = %v, want it to name %s", err, filepath.Join(to, "b"))
	}
	if _, err := os.Stat(filepath.Join(from, "a")); err != nil {
		t.Errorf("a moved: %v", err)
	}
}
