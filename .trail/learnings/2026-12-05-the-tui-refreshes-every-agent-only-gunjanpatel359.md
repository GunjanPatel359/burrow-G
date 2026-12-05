---
title: "The TUI refreshes every agent only at startup and on r, never when moving between agents"
author: GunjanPatel359
date: 2026-12-05
branch: cli/list-json
id: l-802ca93e
scope: repo
status: active
src: agent
touches:
  - "internal/tui/app.go#refreshAll"
  - "internal/tui/app.go#selectAgent"
---

## Decided
Startup and `r` (or `:refresh`) refresh every agent in the background; moving between agents only reads the saved index (#67, fixes #28). Before, only the first agent was refreshed at startup, so the others showed the count from their last visit, or 0 on a first launch.

## Tried and ruled out
Refreshing the agent you move to, on every move: it re-read files on each cursor step and still left the other agents' counts stale.

## Watch out
A session started in another agent while burrow-G is open appears only after `r`. That is intended: no refresh happens anywhere else. The status line reports only the selected agent's refresh result, so an agent you never use doesn't show an error on every launch.

In the code: `refreshAll` batches one `refresh` per source; `Init` and the `Refresh` event call it; `selectAgent` only calls `loadSessions`. Test: `TestRefreshOnlyAtStartAndR`.
