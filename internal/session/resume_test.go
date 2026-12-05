package session

import (
	"errors"
	"strings"
	"testing"
)

func TestResume_MissingFolder(t *testing.T) {
	err := Resume(Session{Dir: "/nonexistent/dir"}, []string{"true"})
	if err == nil || !strings.Contains(err.Error(), "folder no longer exists") {
		t.Errorf("err = %v, want 'folder no longer exists'", err)
	}
}

func TestCheckDir(t *testing.T) {
	if err := CheckDir(Session{Dir: t.TempDir()}); err != nil {
		t.Errorf("existing folder: %v", err)
	}
	if err := CheckDir(Session{Dir: "/nonexistent/dir"}); err == nil || !strings.Contains(err.Error(), "folder no longer exists") {
		t.Errorf("missing folder: err = %v", err)
	}
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	found := func(name string) (string, error) { return "/bin/" + name, nil }
	missing := func(string) (string, error) { return "", errors.New("not found") }

	if path, err := Check(Session{Dir: dir}, []string{"claude"}, found); err != nil || path != "/bin/claude" {
		t.Errorf("resumable: %q, %v", path, err)
	}
	if _, err := Check(Session{Dir: "/nonexistent/dir"}, []string{"claude"}, found); err == nil || !strings.Contains(err.Error(), "folder no longer exists") {
		t.Errorf("folder gone: err = %v", err)
	}
	if _, err := Check(Session{Dir: dir}, []string{"claude"}, missing); err == nil || err.Error() != "claude not found on PATH" {
		t.Errorf("program missing: err = %v", err)
	}
}

func TestResume_UnknownCommand(t *testing.T) {
	err := Resume(Session{Dir: t.TempDir()}, []string{"no-such-agent-cli-xyz"})
	if err == nil {
		t.Error("want an error for a command that isn't installed")
	}
}
