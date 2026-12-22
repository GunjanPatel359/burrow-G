# Terminal UI

## Overview

The Bubble Tea app: an agents pane, a sessions pane with search, a details box, a status bar and the `ctrl+k` command bar. `Run` returns the session to resume in this terminal (or nil), and `cmd/burrow-g/main.go` does the resume after the UI exits. New to Bubble Tea? Read `docs/bubbletea-cheatsheet.md`.

## Key files

| File | Owns |
|---|---|
| `app.go` | `model`, `Update` (key routing), `apply` (command events), `Run` |
| `commands.go` | background jobs (`tea.Cmd`): refresh, open tab, bookmark, label, delete to and restore from the trash, delete from the trash for good (`purgeTrashed`) |
| `messages.go` | messages the app sends itself (`refreshedMsg`, …) |
| `keys.go`, `layout.go` | key bindings, sizing of panes |
| `background.go` | sets the terminal background for the theme, restores it on exit |
| `components/<name>/model.go` | agentlist, sessionlist, details, statusbar, commandbar, picker (the `e` dialog), labelpicker (the `l` popup); each its own model |
| `theme/palettes.go`, `theme/theme.go` | 31 palettes; `theme.Get` turns one into styles |
| `theme/env.go`, `theme/looks.go`, `theme/glyphs.go`, `theme/layout.go` | color depth and locale (`theme.Env`), the shared 16 color and no color looks, Unicode and ASCII glyph sets, layout sizes |
| `ui/` | shared drawing pieces (`Row`, `PaneHeader`, `KeyHints`, `StatusDot`, `Dialog`, `EmptyState`, …), each drawn from a `theme.Theme` |

## Conventions

- Design system: draw everything to `docs/design.md` (tokens, glyphs, primitives, states, copy). Colors, symbols and sizes live only in `theme/`; outside it, code draws through `ui` and theme styles and never names a color or a literal glyph (review enforces this; the `rg` check is in `docs/design.md`).
- Only the jobs in `commands.go` touch the database or agents' files, and they run as `tea.Cmd`, never inside `Update`. Each returns a message from `messages.go` carrying its error.
- Components keep their own messages (e.g. `agentlist.SelectedMsg`) and own `Update`; the app forwards keys to the focused pane.
- The open command bar, the open `e` dialog (picker) and the open `l` popup (labelpicker) take every key first; `ctrl+c` always quits.
- Errors go to the status bar (`m.status.Error`), never panics or prints.
- Tests drive the real model: `testModel`/`testModelWith` with a `fakeSource` and a temp database, then `press`, `pressAll`, `deliver` to feed keys and messages.
- Adding a theme: a palette in `theme/palettes.go` filling all 11 slots (each a `Tone` with hex and 256 index) that passes `go test ./internal/tui/theme` (contrast and calm included), then the README theme list.
- Status work: batch the `tea.Cmd` that `m.status.Busy` returns with the job, or the spinner never ticks.

## Gotchas

- A label's list (`m.label`, spec 0007) mixes agents, and `m.agent` still names the agent last selected. Anything done to a session gets its agent from `sourceOf(s)`, never `m.agent`. Reload the sessions pane with `reload`, which picks the trash, the label or the agent; `loadAgents` first, as it drops `m.label` when the label was deleted. `d` on a label row sets `m.dropping`, a question answered like `m.deleting` below.
- `enter` opens a new tab only when the terminal can (`m.terminal.NewTabs()`: tmux, kitty, WezTerm, Konsole, GNOME, macOS Terminal and iTerm2); otherwise it resumes in place, like `o`. The terminal is never nil: `terminal.Plain` stands for "no tabs", and under sudo it is always `Plain`.
- In the trash view (`m.inTrash`, the Trash row under the agents) the sessions pane lists `db.Trashed` items and `m.agent` still names the last agent. Anything that reloads the sessions pane calls `reload`, not `loadSessions`, or the trash view is replaced by that agent's list. `d` sets `m.deleting`, `d` on a label row sets `m.dropping`, and `x` or the `empty-trash` command sets `m.purging` (delete for good, through `trash.Empty`); the next key answers it: only `y` deletes. Opening the command bar answers no, because a command's status would hide the question while it stayed armed. A restore lists the session again through `db.Untrash`, not a refresh: refreshes stay at startup and `r`.
- A failed refresh stays in `m.refreshErrs` under its agent until that agent's next good refresh: the agents pane draws `!` before its count, and selecting it puts the error in the status bar, since its list may be stale (#120).
- The labels popup (spec 0007) stays open while its changes run: `labeledMsg` reloads the agents pane and the list (the row's tags) and calls `syncLabeling`, and so does a refresh, so its counts stay current. It labels `m.labeled`, the session it was opened on, not the one under the cursor now. Labels load with the agents pane (`loadLabels`); the trash sets none, so its search ignores them.
- The theme preview must be dropped back to `m.saved` on close and after a run, or a previewed theme sticks.
- `bg.restore()` runs before `main` resumes a session, so the agent starts with the user's own background.
- Measure and cut text from agents (titles, folders, commands) with `ui.Width` and `ui.Fit`, not `lipgloss.Width` or `helpers.Truncate` (runes). Terminals draw skin tones, ZWJ emoji and Indic scripts wider than `lipgloss.Width` counts, and a row wider than the window used to wrap and corrupt the screen (#21). lipgloss (`JoinHorizontal`, `Style.Width/Height`) pads by its own count and can push such a line past the window again, so `View` clips every frame line with `ui.Clip`; test frames, not just rows (`layout_test.go`). `Run` also turns autowrap off (`autowrap.go`) as the last safety net.
- `Run` reads the color depth, the locale and the terminal background before `tea.NewProgram`: the background query reads from the terminal and would race with Bubble Tea's input. Tests pass a fixed `theme.Env` and a `dark` func to `newModel` instead.

## Agent skills

- [bubbletea](../../.agents/skills/bubbletea/): `ggprompts/tfe`, Bubble Tea and Lip Gloss patterns (Elm architecture, pane layouts, key and mouse handling, components). Its templates are general; this doc's conventions win where they differ.

_Drafted by /audit from the repo, worth a quick human pass. Edit freely: once a line stops matching this draft, later runs treat it as curated and will flag rather than overwrite it._
