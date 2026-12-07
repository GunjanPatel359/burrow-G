package terminal

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// How terminals run their command: Start for one that keeps running
// (gnome-terminal), Run for one that returns at once and may print an error
// (tmux).

// Start launches a program without waiting for it to finish, in a session of
// its own: closing burrow-G's terminal hangs up burrow-G's process group, which
// would close what it started (a terminal window and the agent in it).
func Start(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = nil, nil
	cmd.Env = os.Environ()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// runLimit bounds Run: a stuck tmux server must not leave "opening…" on screen forever.
const runLimit = 5 * time.Second

// Run waits for a program that returns at once (tmux), so its error message
// reaches the status line instead of being lost.
func Run(name string, args ...string) error {
	return runWithin(runLimit, name, args...)
}

func runWithin(limit time.Duration, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stderr = &stderr
	cmd.WaitDelay = time.Second // don't wait on children that keep stderr open
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%s: no answer after %s", name, limit)
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("%s: %s", name, msg)
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
