# Agent readers

## Overview

Each folder here reads one agent CLI's sessions and turns them into the shared `session.Session` (agent, id, title, folder, last used). Every reader implements `agents.Source` from `agents.go`. They are wired up with their home or database path in `cmd/burrow-g/main.go`.

## Key files

| File | Owns |
|---|---|
| `agents.go` | `Source` interface, `ErrMissing`, `ErrUnsupported`, `Move` (renames a session's paths, undoes a half done move) |
| `internal/session/session.go` | `Session`, `Sort` (shared data, not agent code) |
| `claude/`, `qoder/` | JSONL files under `~/.claude/projects/*/` and `~/.qoder/projects/*/`; `parse.go` reads title and folder |
| `opencode/source.go` | `~/.local/share/opencode/opencode.db`, table `session_v2` or `session` |
| `copilot/source.go` | `~/.copilot/session-store.db`, table `sessions`; `Export` reads `~/.copilot/session-state/<id>/events.jsonl` |
| `codex/source.go` | `~/.codex/sessions/**/rollout-*.jsonl` plus `session_index.jsonl` thread names |
| `antigravity/` | `~/.gemini/antigravity-cli/conversation_summaries.db` (one row per conversation: title, preview, `workspace_uris`); each conversation is `conversations/<id>.db`; `export.go` reads its steps, undocumented protobuf, by field number with a small wire reader |
| `freebuff/` | `~/.config/manicode/projects/*/chats/*/`, shared by Freebuff and Codebuff; `parse.go` reads one chat folder for `List` and `Export` (title, the folder streamed out of `run-state.json`), `export.go` reads `chat-messages.json`; resume runs `freebuff`, a new chat `codebuff` (spec 0005) |

## Conventions

- Adding an agent: new folder with `source.go` (`Name`, `List`, `ResumeCommand`, `StartCommand`, `Trash`, `Restore`, `Export`), a test file with `var _ agents.Source = Source{}`, then add it to `sources` in `cmd/burrow-g/main.go` and the README table.
- `Name()` is the stable key stored in the index (`claude`, `qoder`, …). Never rename it.
- Read only, except `Trash` and `Restore` (spec 0006). SQLite opens as `agents.ReadOnlyDSN(path)`.
- `Trash(s, dir)` moves one session into `dir` in the agent's own layout; `Restore(s, dir)` finds it there with the same lookup (`Source{Home: dir}`) and moves it back. Each works out the session's paths itself (the main file first, optional folders only if present) and calls `agents.Move`; no helper between them. Leave out files other sessions share (Claude's `history.jsonl`, Codex's `session_index.jsonl`). Antigravity moves the conversation's and its helper agents' files (`conversations/<id>.db` with `-wal`/`-shm`, `brain/<id>/`, `annotations/<id>.pbtxt`, `conversations_precompact/<id>*`) through two read-only lookups in `parse.go` that both methods use (`children`, `files`, like Claude's `sessionCopies`), and never writes `conversation_summaries.db`: agy drops the row of a conversation whose file is gone on its next start and adds it back when the file returns. Agents that keep sessions in their database (OpenCode, Copilot) return `agents.ErrUnsupported` until they get their own.
- `Export` writes the portable format (spec 0003): the agent's own structured export if it has one, else an inline reader in the agent's package. Return `agents.ErrUnsupported` until then. Every `Source` method, `Export` included, lives in the agent's `source.go`; a long reader behind it goes in one `export.go` (Claude), like `parse.go` behind `List`.
- Parsers stop reading a file as soon as they have title and folder. Title order: the agent's own title (Claude `/rename` sidecar, ai-title, thread name), then the first prompt, then `(untitled)`.
- Skip unreadable or folderless files instead of failing the whole list.
- Don't de-duplicate ids in a reader: `db.Save` keeps the newest session of a repeated id.
- Tests build fixtures in `testdata/` or a temp SQLite file with only the columns `List` reads.

## Gotchas

- Return `agents.ErrMissing` when the agent's folder or database is absent. `db.Refresh` keeps the saved list on `ErrMissing`; returning an empty list instead wipes it. An empty list is only right when the folder exists with no sessions.
- Agents rename tables across versions (OpenCode `session` → `session_v2`). Detect which exists through `sqlite_master` and support both; only interpolate a table name picked from a fixed list.
- Close errors from read only connections are ignored (`defer db.Close()`); never fail a refresh over them.
- Skip child sessions: OpenCode rows with a `parent_id`, Codex subagent rollouts, Antigravity rows with a `parent_conversation_id`. Also skip conversations opened but never used: Antigravity dates them `0001-01-01`.
- Freebuff/Codebuff `--continue <id>` looks for the chat under `projects/<base name of the folder it runs in>` and silently opens the latest chat when it isn't there. Keep `Dir` checked against the project folder name.
- Never open Freebuff's `log.jsonl` (account id and e-mail) or `~/.config/manicode/credentials.json`.
- Codex support follows its documented format and is untested against real sessions.

_Drafted by /audit from the repo, worth a quick human pass. Edit freely: once a line stops matching this draft, later runs treat it as curated and will flag rather than overwrite it._
