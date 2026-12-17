# Terminals

## Overview

The terminal burrow-G runs in decides what `enter` does: open the session in a new tab or window, or resume it in place. `terminal.go` holds the `Terminal` interface, `Detect` and `Plain`. Each terminal lives in its own folder with a `Terminal` struct. `cmd/burrow-g/main.go` lists them in `terminals`, in the order `Detect` tries them, and passes the result to the TUI.

## Key files

| File | Owns |
|---|---|
| `terminal.go` | `Terminal` (`Name`, `Detect`, `NewTabs`, `OpenTab`), `Detect`, `Plain` |
| `process.go` | `Start` (keeps running, in a session of its own: gnome-terminal, konsole), `Run` (waits, 5 s limit, returns the program's error: tmux, kitty), `Output` (`Run` that also returns what was printed: wezterm) |
| `shell.go` | `WithPath`: wraps the agent command with burrow-G's `PATH` through a `sh` found on `PATH` |
| `gnome/` | GNOME Terminal tabs: `gnome-terminal --tab` |
| `tmux/` | tmux windows: `tmux new-window`, with `#` and trailing `;` escaped |
| `kitty/` | kitty tabs: `kitty @ --to $KITTY_LISTEN_ON launch --type=tab`; an error without a socket |
| `wezterm/` | WezTerm tabs: `wezterm cli spawn`, then `cli set-tab-title` on the pane it printed |
| `konsole/` | Konsole tabs: `konsole --new-tab -p tabtitle=…`, with `%` and `;` kept literal |

## Conventions

- Adding a terminal: a new folder with `<name>.go` (a `Terminal` struct with `Name`, `Detect`, `NewTabs`, `OpenTab`) and its test, then one line in `terminals` in `cmd/burrow-g/main.go` and a row in `TestTerminalsOrder` (`cmd/burrow-g/main_test.go`).
- The process call is a `Run` field set in main.go (`terminal.Start` or `terminal.Run`; `Output` for wezterm), so tests fake it. A terminal that needs its variables in `OpenTab` (kitty's socket, WezTerm's folder, PATH for kitty, WezTerm and Konsole) gets a `Getenv` field too. Terminals that wrap with `terminal.WithPath` get a `LookPath` field set to `exec.LookPath` in main.go. Terminal folders never import each other, and `terminal` never imports them.
- The terminal is never nil: `Plain` means no tabs. Check `NewTabs()`, not nil.
- Only terminal behaviour lives here. Files, folders and resuming in place (`session.Resume`: `chdir` + `exec`) depend on the operating system, not the terminal.

## Gotchas

- Order matters. tmux comes first: it runs inside other terminals and IDEs, and its window opens inside tmux. `Plain` comes before the other terminals: ssh, screen and IDE terminals (JetBrains, VS Code) inherit their variables, and a tab would open in a window the user can't see. GNOME comes last: terminals started from GNOME Terminal inherit its variables.
- A terminal started from kitty keeps `KITTY_WINDOW_ID`, so kitty is only detected with `TERM=xterm-kitty`. WezTerm and Konsole both use `xterm-256color`: a Konsole started from WezTerm counts as WezTerm.
- kitty: without `KITTY_LISTEN_ON`, `kitty @` talks through the terminal and the TUI would swallow its answer, so `OpenTab` returns an error instead (remote control is off by default).
- Konsole opens a tab only with "single process" on (off by default), otherwise a new window that keeps running; hence `Start`, and its own session so closing burrow-G's terminal doesn't close it. Its D-Bus `runCommand` needs a security-sensitive setting, so it isn't used.
- A program started from a tmux pane inherits `TMUX` but sets its own `TERM`, so tmux is only detected when `TERM` starts with `tmux` or `screen`. A `default-terminal` like `xterm-256color` is therefore not detected as tmux.
- A tmux command with several arguments needs tmux 3.0 or newer.
- WezTerm and Konsole (with single process on) spawn tabs with their own `PATH`, not burrow-G's, so their arguments run the command through `sh` with burrow-G's `PATH` (`$1` before `exec "$@"`). `terminal.WithPath` finds `sh` with `exec.LookPath` rather than a fixed `/bin/sh`, so Nix-style or restricted systems work; without `sh` it runs the command directly.
