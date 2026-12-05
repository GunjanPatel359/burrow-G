---
title: Bookmarks survive a refresh that misses their session
author: GunjanPatel359
date: 2026-12-05
branch: docs/pr-triage-learnings
id: l-fc8bf49d
scope: repo
status: active
src: agent
touches:
  - internal/db/sessions.go
  - internal/db/AGENTS.md
  - internal/agents/AGENTS.md
  - internal/agents/freebuff/source.go
  - internal/agents/codex/source.go
  - internal/tui/app.go
  - internal/tui/keys.go
  - internal/agents/opencode/source.go
  - internal/agents/copilot/source.go
  - internal/session/resume.go
---

## Decided
`db.Save` no longer deletes bookmarks whose session is missing from a refresh; readers skip unreadable files silently, so one bad read lost the bookmark for good (#48, fixes #46). The bookmark is hidden while the session is missing and shows again when it returns. Removing a session in burrow-G still drops its bookmark.
`db.Save` upserts on (agent, id) and keeps the newest `last_used`, the first on a tie (#42). That covers every reader, so readers append every session they find and never keep their own `seen` map (#63 removed Freebuff's).
No `y` / `:copy` for the resume command (#55, #36 not planned). Enter (new tab), `o` (resume here), the details pane (shows the full command) and `burrow-g list` cover it.
OpenCode and Copilot queries drop rows with no folder (`WHERE directory != ''`, false for NULL too) and read other NULLs as empty (`COALESCE(title, '')`, `COALESCE(time_updated, 0)`), so rows scan into plain strings and ints (#53, fixes #50).
`session.Check(s, argv, lookPath)` (folder exists, resume program on PATH) runs when enter or `o` is pressed, before the TUI quits or opens a tab. A failure stays in the status line. `Resume` uses the same check. It is generic: every agent fills `Dir`, and `ResumeCommand` names the program (Freebuff resumes with `freebuff`) (#64, closes #35 and #52).
One fixed name per session: `<title> (<agent>-<full id>).jsonl`, or `(<agent>-<id>).jsonl` with no usable title. Agent plus full id is unique, so two sessions never share a name. A taken name (only when the same session is saved again) gets ` (1)`, ` (2)`, and no file is ever overwritten. `exportFile` is the whole rule (#47, fixes #45).
One fixed name per session: `<title> (<agent>-<full id>).jsonl`, or `(<agent>-<id>).jsonl` when the title leaves nothing usable. Agent plus full id is unique, so two sessions never share a name. A taken name, which only happens when the same session is saved again, gets ` (1)`, ` (2)` and so on, so no file is ever overwritten.
`db.Save` upserts on (agent, id) and keeps the newest `last_used`, the first on a tie. That covers every reader, so readers append every session they find and keep no `seen` map.
OpenCode and Copilot queries drop rows with no folder (`WHERE directory != ''`, false for NULL too) and read other NULLs as empty with `COALESCE`, so rows scan into plain strings and ints.
`burrow-g list` and the TUI refresh every agent before showing sessions. `resume <id>` looks the id up in the saved index without refreshing, because the id was just seen in `list`. It takes an id or id prefix only.
`session.Check(s, argv, lookPath)` (folder exists, resume program on PATH) runs when enter or `o` is pressed, before the TUI quits or opens a tab; a failure stays in the status line. `Resume` uses it too. It is generic: every agent fills `Dir`, and `ResumeCommand` names the program.
No key or command copies the resume command. Enter, `o`, the details pane and `burrow-g list` cover it.

## Watch out
Sessions deleted outside burrow-G leave an orphan bookmark row. Accepted: a few bytes, never shown, not counted. Cleaning them needs a "last seen" column, a new patch.
Before #42 one repeated id failed the whole agent's refresh with a UNIQUE error. Don't go back to a plain INSERT.
Scanning a NULL into a plain Go string fails the whole `List`, and with it the agent's refresh. Any new nullable column needs `COALESCE` or a `WHERE`.
Pass `lookPath` in; TUI tests fake `m.lookPath`. Resume tests passed only on machines with `claude` installed until the test model faked it. Run tests with only Go on PATH to catch this.
Handoffs keep `<agent>-<id>.jsonl` in `~/.local/share/burrow-g/exports/` and replace it on purpose: one file per session is what a handoff wants.
Handoffs keep `<agent>-<id>.jsonl` and replace it on purpose: one file per session is what a handoff wants.
With a plain INSERT, one repeated id fails the whole agent's refresh with a UNIQUE error. Keep the upsert.
Scanning a NULL into a plain Go string fails the whole `List`. A new nullable column needs `COALESCE` or a `WHERE`.
Pass `lookPath` in; the TUI test model fakes `m.lookPath`, or resume tests pass only where `claude` is installed. Run tests with only Go on PATH to catch it.

## Tried and ruled out
A `seen` map in the Codex reader (#54, closed): same rule, but a second copy of logic `db.Save` already has.
Copying `cd <dir> && <resume>` with OSC 52: VTE terminals (GNOME Terminal, Ptyxis), the ones burrow-G is tested in, ignore OSC 52 clipboard writes, so it reported "copied" and copied nothing, with no way to detect that.
`sql.NullString` / `sql.NullInt64` per column with a skip in the Go loop: same behaviour, more code.
Marking sessions whose folder is gone with `!` (#49) and dimming agents whose CLI is missing (#58): background jobs, maps, glyphs, about +148 lines, and the real harm was only that resume failed after the TUI had closed.
- `<title>.jsonl` with fallbacks to `(<agent>-<8-char id>)` chosen by reading the existing file's header (`holdsOther`): Codex ids share their first 8 characters, so one session's export replaced another's. The name also depended on what was already in the folder.
- A hard-link write so two saves at the same instant can't pick the same number: only possible for the same session saved twice at once, and it cost more code than the fix. Dropped.
- `<title>.jsonl` with fallbacks to `(<agent>-<8-char id>)`, picked by reading the existing file's header: Codex ids share their first 8 characters, so one session's export replaced another's.
- A hard-link write so two saves at the same instant can't pick the same number: only the same session saved twice at once can clash, and it cost more code than the fix.
A `seen` map per reader (Freebuff had one, one was proposed for Codex): the same rule as `db.Save`, copied into each reader.
- Refreshing before every resume: repeats the work `list` just did. The agent can't find the session for us; burrow-G needs the agent, the full id and the folder, all from the index.
- Resuming by title prefix or `--last`: titles change and repeat, so an alias breaks; `--last` reads the index before any refresh and can resume the previous session without an error. Title search belongs to the TUI.
Marking missing folders with `!` and dimming agents whose CLI is missing: background jobs, maps and glyphs, about +148 lines, when the harm was only that resume failed after the TUI closed.
Copying with OSC 52: VTE terminals (GNOME Terminal, Ptyxis) ignore OSC 52 clipboard writes, so the key said "copied" and copied nothing, and burrow-G can't detect that.
