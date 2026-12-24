# 0006. Delete sessions into a trash, restore them for 30 days

**Date**: 2026-12-05
**Status**: Accepted
**Issue**: #30

## Summary

`d` on a session moves its files out of the agent's own folder into burrow-G's trash, so the agent no longer finds it. The trash is a row in burrow-G's index plus a folder holding the moved files. A "Trash" entry under the agents lists what's there with how long until it expires; `u` puts a session back exactly where it was. After 30 days burrow-G clears it on its next start. Claude Code, Qoder, Codex and Freebuff/Codebuff are supported; OpenCode and Copilot keep their sessions as rows in their own databases and say "delete not supported for this agent".

Export and "Continue in" from the trash, without restoring, come in a second PR (section 9).

## Decision

The read-only rule changes on purpose: **agents' files are only read, except in an agent's own `Trash` and `Restore`, which move one session's files into and out of burrow-G's trash. A file several sessions share is never changed. No agent writes its database yet.**

**Chosen option**: B, a table to track trashed sessions plus a folder for their files.

| Option | Why not / why |
|---|---|
| A. The files' bytes inside a table | Claude sessions reach tens of MB: every delete and restore copies them through SQLite, and the index stays large until vacuumed. |
| **B. Table + folder** (chosen) | Delete and restore are renames on the same disk: instant, nothing copied, nothing half written. |
| C. Hide sessions in burrow-G only | The agents' own pickers and disks still hold them, which is what deleting is for. |

**Implementation skills**: `golang-code-style` · `golang-error-handling` · `golang-testing` (standard `testing` only) · `golang-database`

## Standard definition

### 1. Each agent trashes and restores itself

How a session is stored differs per agent (files, a folder, rows in a database), so the agent does its own trashing. The agent contract gets two methods in place of the unused `Delete`:

```go
// Trash moves s out of the agent into dir, so the agent no longer finds
// it; Restore puts it back from dir as Trash left it. Both refuse to
// overwrite. These are the only methods that change an agent's files.
// ErrUnsupported when the agent can't do it yet.
Trash(s session.Session, dir string) error
Restore(s session.Session, dir string) error
```

`dir` is the session's own trash folder, picked by `internal/trash`. File based agents keep their layout in it, so `Restore` finds the session in `dir` with the same lookup it uses at home (`Source{Home: dir}`), and no list of paths is stored. Each agent's `Trash` and `Restore` work out the session's paths themselves; the shared `agents.Move(from, to, paths)` renames them, refuses to overwrite, and undoes a half done move, naming any path it couldn't put back. Agents may use it or not.

