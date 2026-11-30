---
title: "Session pages turn only with pgdown and pgup, by replacing the list's page bindings"
author: Ratatoskr2307
date: 2026-11-30
branch: tui-page-keys
id: l-3b9d51e7
scope: repo
status: active
src: agent
touches:
  - "internal/tui/components/sessionlist/model.go"
  - "internal/tui/components/agentlist/model.go"
---

## Decided
- `bubbles/list` turns pages with → l pgdown f d and ← h pgup b u by default. In the sessions pane the app takes ← and h (back to agents) and b (bookmark) first, so → turned a page that ← couldn't turn back. Both lists now turn pages only with pgdown and pgup (the user's choice); ↑/↓ still scroll past a page.
- Single letters (d, f, u) stay free for commands, e.g. a delete key for #30.

## Tried and ruled out
- `KeyMap.NextPage.SetEnabled(false)` in `New`: the list turns page keys back on (`updateKeybindings`, `SetEnabled(TotalPages > 1)`) whenever items or size change. Replace the bindings with `key.NewBinding(key.WithKeys("pgdown"))` instead.
- Removing paging entirely: pgup/pgdn are the expected keys for a long list and clash with nothing.

## Watch out
- Any other `bubbles/list` default key (g/G, home/end) still reaches a list the app forwards keys to; check `list.DefaultKeyMap` before giving a letter a new meaning.
