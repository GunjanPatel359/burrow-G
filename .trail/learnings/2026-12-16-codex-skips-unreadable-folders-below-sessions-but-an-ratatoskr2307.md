---
title: "Codex skips unreadable folders below sessions/, but an unreadable sessions/ is an error"
author: Ratatoskr2307
date: 2026-12-16
branch: ai/fix-103
id: l-98181aaf
scope: repo
status: active
src: agent
touches:
  - "internal/agents/codex/source.go"
  - "internal/agents/codex/export.go"
  - "internal/agents/codex/source_test.go"
---

## Decided
`List` and `rolloutFiles` walk `~/.codex/sessions` with `filepath.WalkDir`. A walk error below `sessions/` is skipped (`fs.SkipDir` for a folder, `nil` for a file), so one unreadable date folder no longer fails the whole refresh (#104, fixes #103). An error on `sessions/` itself (`path == dir`) is still returned. `rolloutFiles` now visits every folder to find all copies of an id (#102), so it needs the same skip, or one unreadable folder fails Trash, Restore and Export of an unrelated session.

## Tried and ruled out
Skipping every walk error, the root included (the first version of #104). An unreadable `sessions/` then returned an empty list with no error. `db.Refresh` saved it, and `Save` deletes the agent's rows first, so every saved Codex session was wiped. Returning the error keeps the saved list.

## Watch out
`chmod 000` means nothing to root. The tests use an `unreadable(t, dir)` helper that skips when `os.ReadDir` still works, so they skip as root and in some containers. To see them run, build with `go test -c`, copy `testdata/` next to the binary, and run it as an unprivileged user (e.g. `runuser -u nobody`).
