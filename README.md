# burrow-G

[![npm](https://img.shields.io/npm/v/burrow-g)](https://www.npmjs.com/package/burrow-g)
[![go](https://img.shields.io/github/go-mod/go-version/GunjanPatel359/burrow-G)](go.mod)
[![ci](https://img.shields.io/github/actions/workflow/status/GunjanPatel359/burrow-G/ci.yml?branch=main&label=ci)](https://github.com/GunjanPatel359/burrow-G/actions/workflows/ci.yml)
[![license](https://img.shields.io/github/license/GunjanPatel359/burrow-G)](LICENSE)

**Find and resume your AI coding agent sessions — across every agent and every project — from one terminal UI.**

```
 Agents             │ Claude Code · 60
▌Claude Code     60 │ ✸ Refactor auth middleware                             5 minutes ago
 Qoder            7 │▌  Fix flaky integration test                          18 minutes ago
 OpenCode        12 │   Add dark mode toggle                                    1 day ago
 Copilot CLI      4 │   Investigate memory leak in worker                      3 days ago
 Codex            0 │   Write release notes                                    4 days ago
                    │──────────────────────────────────────────────────────────────────────
                    │ id      3f6c2a1e-8b4d-4e7a-9c1f-2d5b6a7e8f90
                    │ folder  ~/code/api-server
                    │ resume  claude --resume 3f6c2a1e-8b4d-4e7a-9c1f-2d5b6a7e8f90
                    │ used    18 minutes ago · 2026-11-15 10:36
───────────────────────────────────────────────────────────────────────────────────────────
 ● refreshed   ↑/↓ move · enter new tab · o resume here · b bookmark · / search · q quit
```

> **Status: v0.0.4 — early preview.** Listing, searching, resuming, bookmarks, themes, the
> `ctrl+k` command bar, exporting a session, continuing it in another agent, and deleting and
> restoring sessions work. Expect rough edges and please [open an issue](../../issues).

## Why

Agent CLIs keep each conversation in their own place, and most of them only show sessions
for the folder you are standing in. After a week of work across several projects you
forget *where* a session was started, which agent it was in, and you have no single place
to see them all.

burrow-G reads every agent's sessions, shows them in one list, and drops you back into any
of them — in the right folder, with the right command.

## Features

- **All agents in one place** — Claude Code, Qoder, OpenCode, Copilot CLI, Codex, Freebuff,
  Codebuff and Antigravity CLI.
- **Instant** — sessions are indexed in a small local database; only the agent you pick is
  re-read in the background.
- **Real titles** — uses each agent's own title (including Claude Code's `/rename`), falling
  back to your first prompt.
- **Search** — `/` filters by title or folder.
- **Resume anywhere** — `enter` opens the session in a **new terminal tab** and keeps burrow-G
  open; `o` resumes it right here. It always starts in the session's original folder.
- **Continue elsewhere** — `e` saves a session to a file, or continues it in any other agent you
  have installed, starting from its latest summary and recent conversation.
- **Safe** — agents' files are only ever read. The one exception is `d`, which you confirm: it
  moves a session into burrow-G's trash, where `u` puts it back for 30 days.

## Supported agents

| Agent | Reads from | Resumes with |
|---|---|---|
| Claude Code | `~/.claude/projects/` | `claude --resume <id>` |
| Qoder | `~/.qoder/projects/` | `qodercli --resume <id>` |
| OpenCode | `~/.local/share/opencode/opencode.db` (read-only) | `opencode --session <id>` |
| Copilot CLI | `~/.copilot/session-store.db` (read-only) | `copilot --resume <id>` |
| Codex | `~/.codex/sessions/` | `codex resume <id>` |
| Freebuff / Codebuff | `~/.config/manicode/projects/` | `freebuff --continue <id>` |
| Antigravity CLI | `~/.gemini/antigravity-cli/conversation_summaries.db` (read-only) | `agy --conversation <id>` |

If you moved an agent's folder the way the agent supports, burrow-G reads it from there:
`$CLAUDE_CONFIG_DIR/projects/` for Claude Code, `$CODEX_HOME/sessions/` for Codex and
`$XDG_DATA_HOME/opencode/opencode.db` for OpenCode (absolute paths only). burrow-G's own data
stays in `~/.local/share/burrow-g/`. Under `sudo` these variables are ignored and root's default
folders are read.

Codex support follows Codex's documented session format but has not yet been tested
against real Codex sessions — reports welcome.

Freebuff and Codebuff run the same code and keep their chats in the same folder, so they
share the "Freebuff" row. burrow-G resumes every chat in `freebuff`, Codebuff chats too.
**Continue in Freebuff** starts `codebuff`, and shows only when it is installed: `freebuff`
can't start a chat with a prompt. Freebuff Desktop keeps its threads elsewhere and offers
no way to open one from outside, so its threads aren't listed.

Antigravity CLI (`agy`) conversations are listed, resumed, saved to a file and continued in
another agent, or continued in `agy` from another agent. Conversations its helper agents
start inside a conversation aren't listed on their own. `agy` stores messages in an
undocumented binary format that burrow-G reads itself, so a future `agy` version may need an
update; parts it doesn't recognise are left out, never guessed. Deleting isn't supported yet.

## Install

**npm** (no Go needed):

```sh
npm install -g burrow-g
```

**Go** 1.26 or newer:

```sh
go install github.com/GunjanPatel359/burrow-G/cmd/burrow-g@latest
```

Make sure `$(go env GOPATH)/bin` is on your `PATH`.

**Binary:** download the archive for your system from
[Releases](https://github.com/GunjanPatel359/burrow-G/releases), unpack it and put
`burrow-g` somewhere on your `PATH`.

**Platforms:** Linux (tested). macOS builds and should work, but is untested (including
new tabs in Terminal and iTerm2). Windows is not supported yet (resuming relies on Unix
`exec`).

## Usage

```
burrow-g                 open the terminal UI
burrow-g list            print every session (refreshes all agents)
burrow-g list --json     the same, one JSON object per line, for scripts
burrow-g resume <id>     resume a session by id or id prefix
burrow-g export <id>     print a session in the portable format (-o file to save it)
burrow-g setup-sudo      let 'sudo burrow-g' work (once)
burrow-g version         print the version
burrow-g help            show help
```

`list --json` prints one session per line with its full id and folder, for scripts. For example,
pick a session with `fzf` and resume it:

```sh
burrow-g resume "$(burrow-g list --json | jq -r '"\(.id)\t\(.agent)\t\(.title)"' | fzf | cut -f1)"
```

`export` writes the same portable format as `e` in the UI, to stdout or with `-o` to a file
(mode 600, replaced only when the export is whole):

```sh
burrow-g export 3f2a -o session.jsonl
```

### Keys

| Key | Agents pane | Sessions pane |
|---|---|---|
| `↑` / `↓` | pick an agent, a label or the trash | move |
| `pgup` / `pgdn` | — | previous / next page of sessions |
| `enter` / `→` / `tab` | go to its sessions | open in a new tab (or here, see below) |
| `o` | — | resume in this terminal |
| `b` | — | bookmark (✸) — bookmarked sessions stay at the top |
| `l` | go to its sessions | labels: add, remove or make them (see below) |
| `e` | — | save the session to a file, or continue it in another agent (see below) |
| `n` | make a label (see below) | — |
| `d` | on a label: delete the label (asks first) | delete: move the session to the trash (asks first) |
| `u` | — | in **Trash**: restore the session |
| `x` | — | in **Trash**: delete the session for good (asks first) |
| `/` | — | search title, folder or label |
| `ctrl+k` | commands | commands |
| `←` / `esc` | — | back to agents |
| `r` | refresh | refresh |
| `q` / `ctrl+c` | quit | quit |

**Labels.** `l` opens a popup with every label, `✓` on the session's, and how many sessions
have each. Type to search them; `enter` adds the label under the cursor, or takes it off if it's
there. A name no label has gets a `+ create` row: `enter` there makes the label and adds it. The
popup stays open for more, and `esc` closes it. A name is up to 15 characters. Each label is a
row under **Labels** in the agents pane and lists its sessions from every agent, so one
project's work in Claude Code, Codex and the rest is in one place. `n` there makes a label
before any session has it (the `label <name>` command), and `d` on a label deletes it from
every session, after asking; one no session has stays, at 0, until then. Rows show up to three
labels after the title, then `+N`, the details box lists them all, and `/` finds sessions by
label. Labels stay in burrow-G's own index; the agents never see them.

**Trash.** `d` asks `move "<title>" to the trash?`; `y` moves the session's own files out of
the agent's folder into `~/.local/share/burrow-g/trash/`, so the agent no longer lists it.
**Trash**, under the agents, lists what's there and when each goes; `u` puts a session back
exactly where it was, bookmark included, and `x` deletes it for good. After 30 days burrow-G
empties it the next time it starts; the `empty-trash` command empties it now. Claude Code,
Qoder, Codex and Freebuff/Codebuff can delete; OpenCode and Copilot keep sessions in their own
databases, which burrow-G never writes, so they say it isn't supported. Antigravity isn't
supported yet.
Files several sessions share (Claude's `history.jsonl`, Codex's thread names) are never moved.

**New tabs** work in these terminals; the tab opens in the session's folder, titled after it:

| Terminal | Opens | Needs |
|---|---|---|
| **tmux** | a new window in the current session | — |
| **kitty** | a new tab in burrow-G's window | remote control over a socket: `allow_remote_control socket-only` and `listen_on unix:/tmp/kitty` in `kitty.conf`, then restart kitty |
| **WezTerm** | a new tab in burrow-G's window | — |
| **Konsole** | a new tab in a Konsole window | "Run all Konsole windows in a single process" on (Settings → Configure Konsole → General); off, a new window |
| **GNOME Terminal** | a new tab | — |
| **Terminal** (macOS) | a new window, or a new tab in the front window when macOS prefers tabs | if macOS asks for permission to control Terminal, allow it (burrow-G waits up to a minute) |
| **iTerm2** (macOS) | a new tab in burrow-G's window | iTerm2 3 or newer (2.x is not supported); if macOS asks for permission to control iTerm2, allow it (burrow-G waits up to a minute) |

In iTerm2, a program in the new tab can change its title later. To keep the session title,
lock the session name in Session → Edit Session, or turn off "Applications in terminal may
change the title" in Settings → Profiles → General.

Inside tmux, a tmux window wins over the outer terminal's tabs, even in an IDE terminal
(tmux is recognised by its `TERM`, `tmux-*` or `screen-*`, as tmux requires). kitty is
recognised by its default `TERM`, `xterm-kitty`; with another `term` in `kitty.conf`, `enter`
resumes in place. A Konsole started from WezTerm opens its tabs in WezTerm, and a GNOME
Terminal started from Konsole opens them in Konsole: nothing in the environment tells them
apart. Konsole panels in other apps (Yakuake, Dolphin, Kate) set
Konsole's variables too, so there the session opens in Konsole. If the terminal
can't open the tab (kitty without remote control, say), the status line says why. In other
terminals (and IDE terminals such as GoLand's and VS Code's), `enter` resumes in the current
terminal instead.

### Save or continue a session elsewhere

Press `e` on a session. A dialog asks where it goes:

- **Save to file** writes it to `~/burrow-g/exports/<title> (<agent>-<id>).jsonl` (saving
  again adds ` (1)`, ` (2)` and so on; no file is overwritten): the whole
  conversation in one format for every agent (`burrow-session/1`, see
  [spec 0003](docs/specs/0003-session-export/index.md)), your prompts, the agent's replies, every
  tool call with its full output, and the compaction summaries.
- **Continue in <agent>** lists every agent whose CLI is on your `PATH`, the session's own agent
  included. burrow-G saves the session to `~/.local/share/burrow-g/exports/<agent>-<id>.jsonl`, writes a short handoff file to
  `~/.local/share/burrow-g/handoffs/<agent>-<id>.md` (the latest summary and the recent
  conversation, at most 100 KB), and starts that agent in the session's folder, in a new tab or
  here (`o`), asking it to read the file and say where the work left off
  ([spec 0004](docs/specs/0004-session-handoff/index.md)). The agent saves its new session itself;
  burrow-G never writes into any agent's files.

**These files can contain code, file contents and secrets** from the session, exactly as they
appeared, and continuing sends them to the other agent's model as they are: nothing is masked.
They are written readable only by you (mode 600, folders 700). The new agent may ask permission
to read the handoff file, since it is outside the project folder.

OpenCode sessions are saved with OpenCode's own `opencode session export`, so `opencode` must be
on your `PATH`; the other agents' files are read directly, and only read.

### Commands

Press `ctrl+k` to open the command bar: it lists the commands. Pick one with `↑`/`↓`
and press `enter`, or type it. A command that needs a value, like `theme`, then lists
its values; pick one the same way. `tab` completes without running, `esc` clears the
line (and closes the bar when it is empty), and `ctrl+k` closes it too.

| Command | What it does |
|---|---|
| `theme <name>` | switch colours; the list previews live while you choose, and the choice is remembered |
| `refresh` | refresh sessions |
| `label <name>` | make a label no session has yet; `n` in the agents pane opens the bar here |
| `empty-trash` | delete everything in the trash for good (asks first) |
| `help` | show help (`↑`/`↓` scroll, `esc` closes it) |
| `quit` | quit |

Syntax: `command [value] [@tag:value …]`. Use quotes for values with spaces.

Themes (31): `tokyo-night` (default), `ayu-mirage`, `catppuccin-mocha`, `catppuccin-latte`,
`cheesecake`, `cocoa`, `dracula`, `everblush`, `everforest-dark`, `github-dark`,
`github-light`, `gruvbox-dark`, `hanok`, `iceberg-dark`, `iceberg-light`, `kanagawa`,
`lavender`, `lil-dragon`, `lilac-mist`, `luna`, `monokai`, `moonlight`, `nord`, `nord-light`,
`olivia`, `one-dark`, `rose-pine`, `rose-pine-dawn`, `serika-dark`, `solarized-dark`,
`solarized-light`. `catppuccin-latte`, `cheesecake`, `github-light`, `hanok`, `iceberg-light`,
`lil-dragon`, `lilac-mist`, `nord-light`, `rose-pine-dawn` and `solarized-light` are light.
Every theme uses one accent color and soft backgrounds that are easy on the eyes. A theme also sets the terminal's background while burrow-G runs, and the original
comes back when it quits (terminals that don't support this keep their own background).

### Sessions started with sudo

Agents run as root (for example from an IDE started with `sudo`) save their sessions in
root's home (`/root/.claude`, …), which your normal user can't read. To see and resume
them, run burrow-G as root:

```sh
burrow-g setup-sudo   # once, asks for your password
sudo burrow-g
```

sudo only looks for programs in system folders, not in your PATH. `setup-sudo` puts a small
script at `/usr/local/bin/burrow-g` that runs your burrow-G and adds your PATH (after the
system folders), so the agent CLIs are found too. Run it again if burrow-G moves (for
example after switching Node versions with nvm). It never overwrites a file it didn't make.

Under sudo, burrow-G always uses root's home (even with `sudo -E`), keeps its own index
there, and resumes in the same terminal instead of opening a new tab.

## How it works

- Each agent has a small reader in `internal/agents/<agent>/` that turns its files into a
  common `Session` (agent, id, title, folder, last used).
- burrow-G keeps an index in `~/.local/share/burrow-g/sessions.db` (SQLite). The UI shows that
  index instantly and refreshes every agent in the background, at startup and when you press `r`.
  Moving between agents only reads the index. If an agent's folder is
  missing, a refresh leaves its list as it is.
- Bookmarks and labels live in their own tables, so refreshing keeps them. A session in the trash
  keeps them until the trash is emptied.
- Each agent's reader moves its own sessions into the trash and back (`Trash`, `Restore`); the
  index records what's there in a `trash` table, and every start empties items older than 30
  days.
- Each agent's reader also has an `Export` that writes a session in the portable format:
  through the agent's own export command when it has a structured one (OpenCode), otherwise by
  reading its files.
- Resuming changes into the session's folder and replaces burrow-G with the agent's own
  command, so when you quit the agent you are back at your normal prompt.
- Nothing leaves your machine unless you choose **Continue in** an agent: then the handoff file
  and the export it points at go to that agent, and through it to its model, as they are.

## Development

```sh
make check   # gofmt + go vet + go test
make build   # ./bin/burrow-g
make install # into $(go env GOPATH)/bin
```

```
cmd/burrow-g/            entry point and CLI commands
internal/
  session/             shared Session type, Source interface, resume
  agents/<agent>/      one reader per agent — add a new agent here
  db/                  burrow-G's own SQLite index
    patches/           bring index files from older versions up to date
  command/             command bar engine: read a line, check arguments, run, suggest
    commands/          every command (theme.go, help.go, …) and the list in commands.go
    event/             what a command asks the screen to do
  terminal/            the terminal burrow-G runs in (terminal.go), one folder each (tmux/, kitty/, wezterm/, konsole/, gnome/, macos/)
  helpers/             small text/time/file helpers
  tui/                 Bubble Tea UI
    app.go layout.go keys.go messages.go commands.go
    theme/             colour palettes → styles
    components/        agentlist, sessionlist, details, statusbar, commandbar
```

### Adding a command

Write `internal/command/commands/<name>.go` with one `command.Command`: its `Name`,
`Help`, optional `Key`, its `Args`, and `Run`. List it in `New` in `commands.go`.
Everything about the command lives in that one file, e.g. `theme.go`:

```go
var Theme = command.Command{
	Name: "theme",
	Help: "change the colour theme",
	Args: []command.Arg{{Help: "a colour theme", Required: true, Suggest: suggestTheme, Check: checkTheme}},
	Run: func(env command.Env, in command.Input) (event.Event, error) { … in.Value() … },
}
```

An `Arg` with no `Name` is the bare value (`theme nord`); one with a `Name` is a tag
(`@agent:claude`), read in `Run` with `in.Get("agent")`. An `Arg` several commands
need is written once as a variable and listed in each. `Run` returns an event from
`event/`; if it needs a new one, add the event and one `case` in `internal/tui/app.go`.

### Changing how data is stored

burrow-G brings index files from older versions up to date itself, every time it starts
(`internal/db/patches/`):

- The release version is `version` in `cmd/burrow-g/commands.go`; change it before tagging.
  `make dist` reads it from there.
- Each release that changes storage gets **one patch file**, e.g. `patch003.go`, with
  `Version()` and `Invoke(ctx, pct)`, plus one line in `chain` in `patches.go`.
- The file stores its version in the `meta` table (`sqlite3 sessions.db "select * from meta"`);
  a file without one is 0.0.1. On start: back up to `sessions.db.bak` if patches are due → run
  the patches newer than the file's version, each in a transaction with its version → create
  missing tables → store this release's version.
- A new file (no tables yet) is already on the latest version, so a patch only ever sees an
  older file and can change it directly.
- A file made by a newer burrow-G is refused with "please upgrade" instead of an SQL error.
- Never change a released patch — fixes go in the next release's patch.

New to Bubble Tea? [docs/bubbletea-cheatsheet.md](docs/bubbletea-cheatsheet.md) explains
the model/update/view idea from scratch and walks through this codebase.

## Roadmap

- Delete sessions safely (to a trash folder, with restore)
- More agents: Gemini CLI, Qwen Code, Cursor CLI

## License

[MIT](LICENSE)
