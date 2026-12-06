---
title: "Themes draw with one accent and are tested for calm, not just contrast"
author: Gunjan
date: 2026-12-06
branch: theme/calm-pass
id: l-faff53e5
scope: repo
status: active
src: agent
touches:
  - CHANGELOG.md
  - README.md
  - docs/design.md
  - internal/tui/AGENTS.md
  - internal/tui/app_test.go
  - internal/tui/components/agentlist/model.go
  - internal/tui/components/commandbar/model.go
  - internal/tui/components/commandbar/model_test.go
  - internal/tui/components/details/model.go
  - internal/tui/components/sessionlist/model.go
---

## Decided
Each theme has one accent color: headers, the selection marker, bookmark stars, search matches, keys in hints and the focused panel's frame all use Accent. Folders and details labels are Muted. So the palette slots Info, Label and Match were removed (14 to 11 slots). The selected row is Background with 13% of Accent (unfocused: 6% of Text), stored in each palette so the contrast test checks what is really drawn; when a foreground fails on it, the tint is reduced rather than the foreground moved.

A second test, TestPalettesAreCalm, keeps themes easy on the eyes: Background, Surface and both selections at OKLCH chroma 0.06 or less, Background lightness 0.17 to 0.97 (no pure white or black), Accent chroma 0.17 or less (nothing neon). The rules came from asking three AI reviewers about calm palettes; they agreed on these.

New themes start from monkeytype themes, adjusted to the rules (the user wanted the colour families, not exact copies); cocoa is original.

## Tried and ruled out
- Half-height rows (▄ ▀) as padding inside panels, and thin edge lines (▔ ▁ ▏ ▕) for a little air inside the frame: the user found both odd. Heavy frames (┏━┓) with the title in the top edge won; one space inside each side, no empty rows.
- Shading the details panel with Surface plus a frame: the shade showed under the frame's corners.

## Watch out
- An Underline style makes lipgloss draw each rune separately (it skips underlining spaces), so a highlighted run is no longer one escape sequence. Match is bold, not underlined.
- lipgloss/termenv round some hex channels down (#7aa2f7 is drawn 121;162;247). Tests that look for a color in output should build the code with termenv.TrueColor.Color(hex).Sequence(false), not parse the hex themselves.
- textinput draws its prompt, text and cursor in the terminal's own colors unless every style is set; the theme sets no default foreground, so set them in SetTheme.

In the code: internal/tui/theme/palettes.go, internal/tui/theme/palettes_test.go (drawnOn, TestPalettesAreCalm, oklch), internal/tui/ui/panel.go, internal/tui/components/commandbar/model.go (SetTheme).
