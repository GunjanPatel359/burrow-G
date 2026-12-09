package helpers

import (
	"path/filepath"
	"testing"
)

func TestDataDir(t *testing.T) {
	if got := DataDir("/home/u"); got != "/home/u/.local/share/burrow-g" {
		t.Errorf("DataDir = %q", got)
	}
}

func TestDataDirFromXDG(t *testing.T) {
	for _, c := range []struct{ xdg, want string }{
		{"", "/home/u/.local/share/burrow-g"},
		{"relative", "/home/u/.local/share/burrow-g"},
		{"/x/data", "/x/data/burrow-g"},
	} {
		got := DataDirFrom(func(string) string { return c.xdg }, "/home/u")
		if got != c.want {
			t.Errorf("XDG_DATA_HOME=%q: DataDirFrom = %q, want %q", c.xdg, got, c.want)
		}
	}
}

func TestExists(t *testing.T) {
	dir := t.TempDir()
	if !Exists(dir) {
		t.Error("Exists(existing dir) = false")
	}
	if Exists(filepath.Join(dir, "nope")) {
		t.Error("Exists(missing) = true")
	}
}
