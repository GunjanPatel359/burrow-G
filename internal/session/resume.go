package session

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// Resume moves into the session's folder and replaces this program with
// the agent CLI. It only returns if something went wrong.
func Resume(s Session, argv []string) error {
	path, err := Check(s, argv, exec.LookPath)
	if err != nil {
		return err
	}
	if err := os.Chdir(s.Dir); err != nil {
		return err
	}
	return syscall.Exec(path, argv, os.Environ())
}

// ErrNotOnPath is a resume whose agent isn't installed, or isn't on this PATH.
var ErrNotOnPath = errors.New("not found on PATH")

// Check fails if s can't be resumed with argv: its folder is gone or the
// program isn't on PATH. It returns the program's path.
func Check(s Session, argv []string, lookPath func(string) (string, error)) (string, error) {
	if err := CheckDir(s); err != nil {
		return "", err
	}
	path, err := lookPath(argv[0])
	if err != nil {
		return "", fmt.Errorf("%s %w", argv[0], ErrNotOnPath)
	}
	return path, nil
}

// CheckDir fails if the session's folder is gone.
func CheckDir(s Session) error {
	if _, err := os.Stat(s.Dir); err != nil {
		return fmt.Errorf("folder no longer exists: %s", s.Dir)
	}
	return nil
}
