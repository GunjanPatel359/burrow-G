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
  - "internal/tui/layout.go"
  - "internal/tui/ui/dialog.go"
---

## Decided
Issue #21: ui.Width counts each grapheme cluster as max(grapheme width, sum of runewidth.RuneWidth of its codepoints), and ui.Fit cuts by it between whole clusters. Overcounting only shifts the time column left; undercounting by one column wraps the row and corrupts the screen. View clips every frame line with ui.Clip, and tui.Run also sends ESC[?7l (autowrap off) and ESC[?7h on exit, because no single measure matches every terminal.

## Tried and ruled out
Better measurement alone: the JetBrains classic terminal draws ZWJ emoji, keycaps, tag flags and ZWSP wider than either model, and the reworked one draws flags as 4 columns. x/ansi's StringWidthWc and TruncateWc look per-codepoint but still group by grapheme cluster (runewidth.StringWidth is cluster aware too); only runewidth.RuneWidth per rune gives the VTE view.

## Watch out
Bubble Tea redraws only changed lines and moves down with relative newlines, so one wrapped row shifts every later frame; the damage builds up as you move. Its own ansi.Truncate uses the same grapheme measure, so it can't catch this. expect_tui strips ANSI and can't see a wrap; reproduce in a real emulator (GNU screen in a sized pty worked).

Fitting rows is not enough: lipgloss JoinHorizontal and Style.Height pad a pane to its widest line by grapheme count, which added the skin tone's 12 columns back as trailing spaces (frame line 132 wide in a 120 window). Test whole frames (internal/tui/layout_test.go). GNU screen clips such a line silently; the JetBrains terminal showed the start of that line blanked (agent label gone) with autowrap off, so screen-based QA can't catch it.

Don't use go-runewidth's package-level RuneWidth: its default condition follows LANG/LC_ALL, and under ja, zh or ko it counts ambiguous characters (the frame's ─ │ ▌ … · ★) as 2, so Width counted frame lines double and Clip cut them in half. ui/text.go uses a fixed condition (EastAsianWidth false); run `LANG=ja_JP.UTF-8 go test ./internal/tui/...` after touching widths.
