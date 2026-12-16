---
title: "Agents' SQLite files are opened through a URL-escaped read-only URI"
author: Ratatoskr2307
date: 2026-12-16
branch: ai/fix-94
id: l-d0dd1258
scope: repo
status: active
src: agent
touches:
  - "internal/agents/agents.go"
  - "internal/agents/opencode/source.go"
  - "internal/agents/copilot/source.go"
  - "internal/agents/copilot/export.go"
---

## Decided
OpenCode and Copilot open their databases with `agents.ReadOnlyDSN(path)`, which builds `file:///<path>?mode=ro` with `net/url` (#97, fixes #94). Use it for any new SQLite reader.

## Watch out
The old DSN, `"file:"+path+"?mode=ro"`, was not escaped. With `modernc.org/sqlite`:
- A `#` or `?` in the path opened a different path read-write, and created an empty database file next to the agent's folder. That breaks the rule that agents' files are only read.
- A `%41` in the path failed to open.

This only matters when the home path holds those characters, but the failure writes a file. A plain (non-URI) path is split at `?` by the driver, so a test can't create a database under such a name directly. Create it under a plain name and rename the folder.
