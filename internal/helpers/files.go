package helpers

import (
	"os"
	"path/filepath"
)

// DataDir is where burrow-G keeps its own data.
func DataDir(home string) string {
	return DataDirFrom(os.Getenv, home)
}

// DataDirFrom is DataDir with an injectable environment. It honours XDG_DATA_HOME.
func DataDirFrom(getenv func(string) string, home string) string {
	return filepath.Join(XDGDataHome(getenv, home), "burrow-g")
}

// XDGDataHome is $XDG_DATA_HOME when set to an absolute path, else ~/.local/share.
func XDGDataHome(getenv func(string) string, home string) string {
	if d := getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return d
	}
	return filepath.Join(home, ".local", "share")
}

// Exists reports whether path is there.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
