# 0007. Labels on sessions, to group and filter them across agents

**Date**: 2026-12-17
**Status**: Accepted
**Issue**: #75

## Summary

Put your own labels on sessions (`burrow-g`, `client-x`, `bug-123`). `l` on a session opens the command bar at `label `, with your labels to pick from; enter adds the label, or removes it if the session has it. Each label is a row under the agents' **Labels** heading, and choosing it shows its sessions from every agent. `n` there makes a label before any session has it, and `d` deletes one. `/` finds sessions by label too.

**Why**: sessions are grouped only by agent, so work that belongs together is spread over agents and folders, and search by title or folder is the only way to find it again.

**Goals**: one list per project, client or bug, whichever agents were used; every session action works in that list.

**Not in this spec**: include/exclude filters ("not label X") and combining labels (#66); `burrow-g list --label` (#71); colors per label; renaming a label everywhere; labels in exports; copying labels to the new session made by "Continue in" (burrow-G doesn't know its id).

**Must not happen**: an action in a label's list runs the wrong agent; a refresh loses a label; a label is written to an agent's files.

## Approaches

How a label is added and removed:

| Option | Trade-off |
|---|---|
| **A. The command bar** (chosen) | The key and the `label` command are one feature, it works like `theme`, and it is the least new code. One label at a time, and a typo makes a new label. |
| B. A dialog with a text field and checkboxes | Several labels before closing, and an explicit "new label" row. Needs a new component that mixes typing with moving, and the command still has to be written. |

How much filtering: label rows plus search (chosen), or full include/exclude filters now, which #66 would probably rework.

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
- A label exists from when it is made, with `n`, `new-label` or `l`, until it is deleted. Removing it from its last session leaves it at 0, and so do sessions that are all in the trash or missing.
- Deleting a label takes it off every session, the trashed ones too. The sessions are untouched.
- `session.Session` gets no labels field. Readers never fill one, and a slice would break the `==` comparisons tests rely on. The store returns the labels of listed sessions by session key, for search and details, and each label's count, for the rows.

### 2. The `label` command and `l`

- `label <name>` adds the label to the selected session, or removes it if it's there. `l` in the sessions pane opens the bar with `label ` typed. One `esc` closes a bar opened with `l` if nothing more was typed.
- Suggestions are the labels, alphabetical, with `✓` on the ones the session has. Enter with nothing typed or picked does nothing: taking the first row would add or remove a label by accident.
- A name is trimmed, runs of spaces become one, and it must be 1 to 40 characters with no control or text direction characters (like U+202E, which would reorder the rest of the row). A name that starts with `@` goes in quotes, like any value in the bar.
- With the agents pane focused, or in the trash, it fails in the bar: `select a session first`, or `restore the session first`.
- `new-label <name>` makes a label with no sessions. `n` in the agents pane opens the bar with it typed. A name in use fails: `label "work" already exists`.
- `delete-label <name>` deletes a label, after the question `delete label "work"? 3 sessions have it` is answered with `y`. Its suggestions are the labels in use, with their counts. `d` on a label row asks the same.
- The command returns an event; a job in `commands.go` writes to the database.
- Status line: `added label "work"`, `new label "work"` when it was made, `removed label "work"`, `deleted label "work"`.
- `l` in the agents pane still goes to the sessions pane.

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

- A rule, then a **Labels** heading, Muted bold like an unfocused pane header, come after the agents. With no labels, a muted `n new label` stands under it.
- Labels are alphabetical, each with its count of listed sessions. A label at 0 is grey, like an agent with no sessions.
- `↑` and `↓` move over agents, labels and Trash as one list, skipping the rules, the heading and the hint: from the last agent, `↓` goes straight to the first label. Trash stays pinned at the bottom; agents and labels share the space above it and turn pages when they don't fit, as agents do today.
- Long names are cut with `ui.Fit`.
- The selection message says which kind of row it is, so a label called `trash` or `claude` is not mistaken for the real one.
- When rows come or go, the cursor stays on the same row by name.

### 4. A label's list

- Header `burrow-g · 7`. Sorted like an agent's list: bookmarked first, then newest. The right column is `Codex · 2 hours ago`.
- `enter`, `o`, `b`, `e`, `d` and `l` work as in an agent's list. Each finds the agent from the session (`s.Agent`), not from the agent last selected.
- After a refresh, bookmark, label or delete, the open list reloads and the cursor stays on the same session if it's still there.
- A label with no sessions says `no sessions with this label` · `l on a session adds it`.
- When the open label is deleted, the pane returns to the agent last selected.

### 5. Search and details

- `/` matches title, folder and labels, in every list except the trash. It is the same loose matching as today. Only letters matched in the title are highlighted.
- The details box gets a fifth line, `labels  burrow-g, client-x`, or a muted `none`. `DetailsHeight` goes from 4 to 5, and `ShortHeight` from 12 to 13, so the shortest window that shows the box still shows one session, as before. The trash leaves the line empty.

### 6. Labels on the rows

```
✸ Fix login redirect [work] [bug-123]                     2 hours ago
  Add export [client-x] [docs] [work] +2                    1 day ago
  Refactor the session reader so that every ag… [docs] +1  3 days ago
```

- A session's labels follow its title, in Muted: at most 3, each cut at 16 columns, then `+N` for the ones not shown. Fewer show when they don't fit; the details box has them all.
- They take the room the title leaves. A long title is cut so that a third of the room stays for labels.
- A label's own list leaves that label out of its rows, as every session there has it.
- None in a sessions pane narrower than 48, nor in the trash.

### 7. How the app tracks it

The model keeps the open label next to `inTrash`; at most one is set. One `reload` picks the right list for agent, label or trash, so handlers don't each decide. Replacing both with a single view value is left to #66.

### 8. Tests

- `db`: add, remove, spelling reuse; make and delete a label, one at 0; labels survive a refresh that misses the session, and the trash and back; `Purge` drops them; an index made by v0.0.4 opens and gains the table.
- `commands`: suggestions with `✓`, name rules, the two errors; `new-label` and `delete-label`.
- `agentlist`: the heading and its hint, moving across them and the rule, a label named `trash`, cursor kept when rows change, more rows than fit.
- `sessionlist`: which labels a row shows and where it cuts them, with long titles, long and wide names, and narrow panes.
- `tui`: `l` adds and removes; in a label's list with two agents, `enter`, `e` and `d` use the session's own agent; the last session leaving keeps the label at 0; `n` makes a label and `d` deletes one, after `y`; deleting the open label returns to the agent; search by label; frames at 40 × 8 and with wide label names.
- The local QA kit gets a case for the same flow with the real binary.

### 9. Docs

README (keys, how it works), `CHANGELOG.md`, `docs/design.md` (sizes, agents pane), and the `AGENTS.md` files of `db`, `command` and `tui`.

## Left to the builder

Names of functions and messages, how the pane stores its rows, and how the command learns the selected session.
