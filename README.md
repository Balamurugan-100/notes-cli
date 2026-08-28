# notes

Fast, terminal-first notes with workspaces, `nvim` editing, and encrypted Git sync.

`notes` stores markdown files in `~/.notes-app/.notes/` and indexes them in SQLite (`notes.db`). Workspaces are directories under `.notes/`. Optional AES-GCM encryption keeps files private on disk and in Git; Git operations rebase and never silently discard edits.

## Features

- **Terminal-first** — `notes new`, `list`, `show`, `edit`, `search`, `rm` + interactive pickers (`tui`)
- **Workspaces** — isolated `default`, `dev`, etc. via `notes ws`
- **Editor** — respects `notes config set editor nvim` (default `nvim`)
- **Encrypted at rest & in Git** — `notes setup` stores a password in `~/.notes-app/.secrets/password`; `notes sync` encrypts before commit, `notes git pull` / `notes sync` decrypt after
- **Git sync with explicit conflicts** — `sync` does `fetch` + `rebase` onto `origin/<branch>`; conflicts abort and require manual resolution (no auto `theirs`/`ours`)

## Install

```bash
go install github.com/bala/notes@latest
# or build from source
git clone https://github.com/Balamurugan-100/notes.git
cd notes
go build -o notes .
./notes --help
```

Requires Go 1.21+ and `git`.

## Quick Start

```bash
notes new "my first note"                 # create + open in $EDITOR
notes new                                 # interactive workspace + title picker
notes list                                # current workspace
notes list --all                          # across all workspaces (fixed)
notes search "sentry"                     # title/tags LIKE
notes search --tag go
notes show 2026-08-28-my-first-note       # cat file
notes edit 2026-08-28-my-first-note       # open in editor
notes edit                                # picker
notes rm 2026-08-28-my-first-note --force
notes tui                                 # interactive list/search/new/edit/delete
```

Slugs are `YYYY-MM-DD-<slugified-title>` (e.g. `2026-08-28-my-first-note.md`).

## Workspaces

```bash
notes ws list
notes ws create work
notes ws use work          # sets current_workspace in SQLite config
notes ws rm work
notes new --workspace work "plan"
notes new -w work -t "go,design" "deep module"
```

Files live at `~/.notes-app/.notes/<workspace>/<slug>.md`:

```
~/.notes-app/
  .notes/
    default/2026-08-28-my-first-note.md
    work/2026-08-28-plan.md
    notes.db
  .secrets/password  # 0600
```

`notes list` defaults to `current_workspace`; `notes list --all` queries without a workspace filter.

## Setup & Encryption

```bash
notes setup
# prompts:
# GitHub repo URL: git@github.com:you/notes.git
# Encryption password: ••••••
```

- Password is `sha256`-derived AES key, stored at `~/.notes-app/.secrets/password` (`0700`/`0600`).
- File format: `ENC1 || nonce(12) || ciphertext` (AES-GCM). Same plaintext → same ciphertext (nonce = `sha256(plaintext)[:12]`) so unchanged files don't churn Git.
- `notes sync` encrypts `*.md` before `git add`/`commit`; `notes git pull` decrypts after `pull --rebase`.
- `notes show`/`edit` transparently handle encrypted files if a password is configured.

## Git Sync

```bash
notes git init
notes git remote add origin git@github.com:you/notes.git
# or via setup

notes git status
notes git pull   # stash? → pull --rebase --autostash → decrypt
notes git push
notes sync       # encrypt → add -A → commit (if needed) → fetch → rebase onto origin/<branch> → push → decrypt
```

`sync` is the normal daily command:

1. `EncryptDir` (`*.md` not already `ENC1`)
2. `git add -A`; `git commit -m "sync: update notes"` if `status --porcelain` non-empty
3. `git fetch origin`
4. If `origin/<branch>` exists, `git rebase origin/<branch>` (with `GIT_EDITOR=true`). **On conflict, rebase is aborted and `sync` fails with `resolve manually in ~/.notes-app/.notes` — no edits are discarded.**
5. `git push --set-upstream origin <branch>`
6. `DecryptDir` so local `show`/`edit` stay plaintext (next `encrypt` will produce identical ciphertext for unchanged files).

If you see a rebase failure:

```bash
git -C ~/.notes-app/.notes status
git -C ~/.notes-app/.notes diff   # plaintext after decrypt? re-encrypt to inspect ciphertext?
# resolve, then
git -C ~/.notes-app/.notes add <file>
GIT_EDITOR=true git -C ~/.notes-app/.notes rebase --continue
# or --abort, then retry notes sync
```

`notes` never runs `checkout --theirs`/`--ours` for you — notes are personal data.

## Configuration

```bash
notes config set editor hx
notes config get editor
notes config list
```

## File Format

Each note:

```markdown
---
title: my first note
slug: 2026-08-28-my-first-note
created: 2026-08-28T10:00:00+05:30
updated: 2026-08-28T10:00:00+05:30
tags: [go,design]
---

# my first note
```

## Development

```bash
go vet ./...
go build -o /tmp/notes .
go test ./...
```

No README was previously shipped; `list --all`, `sync` plaintext handling, and explicit conflicts were the major confidence blockers and are now addressed.
