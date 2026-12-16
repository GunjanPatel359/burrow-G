---
title: "Decisions behind the AI-pipeline fixes merged on 2026-12-16"
author: Ratatoskr2307
date: 2026-12-16
branch: learnings-ai-triage
id: l-98181aaf
scope: repo
status: active
src: agent
touches:
  - "internal/agents/codex/source.go"
  - "internal/agents/codex/export.go"
  - "internal/agents/codex/source_test.go"
  - "internal/agents/claude/export.go"
  - "internal/agents/qoder/export.go"
  - "internal/agents/agents.go"
  - "internal/agents/opencode/source.go"
  - "internal/agents/copilot/source.go"
  - "internal/tui/app.go"
  - "internal/trash/trash.go"
  - "cmd/burrow-g/main.go"
  - "cmd/burrow-g/export.go"
  - "cmd/burrow-g/commands.go"
  - "internal/helpers/files.go"
---

## Decided
- **Codex walks** (#104, #102): `List` and `rolloutFiles` skip a walk error below `~/.codex/sessions` (`fs.SkipDir` for a folder, `nil` for a file). An error on `sessions/` itself (`path == dir`) is returned.
- **Duplicated session ids** (#102, #93): one id can sit in several files, such as Claude/Qoder under two project folders or a copied Codex rollout. Trash and Restore move every copy in one `agents.Move` call. Export reads the copy with the newest mtime, the one `db.Save` keeps and the list shows.
- **SQLite** (#97): OpenCode and Copilot open their databases with `agents.ReadOnlyDSN(path)`, which builds `file:///<path>?mode=ro` with `net/url`. Use it for any new SQLite reader.
- **Trash questions** (#81): `d` sets `m.deleting`. `x` in Trash and the `empty-trash` command set `m.purging` (delete for good, through `trash.Empty`, which `Expire` also uses). Opening the command bar answers either question with no. `askPurge` closes help first.
- **Agents' folders** (#91): `agentSources(getenv, home)` follows `CLAUDE_CONFIG_DIR`, `CODEX_HOME` and `XDG_DATA_HOME` (OpenCode's database) when they are absolute. They are unset under `sudo`. burrow-G's own data stays in `~/.local/share/burrow-g`.
- **CLI input** (#98, #99):
  - `resume ""` is a usage error: an empty prefix matched every session.
  - `export <id> [-o file]` refuses an empty or repeated `-o`, follows a symlink to its file, and refuses a device or FIFO.
- **Cross-disk trash** (#83, #84 closed): it stays an error (`EXDEV`), as spec 0006 rule 3 says.

## Tried and ruled out
- **Skipping every Codex walk error, the root included** (the first version of #104). An unreadable `sessions/` gave an empty list with no error, and `db.Refresh` saved it over every saved Codex session.
- **A shared `moveRollouts` helper** between Codex `Trash`/`Restore` and `agents.Move`. `internal/agents/AGENTS.md` wants each method to work out its paths and call `agents.Move` itself.
- **Leaving a question armed while the bar runs a command**, as main and #81's first version did. The command's status replaced the question text, but `y` still moved the session to the trash, or deleted it for good. Search (`/`) already cancelled it.
- **Making burrow-G's own data follow `XDG_DATA_HOME`** (the first version of #91). The index, bookmarks and trash would move with no migration, and `TestDataDir` failed whenever the variable was set.
- **Copy then remove on `EXDEV`** (PR #84). Copied files get a new mtime, which the readers use as last-used, so a session restored across disks jumps to the top (checked with tmpfs to ext4). A failed removal also leaves the session split.
- **Reusing the TUI's `writePrivate` for `export -o`**. It chmods the folder to 700, which is wrong for a folder the user chose.

## Watch out
- **`chmod 000` tests skip as root.** The Codex tests use an `unreadable` helper that skips when the folder can still be read. To run them, build with `go test -c` and run the binary as an unprivileged user, with `testdata/` copied next to it.
- **`filepath.Glob` returns lexical order**, so `copies[0]` was the stale copy. Duplicated ids are rare: there were none in the real Claude data checked, and Codex is untested against real sessions.
- **The old `"file:"+path+"?mode=ro"` DSN.** With a `#` or `?` in the path, it opened another path read-write and created an empty database file next to the agent's folder. The driver splits a plain path at `?`, so a test must create the database under a plain name and rename the folder.
- **Running a theme command in a TUI test** waits about 5 s for the status timer. Open the bar and close it with `esc` instead. A background job's status can still replace a pending question's text; that isn't handled.
- **Agent folder variables.** The Claude CLI ("CLAUDE_CONFIG_DIR or ~/.claude") and OpenCode (`XDG_DATA_HOME`) were checked in their binaries. `CODEX_HOME` comes from Codex's docs only. Qoder isn't done: `qodercli` uses `QODER_CONFIG_DIR`, `QODER_CLI_HOME` and `QODER_CONFIG_DIR_NAME`, and it is unverified whether `projects/` follows them.
- **Testing `-o` as root.** The temp-file rename replaced whatever `-o` named, so as root `-o /dev/null` would replace `/dev/null`. Never test `-o` against a real `/dev` node as root; use a FIFO in `t.TempDir()`.
