---
title: "Trash across filesystems stays an error, never a copy"
author: Ratatoskr2307
date: 2026-12-16
branch: ai/fix-83
id: l-08e9dcc1
scope: repo
status: active
src: agent
touches:
  - "internal/agents/agents.go"
---

## Decided
Spec 0006, rule 3: a rename across disks fails with `EXDEV` and is reported. Nothing moves and nothing is lost. #83 was closed as not planned and PR #84 was closed.

## Tried and ruled out
Copy then remove on `EXDEV` (PR #84). Copied files get a new mtime, and the readers use mtime as the session's last-used time, so a session trashed and restored across disks jumps to the top of the list. This was checked with a real tmpfs to ext4 move. A failed removal after a whole copy also leaves the session split between the trash and the agent's folder, and a read-only folder can't be filled. Changing this needs a spec change first.

## Watch out
Since #91, agents can be relocated with `CLAUDE_CONFIG_DIR`, `CODEX_HOME` and `XDG_DATA_HOME`, so a cross-disk setup is more likely. `d` then reports the error, which is safe.
