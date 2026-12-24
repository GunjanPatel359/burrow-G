# 0007. Labels on sessions, to find them across agents

**Date**: 2026-12-17 (reworked 2026-12-18 and 2026-12-21)
**Status**: Accepted
**Issue**: #75

## Summary

Put your own labels on sessions (`burrow-g`, `client x`, `bug-123`). `l` on a session opens a popup with every label: type to search them, `enter` adds the one under the cursor or takes it off, and a name no label has can be made there. The agents pane lists the labels under the agents; one opens a list of its sessions from every agent, and `d` there deletes it. `label <name>` in the command bar makes a label no session has yet. Rows show a session's labels after its title, and `/` finds sessions by label.

**Why**: sessions are grouped only by agent, so work that belongs together is spread over agents and folders, and search by title or folder is the only way to find it again.

**Goals**: label a session in a few keys, see its labels on its row, see one label's sessions from every agent, and find them again with `/`.

**Not in this spec**: include/exclude filters ("not label X") and combining labels (#66); `burrow-g list --label` (#71); colors per label; renaming a label everywhere; labels in exports; copying labels to the new session made by "Continue in" (burrow-G doesn't know its id).

**Must not happen**: a refresh loses a label; a label is written to an agent's files; a stray key adds, removes or deletes a label the user never chose.

## Approaches

How a label is added and removed:

| Option | Trade-off |
|---|---|
| A. The command bar (`label <name>` toggles it on the selected session) | Least new code, but one label at a time, and the bar's suggestions are a poor place to see which labels a session has. Built first, and replaced by B. |
| **B. A popup on the session** (chosen) | One key does it: search, add, remove and make, several in a row, with `✓` on the session's labels. A new component that mixes typing with moving. |

How labels group sessions: a row per label in the agents pane that lists its sessions from every agent, plus search (chosen). Search alone was tried, and gave no way to see one label's sessions together, nor a place to delete a label.

Where a label is deleted: on its row in the agents pane (chosen), or with `ctrl+d` in the popup. The popup is for one session's labels; deleting takes a label off every session, so it goes where the label itself is shown.

The command bar keeps one command, `label <name>`, which only makes a label: making one needs no session, so it works from anywhere. `n` in the agents pane opens the bar with it typed.

How rows show labels: muted text in brackets after the title (chosen), or colored pills as on GitHub. Pills need a color per label, and themes draw with one accent; brackets also read well without color.

## Design

### 1. Storage

```sql
CREATE TABLE IF NOT EXISTS label_names (name TEXT PRIMARY KEY COLLATE NOCASE);
CREATE TABLE IF NOT EXISTS labels (
  agent TEXT NOT NULL, id TEXT NOT NULL,
  label TEXT NOT NULL COLLATE NOCASE,
  PRIMARY KEY (agent, id, label)
);
```

- New tables need no patch, like `trash` (spec 0006). `label_names` holds every label, so one can exist with no session; `labels` says which sessions have it.
- Labels follow the bookmark rules: a refresh never touches them, even when it misses the session; the trash keeps them, so a restore brings them back; `Remove` and `Purge` drop them, `Purge` only if the session isn't listed again (#77).
- `Work` and `work` are one label (ASCII letters only, as SQLite's `NOCASE` does). The spelling it was made with wins.
- A label exists from when it is made until it is deleted. Taking it off its last session leaves it, `unused`; so do sessions that are all in the trash or missing.
- Only a listed session gets a label: one a refresh dropped while the popup was open gets `the session is no longer listed`, and no label is made.
- A name is trimmed, runs of spaces become one, and it must be 1 to 15 characters with no control or text direction characters (like U+202E, which would reorder the rest of the row). One check (`label.Name`, in `internal/label`, no database) serves the popup and the command bar.
- Deleting a label takes it off every session, the trashed ones too. The sessions are untouched.
- `session.Session` gets no labels field. Readers never fill one, and a slice would break the `==` comparisons tests rely on. The store returns the labels of listed sessions by session key, for rows, search and details; each label's count of listed sessions, for the agents pane and the popup; and one label's sessions from every agent, for its list.

### 2. The popup

```
╭──────────────────────────────────────────────────────────────╮
│ Labels                                                       │
│ "Fix login redirect" · Claude Code                           │
│                                                              │
│ > search or name a new label                                 │
│                                                              │
│ ▌✓ bug                                            2 sessions │
│  ✓ client x                                       3 sessions │
│    idle                                               unused │
│    work                                           4 sessions │
│                                                              │
│ ↑/↓ move · enter add/remove · esc close                      │
╰──────────────────────────────────────────────────────────────╯
```

- `l` in the sessions pane opens it over the screen for the session under the cursor, in an agent's list or a label's. Under the title, a muted line says which session, as the `e` dialog does; a long one is cut to that line. In the trash `l` does nothing, and in the agents pane it still goes to the sessions pane.
- Every label, alphabetical, with `✓` on the session's and how many listed sessions have it. At most 8 rows show; more scroll.
- Typing always goes to the line, so `space`, `j`, `k` and `q` type; only `↑` and `↓` move. While open the popup takes every key; `ctrl+c` still quits.
- The line filters by name, in any case. A name no label has gets `+ create "<name>"` after the matches; the cursor goes to the label the line names, else the first row, so typing part of a name and `enter` takes the first match.
- `enter` adds the label under the cursor, or takes it off. On the create row it makes the label, adds it, and clears the line. The popup stays open, and the row, the details and the counts follow each change.
- The line stops at 15 characters. A name the rules refuse shows why in the popup and is not made. Nothing visible typed: no create row.
- The line is drawn on an inset band (the window's Background) from end to end: the text input pads its placeholder with uncolored spaces, which are trimmed.
- The popup is a card like every dialog: its edge is a ring of cells in its own color, no line, so nothing of another color shows around it, with a cleared margin outside. Rows line up with the title, the marker in the padding, and the selection runs edge to edge. With 16 colors or no color it keeps a rounded line, drawn on the window.
- `esc` clears the line, then closes.
- With no labels: `no labels yet: type a name to make one`.
- Each change runs as a job in `commands.go`. Status line: `added label "work"`, `new label "work"` when it was made, `removed label "work"`, or the error. The rows, the details, the popup and the agents pane's counts follow each change.

### 3. Agents pane

```
 Claude Code     59
 Codex           12
 ──────────────────
 Labels
 burrow-g         7
 client-x         3
 docs             0
 ──────────────────
 Trash            2
```

- A rule, then a **Labels** heading, drawn like the Agents heading (Accent bold while the pane has focus, Muted bold when not), come after the agents. With no labels, a muted `n new label` stands under it.
- Labels are alphabetical, each with its count of listed sessions. A label at 0 is grey, like an agent with no sessions, and stays until deleted.
- `↑` and `↓` move over agents, labels and Trash as one list, skipping the rules, the heading and the hint. Trash stays pinned at the bottom; agents and labels share the space above it and turn pages when they don't fit, as agents do today.
- The selection message says which kind of row it is, so a label called `trash` or `claude` is not mistaken for the real one.
- `n` in the agents pane opens the command bar at `label `. `label <name>` makes a label no session has; a name in use, in any case, fails in the bar: `label "work" already exists`. One `esc` closes a bar opened with `n` if nothing more was typed.
- `d` on a label row asks in a dialog, `Delete label "work"?` with `3 sessions have it.` (or `1 session has it.`, or `No session has it.`); only `y` deletes, and any other key, `ctrl+k` too, answers no. It takes the label off every session and forgets it. On an agent row `d` does nothing.

### 4. A label's list

- Header `burrow-g · 7`. Sorted like an agent's list: bookmarked first, then newest. The right column is `Codex · 2 hours ago`. Rows leave out the open label: every session there has it.
- `enter`, `o`, `b`, `e`, `d` and `l` work as in an agent's list. Each finds the agent from the session (`s.Agent`), not from the agent last selected.
- After a refresh of any agent, a bookmark, a label change or a delete, the open list reloads and the cursor stays on the same session if it's still there. A refresh error from any agent shows, since the list may hold its sessions.
- A label with no sessions says `no sessions with this label` · `l on a session adds it`.
- When the open label is deleted, the pane returns to the agent last selected, and a search made in the label's list is cleared.

### 5. Labels on the rows

```
✸ Fix login redirect [bug-123] [work]                     2 hours ago
  Add export [client-x] [docs] [work] +2                    1 day ago
  Refactor the session reader so that every ag… [docs] +1  3 days ago
```

- A session's labels follow its title, in Muted: at most 3, each cut at 16 columns, then `+N` for the ones not shown. Fewer show when they don't fit; the details box has them all.
- They take the room the title leaves. A long title is cut so that a third of the room stays for labels.
- None in a sessions pane narrower than 48, nor in the trash.

### 6. Search and details

- `/` matches title, folder and labels, in every list except the trash. It is the same loose matching as today. Only letters matched in the title are highlighted.
- The details box gets a fifth line, `labels  burrow-g, client x`, only when the session has labels; otherwise the line stays empty, so the box keeps its height. `DetailsHeight` goes from 4 to 5, and `ShortHeight` from 12 to 13, so the shortest window that shows the box still shows one session, as before. The trash leaves the line empty.

### 7. Tests

- `db`: add, remove, spelling reuse; a label left unused; make one with no session, and one in use; labels survive a refresh that misses the session, and the trash and back; `Purge` drops them; delete; a label's sessions from every agent; a session no longer listed; the name rules; an index made by v0.0.4 opens and gains the tables.
- `command`: `label <name>` cleans the name, and refuses a bad one or one in use.
- `labelpicker`: every label with ✓ and counts; filter; create row after the matches, made with `enter`; ASCII-only case folding; bad names; `esc`; cursor kept when labels come back; scrolling; widths; the line drawn on its band; a long session title on one line.
- `agentlist`: the rule, heading and hint; moving over them; a label called like an agent or Trash; paging.
- `sessionlist`: which labels a row shows and where it cuts them, with long titles, long and wide names, and narrow panes.
- `tui`: `l` makes, adds and removes, also from a label's list; the popup takes every key; counts leave out trashed sessions and follow a refresh; a label's list holds every agent and acts on each session's own agent; `n` and `label`; `d` on a label row; search by label; frames at 40 × 8 and with wide label names.
- The local QA kit gets a case for the same flow with the real binary.

### 8. Docs

README (keys, commands, how it works), `CHANGELOG.md`, `docs/design.md` (`Pick`, the popup, the agents pane's labels, sizes, the Check glyph), and the `AGENTS.md` files of `db`, `command` and `tui`.

## Left to the builder

Names of functions and messages, how the popup keeps its rows, and how the agents pane skips the lines that aren't rows.
