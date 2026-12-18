# 0007. Labels on sessions, to find them across agents

**Date**: 2026-12-17 (reworked 2026-12-18)
**Status**: Accepted
**Issue**: #75

## Summary

Put your own labels on sessions (`burrow-g`, `client x`, `bug-123`). `l` on a session opens a popup with every label: type to search them, `enter` adds the one under the cursor or takes it off, a name no label has can be made there, and `ctrl+d` deletes a label from every session. Rows show a session's labels after its title, and `/` finds sessions by label.

**Why**: sessions are grouped only by agent, so work that belongs together is spread over agents and folders, and search by title or folder is the only way to find it again.

**Goals**: label a session in a few keys, see its labels on its row, and find it again with `/`.

**Not in this spec**: a list of one label's sessions; include/exclude filters ("not label X") and combining labels (#66); `burrow-g list --label` (#71); colors per label; renaming a label everywhere; labels in exports; copying labels to the new session made by "Continue in" (burrow-G doesn't know its id).

**Must not happen**: a refresh loses a label; a label is written to an agent's files; a stray key adds, removes or deletes a label the user never chose.

## Approaches

How a label is added and removed:

| Option | Trade-off |
|---|---|
| A. The command bar (`label <name>`) | Least new code, but one label at a time, and making and deleting labels need commands of their own. Built first, and dropped: three commands and a label list in the agents pane were more than the feature needs. |
| **B. A popup on the session** (chosen) | One key does all of it: search, add, remove, make and delete, several in a row. A new component that mixes typing with moving. |

How labels group sessions: search (chosen), or a row per label in the agents pane that lists its sessions from every agent. The rows were built first and dropped: they made the agents pane and every session action depend on which list was open, for what `/` already does.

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
- Deleting a label takes it off every session, the trashed ones too. The sessions are untouched.
- `session.Session` gets no labels field. Readers never fill one, and a slice would break the `==` comparisons tests rely on. The store returns the labels of listed sessions by session key, for rows, search and details, and each label's count of listed sessions, for the popup.

### 2. The popup

```
╭──────────────────────────────────────────────────────────────╮
│ Labels · Fix login redirect                                  │
│                                                              │
│ > search or name a new label                                 │
│                                                              │
│ ▌✓ bug                                            2 sessions │
│  ✓ client x                                       3 sessions │
│    idle                                               unused │
│    work                                           4 sessions │
│                                                              │
│ ↑/↓ move · enter add/remove · ctrl+d delete · esc close      │
╰──────────────────────────────────────────────────────────────╯
```

- `l` in the sessions pane opens it over the screen for the session under the cursor. In the trash `l` does nothing, and in the agents pane it still goes to the sessions pane.
- Every label, alphabetical, with `✓` on the session's and how many listed sessions have it. At most 8 rows show; more scroll.
- Typing always goes to the line, so `space`, `j`, `k` and `q` type; only `↑` and `↓` move. While open the popup takes every key; `ctrl+c` still quits.
- The line filters by name, in any case. A name no label has gets `+ create "<name>"` after the matches; the cursor goes to the label the line names, else the first row, so typing part of a name and `enter` takes the first match.
- `enter` adds the label under the cursor, or takes it off. On the create row it makes the label, adds it, and clears the line. The popup stays open, and the row, the details and the counts follow each change.
- A name is trimmed and runs of spaces become one; the line stops at 40 characters. A name with control or text direction characters (like U+202E, which would reorder the rest of the row) shows why in the popup and is not made. Nothing visible typed: no create row.
- `ctrl+d` on a label asks in the popup, `delete label "work"? 4 sessions have it`; only `y` deletes, any other key answers no.
- `esc` clears the line, then closes.
- With no labels: `no labels yet: type a name to make one`.
- Each change runs as a job in `commands.go`. Status line: `added label "work"`, `new label "work"` when it was made, `removed label "work"`, `deleted label "work"`, or the error.

### 3. Labels on the rows

```
✸ Fix login redirect [bug-123] [work]                     2 hours ago
  Add export [client-x] [docs] [work] +2                    1 day ago
  Refactor the session reader so that every ag… [docs] +1  3 days ago
```

- A session's labels follow its title, in Muted: at most 3, each cut at 16 columns, then `+N` for the ones not shown. Fewer show when they don't fit; the details box has them all.
- They take the room the title leaves. A long title is cut so that a third of the room stays for labels.
- None in a sessions pane narrower than 48, nor in the trash.

### 4. Search and details

- `/` matches title, folder and labels, in every list except the trash. It is the same loose matching as today. Only letters matched in the title are highlighted.
- The details box gets a fifth line, `labels  burrow-g, client x`, or a muted `none`. `DetailsHeight` goes from 4 to 5, and `ShortHeight` from 12 to 13, so the shortest window that shows the box still shows one session, as before. The trash leaves the line empty.

### 5. Tests

- `db`: add, remove, spelling reuse; a label left unused; labels survive a refresh that misses the session, and the trash and back; `Purge` drops them; delete; a session no longer listed; an index made by v0.0.4 opens and gains the tables.
- `labelpicker`: every label with ✓ and counts; filter; create row after the matches, made with `enter`; ASCII-only case folding; bad names; `esc`; `ctrl+d` and `y`; cursor kept when labels come back; scrolling; widths.
- `sessionlist`: which labels a row shows and where it cuts them, with long titles, long and wide names, and narrow panes.
- `tui`: `l` makes, adds and removes; the popup takes every key; delete from it; counts leave out trashed sessions and follow a refresh; search by label; frames at 40 × 8 and with wide label names.
- The local QA kit gets a case for the same flow with the real binary.

### 6. Docs

README (keys, how it works), `CHANGELOG.md`, `docs/design.md` (`Pick`, the popup, sizes, the Check glyph), and the `AGENTS.md` files of `db` and `tui`.

## Left to the builder

Names of functions and messages, and how the popup keeps its rows.
