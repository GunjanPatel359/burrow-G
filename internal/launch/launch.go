// Package launch opens a command in a new terminal tab.
// Each supported terminal lives in its own file (gnome.go, tmux.go, …).
package launch

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Terminal can open a command in a new tab.
type Terminal interface {
	Name() string
	OpenTab(dir, title string, argv []string) error
}

// Detect returns the terminal we are running in, or nil if it is not supported.
func Detect(getenv func(string) string) Terminal {
	// tmux first: its windows open inside tmux, whichever terminal or IDE tmux runs in.
	// tmux sets TERM to tmux* or screen* in its panes; a program started from tmux
	// (an IDE) inherits TMUX but sets its own TERM, and must not open hidden windows.
	term := getenv("TERM")
	if getenv("TMUX") != "" && (strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "screen")) {
		return tmux{run: run}
	}
	if getenv("TERMINAL_EMULATOR") != "" { // IDE terminals (GoLand: JetBrains-JediTerm)
		return nil
	}
	if getenv("GNOME_TERMINAL_SCREEN") != "" || getenv("GNOME_TERMINAL_SERVICE") != "" {
		return gnome{run: start}
	}
	return nil
}

// start launches a program without waiting for it to finish.
func start(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = nil, nil
	cmd.Env = os.Environ()
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// runLimit bounds run: a stuck tmux server must not leave "opening…" on screen forever.
const runLimit = 5 * time.Second

// run waits for a program that returns at once (tmux), so its error message
// reaches the status line instead of being lost.
func run(name string, args ...string) error {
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
