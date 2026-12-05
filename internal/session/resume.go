package session

import (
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

// Check fails if s can't be resumed with argv: its folder is gone or the
// program isn't on PATH. It returns the program's path.
func Check(s Session, argv []string, lookPath func(string) (string, error)) (string, error) {
	if err := CheckDir(s); err != nil {
		return "", err
	}
	path, err := lookPath(argv[0])
	if err != nil {
		return "", fmt.Errorf("%s not found on PATH", argv[0])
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
