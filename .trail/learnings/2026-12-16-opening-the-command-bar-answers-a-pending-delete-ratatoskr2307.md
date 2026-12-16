---
title: "Opening the command bar answers a pending delete question with no"
author: Ratatoskr2307
date: 2026-12-16
branch: ai/fix-78
id: l-e0f74f06
scope: repo
status: active
src: agent
touches:
  - "internal/tui/app.go"
  - "internal/tui/trash_test.go"
  - "internal/trash/trash.go"
  - "internal/command/commands/emptytrash.go"
---

## Decided
`d` sets `m.deleting` (move to the trash). `x` in Trash and the `empty-trash` command set `m.purging` (delete for good, #81, fixes #78). The next key answers the question, and only `y` deletes. `ctrl+k` is handled before those checks, so opening the bar now clears both questions, like any other key. `askPurge` closes help first, or help would take the `y`. `trash.Empty(store, dir, which)` is the one removal loop; `Expire` passes it its 30-day test.

## Tried and ruled out
Leaving the question armed while the bar runs a command, which was the behaviour on main before #81. The command's status replaced the question text, but the `y yes · n no` hints and the armed question stayed. A later `y` moved the session to the trash, or with #81's first version deleted it for good, with no question on screen. Reproduced in tmux: `d`, then `ctrl+k`, `theme nord`, Enter, then `y`. Opening search with `/` already cancelled it.

## Watch out
A test that runs a theme command through `deliver` waits about 5 s for the status timer. Open the bar and close it with `esc` instead. A background job's status that arrives while a question is up can still replace its text. That isn't handled.
