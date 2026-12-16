---
title: "Agents' folders follow the agents' own variables, burrow-G's own data does not move"
author: Ratatoskr2307
date: 2026-12-16
branch: ai/fix-89
id: l-d3f47b0d
scope: repo
status: active
src: agent
touches:
  - "cmd/burrow-g/main.go"
  - "cmd/burrow-g/main_test.go"
  - "internal/helpers/files.go"
  - "AGENTS.md"
---

## Decided
`agentSources(getenv, home)` in `cmd/burrow-g/main.go` reads Claude from `$CLAUDE_CONFIG_DIR`, Codex from `$CODEX_HOME` and OpenCode's database from `$XDG_DATA_HOME/opencode/` when they are set to an absolute path. A relative value is ignored, because it would depend on the folder burrow-G runs in. Under `sudo` the three are unset after HOME becomes root's (#91, fixes #89). `helpers.DataDir` stays `~/.local/share/burrow-g`.

## Tried and ruled out
Making burrow-G's own data follow `XDG_DATA_HOME` (the first version of #91). The index, bookmarks, theme and trash would move with no migration, so they seemed to vanish, and the old trash would never expire. `TestDataDir` also failed whenever the variable was set.

## Watch out
- Checked in the installed binaries: the Claude CLI uses "CLAUDE_CONFIG_DIR or ~/.claude", and OpenCode falls back from `XDG_DATA_HOME` to `~/.local/share`. `CODEX_HOME` comes from Codex's docs only.
- Qoder isn't done. `qodercli` builds its folder from `QODER_CONFIG_DIR`, `QODER_CLI_HOME` and `QODER_CONFIG_DIR_NAME`, and it is unverified whether `projects/` follows them.
