package terminal

import (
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

// A stuck tmux server never answers; Run must give up instead of leaving the status line waiting.
func TestRunWithin_GivesUp(t *testing.T) {
	begin := time.Now()
	err := runWithin(100*time.Millisecond, "sleep", "5")
	if err == nil || err.Error() != "sleep: no answer after 100ms" {
		t.Errorf("got %v, want sleep: no answer after 100ms", err)
	}
	if took := time.Since(begin); took > 2*time.Second {
		t.Errorf("took %v, want it to stop at the limit", took)
	}
}
