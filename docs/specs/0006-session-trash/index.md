# 0006. Delete sessions into a trash, restore them for 30 days

**Date**: 2026-12-05
**Status**: Accepted
**Issue**: #30

## Summary

`d` on a session moves its files out of the agent's own folder into burrow-G's trash, so the agent no longer finds it. The trash is a row in burrow-G's index plus a folder holding the moved files. A "Trash" entry under the agents lists what's there with how long until it expires; `u` puts a session back exactly where it was. After 30 days burrow-G clears it on its next start. Claude Code, Qoder, Codex and Freebuff/Codebuff are supported; OpenCode and Copilot keep their sessions as rows in their own databases and say "delete not supported for this agent".

Export and "Continue in" from the trash, without restoring, come in a second PR (section 9).

## Decision

The read-only rule changes on purpose: **agents' files are only read, except that delete and restore move one session's own files into and out of burrow-G's trash. A file several sessions share is never changed, and an agent's database is never written.**

**Chosen option**: B, a table to track trashed sessions plus a folder for their files.

| Option | Why not / why |
|---|---|
| A. The files' bytes inside a table | Claude sessions reach tens of MB: every delete and restore copies them through SQLite, and the index stays large until vacuumed. |
| **B. Table + folder** (chosen) | Delete and restore are renames on the same disk: instant, nothing copied, nothing half written. |
| C. Hide sessions in burrow-G only | The agents' own pickers and disks still hold them, which is what deleting is for. |

**Implementation skills**: `golang-code-style` · `golang-error-handling` · `golang-testing` (standard `testing` only) · `golang-database`

## Standard definition

### 1. What each agent moves

The agent contract gets `SessionFiles` in place of the unused `Delete`:

```go
// SessionFiles says where s is stored: its own files and folders, relative
// to root (the agent's home). It moves nothing; the trash does. Files other
// sessions share are left out. ErrUnsupported when the agent keeps sessions
// in its database.
SessionFiles(s session.Session) (root string, paths []string, err error)
```

Each agent only knows its own layout; one shared package moves things.

| Agent | root | Moved (only those that exist, the first one must) | Left alone (shared) |
|---|---|---|---|
| Claude | `~/.claude` | `projects/<p>/<id>.jsonl`, `projects/<p>/<id>/` (subagents, tool results, `/rename` title), `file-history/<id>/` (rewind checkpoints), `session-env/<id>/` | `history.jsonl`, `sessions/<pid>.json` |
| Qoder | `~/.qoder` | `projects/<p>/<id>.jsonl`, `projects/<p>/<id>/`, `file-history/<id>/`, `session-env/<id>/`, `tasks/<id>/` | everything else |
| Codex | `~/.codex` | `sessions/YYYY/MM/DD/rollout-…-<id>.jsonl` | `session_index.jsonl` (thread names; the name comes back on restore), its SQLite files |
| Freebuff | `~/.config/manicode` | `projects/<p>/chats/<id>/` (whole folder, `log.jsonl` included: moved, never opened) | `message-history.json`, `recent-projects.json`, credentials |
| OpenCode, Copilot | | `ErrUnsupported` | |

### 2. Storage

Table, in `schema` (`CREATE TABLE IF NOT EXISTS` runs on every start, so older files gain it without a patch, and older burrow-G ignores it):

```sql
CREATE TABLE IF NOT EXISTS trash (
  agent TEXT NOT NULL, id TEXT NOT NULL,
  title TEXT NOT NULL, dir TEXT NOT NULL, last_used INTEGER NOT NULL,
  root TEXT NOT NULL,           -- the agent's home when deleted
  paths TEXT NOT NULL,          -- what SessionFiles returned, one per line
  deleted_at INTEGER NOT NULL,  -- unix seconds; expiry is built on it
  PRIMARY KEY (agent, id)
);
```

Files: `~/.local/share/burrow-g/trash/<agent>-<id>/<path>`, each path as it was under root, e.g. `trash/claude-abc/projects/-home-u-proj/abc.jsonl`. Keeping the agent's layout lets section 9 point a reader at the folder as its home.

### 3. Delete (`d`, then `y`)

1. `SessionFiles(s)`; `ErrUnsupported` → status "delete not supported for this agent".
2. Refuse when the session's first file changed in the last 2 minutes: "<title> looks in use; close it first". An agent still writing would recreate the file.
3. Rename each path to the trash folder, making parent folders. If one fails, rename the moved ones back and report the error.
4. In one transaction: insert the trash row, delete the `sessions` row. The bookmark stays, so restore brings the ★ back. If it fails, rename the files back.
5. A rename across disks fails (`EXDEV`) and is reported, never replaced by a copy.

### 4. Restore (`u` in the trash)

1. Refuse if any original path exists again ("<path> exists again; not overwriting"); nothing moves.
2. Rename every path back, making parent folders.
3. Delete the trash row and refresh that agent, so the session is back in its list.

### 5. Expiry

On every start, before the UI: rows with `deleted_at` older than 30 days have their folder removed, then their row and bookmark deleted. A folder that can't be removed keeps its row, to try again next start. No timer or background process: if burrow-G isn't opened for two months, items go the next time it is, never early.

### 6. UI

- Agents pane: a separator line, then `Trash <count>`, after the agents. `↑`/`↓` reach it, `→`/`enter` go into it.
- Trash list: title, agent, "expires in N days" (`deleted_at + 30 days − now`; "tomorrow", "today"). Details: agent, folder, deleted, expires.
- Keys in an agent's list: `d` asks "Move "<title>" to the trash? y yes · n no" in the status line. Keys in the trash: `u` restore, `←` back; `enter`, `o`, `b`, `e` do nothing there.
- `r` also runs nothing new: the trash is burrow-G's own data.

### 7. CLI

Not in this PR. Trash commands arrive with the Cobra move (#71).

### 8. Tests

- `internal/trash`: move and restore round trip in `t.TempDir()`; a failed rename rolls back; restore refuses an existing path; expiry removes only old items.
- Each agent: `SessionFiles` on fixtures returns the session's paths and none of another session's; missing optional folders are skipped.
- `db`: trash rows add, list, remove; the bookmark survives delete.
- `tui`: `d` then `y` removes the row and fills the trash; `u` restores it.

### 9. Next PR: export and continue from the trash

`e` in the trash opens the "Move session" dialog. The reader runs with its home set to `trash/<agent>-<id>/` (layout from section 2), so `Export` needs no change. Codex loses its thread name there (it lives in the shared index) and falls back to the first prompt.

## Watch out

- A session open in its agent with no new messages for 2 minutes passes the check; if the agent then writes, it recreates a partial file. Nothing is lost: the trash copy stays whole, and restore refuses to overwrite until that file is removed.
- Never open Freebuff's `log.jsonl`; a rename doesn't read it.
