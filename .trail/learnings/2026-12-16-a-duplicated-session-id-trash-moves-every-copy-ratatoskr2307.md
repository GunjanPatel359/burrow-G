---
title: "A duplicated session id: Trash moves every copy, Export reads the newest"
author: Ratatoskr2307
date: 2026-12-16
branch: ai/fix-100
id: l-31fb3926
scope: repo
status: active
src: agent
touches:
  - "internal/agents/codex/export.go"
  - "internal/agents/codex/source.go"
  - "internal/agents/claude/export.go"
  - "internal/agents/claude/source.go"
  - "internal/agents/qoder/export.go"
  - "internal/agents/qoder/source.go"
---

## Decided
One session id can sit in more than one file: Claude and Qoder under two project folders, or a copied Codex rollout. `db.Save` keeps the copy with the newest `last_used`, which is the file's mtime. So:
- Trash and Restore move every copy in one `agents.Move` call. Its overwrite check and rollback then cover all of them, and no copy is left behind to list the session again (Codex: #102, fixes #100; Claude already did this).
- Export reads the copy with the newest mtime, the one the list shows (Claude and Qoder: #93, fixes #92; Codex: #102).

## Tried and ruled out
A shared `moveRollouts` helper between Codex `Trash`/`Restore` and `agents.Move`. `internal/agents/AGENTS.md` asks each method to work out its own paths and call `agents.Move` directly, so it was inlined.

## Watch out
`filepath.Glob` returns matches in lexical order, so `copies[0]` could be the stale copy. Duplicated ids are rare: there were none in the real Claude data checked, and Codex is untested against real sessions. The newest-copy choice looks only at mtime, so it could pick a copy `List` skipped (no `cwd` yet). That was accepted as harmless.
