# Changelog

## v0.0.5 — 2026-12-24

### Added

- An agent whose last refresh failed gets a `!` beside its count in the agents pane until a refresh works, and
  selecting it says its list may be stale and why (#120).
- Labels: `l` on a session opens a popup with every label, to search, add to the session or
  take off it, or make a new one. Each label is a row under **Labels** in the agents pane that
  lists its sessions from every agent; `n` there makes a label (the `label <name>` command) and
  `d` deletes one from every session, after asking. Rows show up to three labels after the
  title, then `+N`, the details box lists them, and `/` finds sessions by label. They are kept
  only in burrow-G's index (#75).
- Antigravity CLI (`agy`): its conversations are listed in an "Antigravity" row, resume with
  `agy --conversation <id>` in their folder, and can be continued in another agent or from one
  (`agy --prompt-interactive`). Save to file writes the whole conversation: prompts, replies
  with their thinking, every tool call with its output (the full output when agy saved it
  apart), images and agy's summaries. `d` moves a conversation to the trash with its helper
  agents' conversations and agy's files for them; `u` puts it back (#117).
- Agents moved with `CLAUDE_CONFIG_DIR`, `CODEX_HOME` or `XDG_DATA_HOME` (OpenCode) are read
  from there. burrow-G's own data stays in `~/.local/share/burrow-g/` (#89).
- Empty the trash now: `x` in **Trash** deletes one session for good, and the
  `empty-trash` command deletes everything there. Both ask first (#78).
- `burrow-g export <id> [-o file]` writes a session in the portable format from the
  command line, to stdout or to a file, for archiving or scripts (#96).
- New tabs in kitty, WezTerm, Konsole, macOS Terminal and iTerm2, in the session's folder and
  titled after it. kitty needs remote control over a socket (`allow_remote_control socket-only`
  and `listen_on` in `kitty.conf`); without it, `enter` says so in the status line. Konsole adds
  a tab when "Run all Konsole windows in a single process" is on, and opens a new window
  otherwise. macOS Terminal opens a new window, or a new tab when macOS prefers tabs.
  iTerm2 opens a tab in burrow-G's window and needs iTerm2 3 or newer; 2.x is not supported
  and says so in the status line. macOS may ask once for permission to control Terminal or
  iTerm2, and burrow-G waits up to a minute for the answer. The macOS ones are not tested on a
  Mac yet (#2).

### Changed

- Questions before a delete (`d` on a session or a label row, `x` and `empty-trash` in **Trash**)
  are a dialog in the middle of the screen, like `e` and `l`, saying what goes and whether it
  can be undone. Before, they were a line in the status bar, where a refresh or another job's
  message could replace the question while `y` still answered it.
- Dialogs (`e`, `l`) are cards: a ring of their own color takes the place of the line, so
  none of it shows outside the border any more, and a margin keeps the screen's text off them.
  Rows line up with the title, the selection runs edge to edge, and the labels popup's search
  line sits on an inset band. With 16 colors or no color they keep a rounded line, drawn on
  the window.

### Fixed

- Deleting the last session in a list moves the cursor to the one above it. Before, nothing was
  selected until you moved.
- A refresh error from any agent shows in the status bar, named after the agent. Before, only
  the agent last selected could report one, and the others failed silently.
- Codex: deleting a session moves every rollout file that carries its id, so a copy left
  behind no longer lists the session again; restore brings them all back (#100).
- Opening the command bar while `d` asks `move … to the trash?` now cancels the question.
  Before, a command's output hid it, and a later `y` still moved the session.
- Codex: a folder under `~/.codex/sessions` that can't be read is skipped, instead of
  failing the whole refresh and leaving the list out of date (#103).
- In VS Code's terminal (and Cursor's), `enter` resumes in place, like in JetBrains IDEs,
  instead of opening a tab in the terminal VS Code was started from.
- WezTerm and Konsole new tabs find the agent even when the terminal was started with a
  smaller `PATH` than burrow-G's, through a `sh` found on `PATH` rather than `/bin/sh`.
- A refresh that adds a session above the cursor keeps the cursor on its session. Before,
  the cursor stayed on its row, and `enter` or `o` resumed the session that slid under it.
- macOS Terminal and iTerm2 refuse to open a tab for a folder or argument holding a control
  character. The command is typed into the new tab's shell, which takes such a character as
  a key, so a crafted folder name could run a command of its own.
- Under `sudo`, an agent missing from root's `PATH` suggests `burrow-g setup-sudo` again; the
  hint had stopped showing.
- Antigravity: a `conversations` folder that can't be read fails the refresh, instead of
  listing no conversations and saving that.
- Claude Code and Qoder: a session id kept under two project folders exports the newest copy,
  the one the list shows. Before, it took whichever folder name sorted first (#92).
- OpenCode and Copilot: their database is found when its path holds `?`, `#` or `%`, and is
  still opened read-only (#94).
- `burrow-g resume ""` (an unset `$ID`, say) is refused. Before, an empty prefix matched every
  session, and with only one it resumed that (#95).
- Codex: a rollout with no folder isn't listed, since it has nowhere to resume (#115).

## v0.0.4 — 2026-12-08

### Added

- 14 new themes, all easy on the eyes: dark `serika-dark`, `everblush`, `iceberg-dark`,
  `moonlight`, `olivia`, `luna` (pink), `lavender` (violet) and `cocoa` (brown); light
  `iceberg-light`, `nord-light`, `lilac-mist` (pink), `lil-dragon` (purple), `cheesecake` and
  `hanok` (cream). Most start from monkeytype themes; `cocoa` is made for burrow-G.
- Delete and restore sessions (#30): `d` asks, then moves the session's own files into
  burrow-G's trash (`~/.local/share/burrow-g/trash/`), so the agent no longer lists it. A
  **Trash** row under the agents lists what's there and when it expires; `u` puts a session
  back where it was, bookmark included. Items older than 30 days are emptied when burrow-G
  starts. Claude Code, Qoder, Codex and Freebuff/Codebuff; OpenCode and Copilot say it isn't
  supported, since their sessions live in their own databases.
- `burrow-g list --json` prints every session as one JSON object per line (agent, full id,
  title, folder, last used, bookmarked), in the same order as `list`, for scripts such as
  `jq` and `fzf` pickers (#31).
- New tabs in tmux: inside tmux, `enter` opens the session in a new tmux window in its folder,
  named after the session, even when tmux runs in GNOME Terminal or an IDE terminal. If tmux
  can't open it, its error shows in the status line (#2).
- Over ssh and inside screen, `enter` resumes in place, like in IDE terminals, instead of
  opening a GNOME Terminal tab in a window you can't see. GNOME Terminal's variables are
  inherited there, so they no longer count as being in GNOME Terminal (#60).

### Changed

- A calmer look: each theme uses one accent color (headers, marker, bookmarks, search matches,
  keys); folders, labels and agents with no sessions are grey; the selected row is a soft tint
  of the accent instead of a solid bar. The details box and the `ctrl+k` command panel sit in
  heavy frames with a title, the command panel's in the accent color, and its commands line up
  in a column. The bookmark star is the bolder `✸`. The light themes are softer: GitHub Light
  is no longer pure white, Solarized Light's text and labels are darker, and Catppuccin Latte's
  blue is less bright.
- Save to file now writes to `~/burrow-g/exports/<title> (<agent>-<id>).jsonl`, named after
  the session's title, so a saved session is easy to find, and its agent and full id, so two
  sessions never share a name. A session with no title is saved as `(<agent>-<id>).jsonl`.
  No file is ever overwritten: saving again writes `<name> (1).jsonl`, then `(2)`, and so on.
  The status line shows where the file went. Exports made while continuing in another agent stay in
  `~/.local/share/burrow-g/exports/`.

### Fixed

- On light themes in a dark terminal, the details box's values (id, resume command, time) and
  the text typed into the command bar used the terminal's own color, so they were faint or
  never changed with the theme. They now follow the theme, cursor included.
- The agents pane shows the right session count for every agent from the start: burrow-G
  refreshes every agent in the background when it starts and when you press `r`, not only the
  first one. Moving between agents now just shows the saved list, without re-reading it (#28).
- Resuming a session whose folder is gone, or whose agent isn't on your `PATH`, now keeps the
  TUI open with the reason in the status line (`folder no longer exists: …`,
  `freebuff not found on PATH`). Before, resuming in place closed the TUI first and failed in
  the bare terminal, and a new tab opened only to say the command wasn't found.
- Session titles with skin-tone emoji, ZWJ emoji (families, professions) or Indic scripts no
  longer break the TUI: rows stay inside their pane in GNOME Terminal, Ptyxis and the
  JetBrains terminal, the `e` dialog keeps its frame, and long CJK or emoji titles are cut so
  the time stays visible. While the TUI runs, terminal autowrap is off, so a row a terminal
  still draws too wide stays on its own line instead of shifting the whole screen (#21).
  Still drawn wider than counted: flags (`🇮🇳`) in the JetBrains terminal, and tag flags,
  keycaps and zero-width spaces in its classic mode.
- In the sessions pane, `→`, `l`, `d`, `f` and `u` no longer turn the page of the list:
  `←` went back to agents instead of turning it back. Pages turn with `pgdn` and `pgup`;
  `↑`/`↓` still scroll through every session.

## v0.0.3 — 2026-11-29

### Added

- Freebuff and Codebuff chats, in one "Freebuff" row. Resume uses `freebuff`. They can be
  saved to a file and continued elsewhere like any session. "Continue in Freebuff" starts
  `codebuff`, the only one that takes a first prompt, so it shows only when `codebuff` is
  installed (#20).
- Continue a session in another agent: `e` on a session opens a dialog with **Save to file**
  and **Continue in** every agent installed on your `PATH`. Continuing writes a short handoff
  file (the latest summary and the recent conversation) and starts that agent in the session's
  folder, in a new tab or here, reading it. No agent's files are written (spec 0004).
- Done messages in the status line clear themselves after 2 s, and the key hints stay at the
  right edge.
- Export a session: press `e` on it, then Save to file. The whole conversation, every tool call with its output,
  and the compaction summaries (only the latest for Freebuff, which keeps no others) go to
  `~/.local/share/burrow-g/exports/<agent>-<id>.jsonl`, in
  one format for every agent (`burrow-session/1`, spec 0003). The file is readable only by
  you. OpenCode sessions go through OpenCode's own `session export`; the other agents' files
  are only read.

### Fixed

- OpenCode: newer versions keep their sessions in a `session_v2` table, and every refresh
  failed with "no such table: session". burrow-G now reads either table (#17).

### Known issue

- Some emoji (for example skin-tone modifiers) and Indic scripts in a session title can break
  the TUI layout in some terminals (#21). A fix is planned for the next release.

## v0.0.2 — 2026-11-23

### Added

- Command bar: press `ctrl+k` for `theme`, `refresh`, `help` and `quit`. Arguments use
  `@tag:value` and quotes for spaces.
- 16 new colour themes, four of them light (17 in all, see the README). `theme <name>`
  previews live and the choice is remembered. A theme also sets the terminal's background
  while burrow-G runs; the original comes back on quit.
- The `/ search` line is always visible above the sessions list.
- Bookmarks: press `b` on a session to keep it at the top of its agent's list (★); press `b`
  again to remove it. Bookmarks survive refreshes and restarts, and go away with their
  session when it is deleted.
- Index files from older versions are brought up to date automatically when burrow-G starts,
  after a backup to `sessions.db.bak`. An older burrow-G opening a newer index now says to
  upgrade instead of failing with an SQL error. A 0.0.1 index holds nothing that can't be
  rebuilt, so it is cleared and refilled from the agents' files on the first refresh.
- `sudo burrow-g` lists and resumes sessions that agents saved under root. Run
  `burrow-g setup-sudo` once so sudo can find burrow-G and your agents. Under sudo,
  burrow-G uses root's home even if `HOME` still points at yours, so it never writes
  root-owned files into your home.

### Fixed

- A refresh while an agent's folder is missing no longer empties its list; a refresh that
  finds the folder with no sessions in it does.
- Refreshing while a search is applied no longer shows an empty list.
- `burrow-g version` showed `dev` when installed with `go install`; it now shows the
  real version.

## v0.0.1 — 2026-11-16

First public preview.

### Added

- Terminal UI with two panes: agents on the left, their sessions on the right, and a
  details box (id, folder, resume command, last used) for the selected session.
- Reads sessions from **Claude Code**, **Qoder**, **OpenCode**, **Copilot CLI** and
  **Codex**.
- Session titles from each agent, including Claude Code's `/rename`; falls back to the
  first prompt.
- `/` search by title or folder.
- `enter` opens a session in a new GNOME Terminal tab (burrow-G stays open); `o` resumes it
  in the current terminal. Other terminals resume in place.
- Local SQLite index in `~/.local/share/burrow-g/` — the list shows instantly and only the
  selected agent is refreshed in the background.
- `burrow-g list`, `burrow-g resume <id>`, `burrow-g version`, `burrow-g help`.

### Known limitations

- Linux is tested; macOS builds but is untested; Windows is not supported.
- New tabs only in GNOME Terminal.
- Codex support has not been tested against real Codex sessions yet.
