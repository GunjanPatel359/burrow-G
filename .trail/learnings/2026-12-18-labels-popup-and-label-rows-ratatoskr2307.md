---
title: "Labels: a popup on the session sets them, label rows in the agents pane list and delete them"
author: Ratatoskr2307
date: 2026-12-18
branch: session-labels
id: l-3af17f52
scope: repo
status: active
src: agent
touches:
  - "internal/tui/components/labelpicker/model.go"
  - "internal/tui/components/agentlist/model.go"
  - "internal/tui/app.go"
  - "internal/db/labels.go"
  - "internal/label/name.go"
  - "internal/command/commands/label.go"
  - "docs/specs/0007-session-labels/index.md"
  - "internal/tui/ui/dialog.go"
  - "internal/tui/ui/overlay.go"
---

## Decided
- `l` on a session opens `components/labelpicker`: search, add, remove and make labels. The user's call on PR #112, after trying the command bar first.
- Each label is a row under the agents that lists its sessions from every agent (`m.label`); `d` there deletes the label. Deleting is not in the popup: it takes the label off every session, so it sits where the label is shown. The user's call, 2026-12-21.
- The command bar keeps only `label <name>`, which makes a label with no session; `n` on the agents pane opens the bar at it. Labels are at most 15 characters; `label.Name` (`internal/label`) is the one check the popup and the command share; it is not in `db`, because TUI components never import the database.
- The details box shows the labels line only when there are labels; the line stays empty otherwise, so the box doesn't change height.
- Typing always goes to the popup's line (names have spaces), so `enter` toggles and only the arrows move. The create row comes after the matches: part of a name and `enter` takes the first match, never makes a typo label.
- A label lives in `label_names` until deleted, so one can stay unused (0).
- Enter on a part-name match toggles that label, so it can also take it off: the `✓` on the row under the cursor shows what enter will do. Reviewed and kept as is (the user's call, 2026-12-21); letting a part match only add was the option turned down.
- Dialogs are cards over a painted window: a ring of Surface cells is the edge, the title right under it, 2 cells of padding inside, and `Overlay` clears a margin around them. Picked by the user from local prototypes, 2026-12-21, over a plain line, a line with a shadow and a title in the edge. 16 colors and no color keep a rounded line.
- Selecting text across the popup and the list is the terminal's own selection: left as is (the user's call). Capturing the mouse would stop plain-drag copying everywhere.

## Tried and ruled out
- A card edge of half blocks (`▗▄▖ ▐ ▌ ▝▀▘`) in the Surface color: some terminals (the JetBrains one) draw them from the font, short of the cell, and left a dark hairline on all four sides. Whole Surface cells can't seam. A blank line inside the top and bottom edges made the card look too thick and went too.
- `label <name>` as a toggle on the selected session, with `new-label` and `delete-label`: three commands, and enter on an empty `label ` line took the first suggestion and removed a label.
- The popup alone, with search as the only grouping and `ctrl+d` to delete: no way to see one label's sessions together.

## Watch out
- A label's list mixes agents: every session action finds its agent with `sourceOf(s)`, reloads go through `reload` (agent, label or trash), and a refresh error from any agent shows.
- Names compare as SQLite `NOCASE` does: ASCII letters only. The popup uses its own `sameName`, not `strings.EqualFold`, or "Éte" next to "éte" would get no create row.
- A `textinput` with a `Width` pads its placeholder with spaces in no color, which shows the terminal's background through the popup: trim them, and let the box pad on its Surface. Set the width ahead (`SetSize`, from `ui.PickLine`), since it scrolls only in `Update`.
- Enter on the create row empties the line, but the rows stay as they were until the app calls `SetLabels`. Until then (`want` set) enter does nothing: filtering at once would put the cursor on the first label, and a quick second enter would change that one. The app must call `syncLabeling` on a failed toggle too, or the popup keeps waiting.
- No dialog edge cell may carry the Surface background. A box-drawing line sits mid-cell, so the Surface showed outside it and the corners looked square; in terminals whose own background differs from the theme's it stood out as a band around the popup.
