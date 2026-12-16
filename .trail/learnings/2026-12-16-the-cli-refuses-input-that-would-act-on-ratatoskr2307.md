---
title: "The CLI refuses input that would act on the wrong thing: an empty id, an empty -o, special files"
author: Ratatoskr2307
date: 2026-12-16
branch: ai/fix-96
id: l-70e2369c
scope: repo
status: active
src: agent
touches:
  - "cmd/burrow-g/commands.go"
  - "cmd/burrow-g/export.go"
  - "cmd/burrow-g/export_test.go"
  - "cmd/burrow-g/main.go"
---

## Decided
- `resume ""` is a usage error. `db.Find` with an empty prefix matches every row, so with one indexed session it resumed that session (#98, fixes #95). A whitespace-only prefix already failed as "not found".
- `export <id> [-o file]` (#99, fixes #96) refuses an empty or repeated `-o`. With `-o "$OUT"` and `OUT` unset, the whole session would go to stdout.
- `-o` follows a symlink to the file it names, and refuses a device or FIFO. The write goes through a temp file and a rename, and the rename replaced whatever the path was: as root, `-o /dev/null` would replace `/dev/null`.
- File errors name the path the user gave, not the hidden temp file.

## Tried and ruled out
Reusing the TUI's `writePrivate`. It chmods the target folder to 700, which is wrong for a folder the user chose, such as `.`.

## Watch out
Never point `-o` at a real `/dev` node while testing as root. A review run did, replaced `/dev/full`, and had to recreate it with `mknod`. Use a FIFO and a symlink in `t.TempDir()`.
