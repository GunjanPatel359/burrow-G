---
title: "Wide titles are measured as the widest any terminal draws them, and autowrap is off as the safety net"
author: Ratatoskr2307
date: 2026-11-30
branch: tui-wide-titles
id: l-5313c3a8
scope: repo
status: active
src: agent
touches:
  - "internal/tui/ui/text.go"
  - "internal/tui/autowrap.go"
  - "internal/tui/ui/row.go"
  - "internal/tui/components/sessionlist/model.go"
  - "internal/tui/components/details/model.go"
---

## Decided
Issue #21: ui.Width counts each grapheme cluster as max(grapheme width, sum of runewidth.RuneWidth of its codepoints), and ui.Fit cuts by it between whole clusters. Overcounting only shifts the time column left; undercounting by one column wraps the row and corrupts the screen. tui.Run also sends ESC[?7l (autowrap off) and ESC[?7h on exit, because no single measure matches every terminal.

## Tried and ruled out
Better measurement alone: the JetBrains classic terminal draws ZWJ emoji, keycaps, tag flags and ZWSP wider than either model, and the reworked one draws flags as 4 columns. x/ansi's StringWidthWc and TruncateWc look per-codepoint but still group by grapheme cluster (runewidth.StringWidth is cluster aware too); only runewidth.RuneWidth per rune gives the VTE view.

## Watch out
Bubble Tea redraws only changed lines and moves down with relative newlines, so one wrapped row shifts every later frame; the damage builds up as you move. Its own ansi.Truncate uses the same grapheme measure, so it can't catch this. expect_tui strips ANSI and can't see a wrap; reproduce in a real emulator (GNU screen in a sized pty worked).
