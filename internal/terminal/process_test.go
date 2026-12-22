package terminal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRun_ReturnsErrorOutput(t *testing.T) {
	err := Run("sh", "-c", "echo 'no server running on /tmp/tmux-0/default' >&2; exit 1")
	if err == nil || err.Error() != "sh: no server running on /tmp/tmux-0/default" {
		t.Errorf("got %v, want the program's error output", err)
	}
	if err := Run("sh", "-c", "exit 1"); err == nil || err.Error() != "sh: exit status 1" {
		t.Errorf("silent failure: got %v, want sh: exit status 1", err)
	}
	if err := Run("true"); err != nil {
		t.Errorf("success: got %v", err)
	}
}

// The Automation prompt needs a person to answer, so it gets much longer than Run.
func TestRunPrompt(t *testing.T) {
	if promptLimit <= runLimit {
		t.Errorf("promptLimit %v must be longer than runLimit %v", promptLimit, runLimit)
	}
	if err := RunPrompt("true"); err != nil {
		t.Errorf("success: got %v", err)
	}
	if err := RunPrompt("sh", "-c", "echo 'not authorized' >&2; exit 1"); err == nil || err.Error() != "sh: not authorized" {
		t.Errorf("got %v, want the program's error output", err)
	}
}

// A stuck tmux server never answers; Run must give up instead of leaving the status line waiting.
func TestRunWithin_GivesUp(t *testing.T) {
	begin := time.Now()
	_, err := runWithin(100*time.Millisecond, "sleep", "5")
	if err == nil || err.Error() != "sleep: no answer after 100ms" {
		t.Errorf("got %v, want sleep: no answer after 100ms", err)
	}
	if took := time.Since(begin); took > 2*time.Second {
		t.Errorf("took %v, want it to stop at the limit", took)
	}
}

// WezTerm prints the new pane's id; Output hands it back.
func TestOutput_ReturnsStdout(t *testing.T) {
	out, err := Output("sh", "-c", "echo 42; echo ignored >&2")
	if err != nil || out != "42\n" {
		t.Errorf("got %q, %v; want \"42\\n\", nil", out, err)
	}
	if _, err := Output("sh", "-c", "echo 'no running instance' >&2; exit 1"); err == nil || err.Error() != "sh: no running instance" {
		t.Errorf("got %v, want the program's error output", err)
	}
}

// Closing burrow-G's terminal hangs up its process group. A Konsole that became
// a new window (single process off) must not be in it, or it closes with burrow-G.
func TestStart_OwnProcessGroup(t *testing.T) {
	if _, err := exec.LookPath("ps"); err != nil {
		t.Skip("needs ps")
	}
	file := filepath.Join(t.TempDir(), "pgid")
	if err := Start("sh", "-c", `ps -o pgid= -p $$ > "$0.tmp" && mv "$0.tmp" "$0"`, file); err != nil {
		t.Fatal(err)
	}
	var out []byte
	for i := 0; i < 100 && len(out) == 0; i++ {
		time.Sleep(20 * time.Millisecond)
		out, _ = os.ReadFile(file)
	}
	pgid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatalf("child's process group: %q", out)
	}
	if pgid == syscall.Getpgrp() {
		t.Errorf("child shares our process group %d", pgid)
	}
}
