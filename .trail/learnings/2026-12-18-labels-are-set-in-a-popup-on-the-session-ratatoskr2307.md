---
title: "Labels are set in a popup on the session; there is no list of a label's sessions"
author: Ratatoskr2307
date: 2026-12-18
branch: session-labels
id: l-3af17f52
scope: repo
status: active
src: agent
touches:
  - "internal/tui/components/labelpicker/model.go"
  - "internal/tui/app.go"
  - "internal/db/labels.go"
  - "docs/specs/0007-session-labels/index.md"
---

## Decided
- `l` on a session opens `components/labelpicker`: search, add, remove, make and delete (`ctrl+d`, asks in the popup) labels. Labels group sessions only through `/`, which matches them; rows show up to three. The user's call on PR #112.
- Typing always goes to the popup's line (names have spaces), so `enter` toggles and only the arrows move. The create row comes after the matches: part of a name and `enter` takes the first match, never makes a typo label.
- A label lives in `label_names` until deleted, so one can stay unused.

## Tried and ruled out
- The command bar (`label`, `new-label`, `delete-label`) and a row per label under the agents that listed its sessions from every agent. Built and shipped to the PR first, then dropped: a mixed-agent list made every session action find its agent by session (`sourceOf`), reloads pick between agent, label and trash, and refresh errors from any agent matter. Enter on an empty `label ` line also took the first suggestion and removed a label.

## Watch out
- Names compare as SQLite `NOCASE` does: ASCII letters only. The popup uses its own `sameName`, not `strings.EqualFold`, or "Éte" next to "éte" would get no create row.
- A `textinput` pads itself to its `Width` and scrolls only in `Update`: set the width ahead (`SetSize`, from `ui.PickLine`), not in `View`.