| Agent | Moved (only those that exist, the first one must) | Left alone (shared) |
|---|---|---|
| Claude | every `projects/<p>/<id>.jsonl` (one id can sit under two project folders, #37) and its `projects/<p>/<id>/` (subagents, tool results, `/rename` title), `file-history/<id>/` (rewind checkpoints), `session-env/<id>/` | `history.jsonl`, `sessions/<pid>.json` |
| Qoder | every `projects/<p>/<id>.jsonl` and its `projects/<p>/<id>/`, `file-history/<id>/`, `session-env/<id>/`, `tasks/<id>/` | everything else |
| Codex | `sessions/YYYY/MM/DD/rollout-…-<id>.jsonl` | `session_index.jsonl` (thread names; the name comes back on restore), its SQLite files |
| Freebuff | `projects/<p>/chats/<id>/` (whole folder, `log.jsonl` included: moved, never opened) | `message-history.json`, `recent-projects.json`, credentials |
| Antigravity (added in #118) | `conversations/<id>.db` with `-wal`/`-shm`, `brain/<id>/`, `annotations/<id>.pbtxt`, `conversations_precompact/<id>*`, and the same for each helper-agent conversation under it | `conversation_summaries.db`: agy drops the row of a conversation whose file is gone on its next start and adds it back when the file returns |
| OpenCode, Copilot | `ErrUnsupported` for now. Later each can write its own: save its rows into `dir`, then delete them | |

### 2. Storage

Table, in `schema` (`CREATE TABLE IF NOT EXISTS` runs on every start, so older files gain it without a patch, and older burrow-G ignores it):

```sql
CREATE TABLE IF NOT EXISTS trash (
  agent TEXT NOT NULL, id TEXT NOT NULL,
  title TEXT NOT NULL, dir TEXT NOT NULL, last_used INTEGER NOT NULL,
  deleted_at INTEGER NOT NULL,  -- unix milliseconds, like last_used; expiry is built on it
  PRIMARY KEY (agent, id)
);
```

Files: `~/.local/share/burrow-g/trash/<agent>-<id>/`, which the agent fills in its own layout, e.g. `trash/claude-abc/projects/-home-u-proj/abc.jsonl`. That layout also lets section 9 point a reader at the folder as its home.

### 3. Delete (`d`, then `y`)

1. `src.Trash(s, trash/<agent>-<id>)`; an agent or id that would leave the trash folder (`/`, `\`, `..`) is refused first. `ErrUnsupported` → status "delete not supported for this agent"; any other error is shown and nothing changed (the agent undid its move).
2. In one transaction: insert the trash row, delete the `sessions` row. The bookmark stays, so restore brings the ★ back. If it fails, `src.Restore` puts the files back.
3. A rename across disks fails (`EXDEV`) and is reported, never replaced by a copy.

### 4. Restore (`u` in the trash)

1. `src.Restore(s, trash/<agent>-<id>)`. It refuses if the session exists at home again ("<path> already exists"); nothing moves.
2. Delete the trash row and put the session back in the `sessions` list from it (title, folder, last used), in one transaction, so it is back in its agent's list with no refresh; refreshes stay at startup and `r`.
3. Remove the trash folder only if nothing but empty folders is left in it. Otherwise keep it and say "restored, but <file> was left in the trash": a file the agent didn't take back (say a folder added to `Trash` but not to `Restore`) is never deleted, now or at expiry, since the row is gone.

### 5. Expiry

On every start, before the UI: rows with `deleted_at` older than 30 days have their folder removed, then their row and bookmark deleted. A folder that can't be removed keeps its row, to try again next start. No timer or background process: if burrow-G isn't opened for two months, items go the next time it is, never early.

### 6. UI

- Agents pane: a rule line, then `Trash <count>`, after the agents. `↓` from the last agent reaches it, `↑` goes back; `→`/`enter` go into it.
- Trash list: title and, on the right, "<agent> · expires in N days" (`deleted_at + 30 days − now`, rounded; "tomorrow" under 48 hours, "today" under 24). Details: agent, folder, deleted, expires. Empty: "the trash is empty".
- In an agent's list, `d` asks in a dialog over the screen, "Move to the trash?" with the session's title and agent, with `y yes · n no` as hints; only `y` deletes, any other key cancels. (It was a line in the status bar until 0.0.5, where a job's message could hide it.) In the hints `d delete` comes after `ctrl+k`, so a narrow window drops it first.
- In the trash: `u` restores, `←` goes back; `enter`, `o`, `b`, `e`, `d` do nothing (the files aren't in the agent).
- Messages: `moved "<title>" to the trash`, `restored "<title>"`, `delete isn't supported for <agent> yet`.

### 7. CLI

Not in this PR. Trash commands arrive with the Cobra move (#71).

### 8. Tests

- `agents.Move`: a failed rename puts back what moved; an existing target stops it before anything changes.
- Each agent: `Trash` then `Restore` round trip in `t.TempDir()`, moving the session's paths and none of another session's or a shared file; a missing session is an error; `Restore` refuses while the session exists again; OpenCode and Copilot return `ErrUnsupported`.
- `internal/trash`: delete records the row, a failed record puts the files back; expiry removes only old items.
- `db`: trash rows add, list, remove; the bookmark survives delete.
- `tui`: `d` then `y` removes the row and fills the trash; `u` restores it.

### 9. Next PR: export and continue from the trash

`e` in the trash opens the "Move session" dialog. The reader runs with its home set to `trash/<agent>-<id>/` (layout from section 2), so `Export` needs no change. Codex loses its thread name there (it lives in the shared index) and falls back to the first prompt.

## Watch out

- Deleting a session that is open in its agent: if the agent writes again, it recreates a partial file. Nothing is lost: the trash copy stays whole, and restore refuses to overwrite until that file is removed. A check on recent changes was considered and dropped: a time window only guesses, and the confirm step plus refuse to overwrite already keep data safe.
- Never open Freebuff's `log.jsonl`; a rename doesn't read it.
- A record that fails after files moved (index locked by another burrow-G, disk full) puts the files back: `Delete` moves them home, `Restore` moves them back to the trash, so the action can just be tried again (#77). If that undo fails too, deleting again replaces the stale row, and expiry keeps the bookmark of a session that is listed again.
