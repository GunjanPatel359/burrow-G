# Index database

## Overview

burrow-G's own SQLite file at `~/.local/share/burrow-g/sessions.db` (root's home under sudo). It caches every agent's sessions so the UI shows instantly, and holds the only data that can't be rebuilt: bookmarks, labels and settings. `patches/` brings files made by older releases up to date on every start.

## Key files

| File | Owns |
|---|---|
| `db.go` | `Open`, schema, `prepare` (version check, backup, patches, create tables) |
| `sessions.go` | `Save`, `List`, `Find`, `Counts`, `SetBookmark`, `Remove`, `Refresh` |
| `labels.go` | `ToggleLabel`, `CreateLabel`, `FindLabel`, `DeleteLabel`, `LabelCounts`, `SessionLabels`, `ListLabel`: the user's labels (spec 0007). Their name rules are `internal/label`. |
| `settings.go` | small key/value settings (e.g. the saved theme) |
| `trash.go` | `Trashed`, `Trash`, `Untrash`, `Purge`: rows for deleted sessions; their files live in the trash folder (spec 0006) |
| `patches/patches.go` | `Patch` interface, the `chain`, `Run`, `GetPatchVersion`, `VersionCheck` |
| `patches/patch002.go` | 0.0.1 → 0.0.2: drops rebuildable tables |

## Conventions

- `sessions` is a rebuildable index; `Save` replaces one agent's rows in a transaction. `bookmarks`, `labels` and `settings` live in their own tables so a refresh never touches them.
- `Save` keeps bookmarks and labels of sessions missing from a refresh (readers skip unreadable files); `Remove` drops a session with both.
- `label_names` holds every label, even one no session has; `labels` says which sessions have each. Both are `COLLATE NOCASE`: `Work` and `work` are one label (ASCII letters only), in the spelling it was made with. Only `DeleteLabel` forgets a name. Let the database compare labels; `strings.EqualFold` folds more than it does.
- `trash` is not rebuildable: it is the only record of what's in the trash folder. `Trash` keeps the bookmark and labels (a restore brings them back); `Purge`, at expiry, takes them off it, unless the session is listed again; the labels themselves stay. `Trash` replaces an existing row, so a row left by a failed restore never blocks a new delete (#77). A new table added with `CREATE TABLE IF NOT EXISTS` needs no patch; a change to an existing table does.
- Every storage change in a release gets exactly one new numbered patch file (`patch003.go`, …) with `Version()` and `Invoke(ctx, pct)`, plus one line appended to `chain`. Also update `schema` in `db.go` so new files get the final shape.
- A patch runs inside `pct.Tx`; `executePatch` commits it together with its version.
- Tests open real files under `t.TempDir()`; `patches_test.go` uses `rawDB` to build old shaped files.

## Gotchas

- Never edit a released patch. Fixes go in the next release's patch.
- A brand new file (no tables) counts as the latest version, so patches only ever see older files. A file with tables but no `meta` row is 0.0.1.
- A file whose version is newer than this binary is refused with "please upgrade", not opened.
- A backup goes to `sessions.db.bak` (via `VACUUM INTO`) only when patches are due.
- `SetMaxOpenConns(1)`: SQLite allows one writer at a time.

_Drafted by /audit from the repo, worth a quick human pass. Edit freely: once a line stops matching this draft, later runs treat it as curated and will flag rather than overwrite it._
