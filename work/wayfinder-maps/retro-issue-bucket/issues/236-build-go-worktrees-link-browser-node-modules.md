# Linked Go worktrees lack `tests/browser/node_modules`, and `.gitignore` does not ignore a symlinked `node_modules`

Type: build (AFK)
Status: resolved
Blocked by: —

## Answer

Done on 2026-12-20 in Go `main` commit `7426675` (commit `5ceacff`):

- `.gitignore` drops the trailing slash (`node_modules`) so both directories and symlinks are ignored.
- `tests/browser/run.py` detects linked worktrees via `git rev-parse --path-format=absolute --git-dir` / `--git-common-dir` and symlinks `tests/browser/node_modules` from the main Go checkout when missing.
- Verified by running full `./scripts/gate.sh` in a fresh linked worktree without pre-existing `node_modules` (10/10 Playwright tests passed, `git status --short` clean).

## Question

Should Go's `tests/browser/run.py` automatically link `tests/browser/node_modules` from the main checkout when run in a linked worktree, and should `.gitignore` ignore `node_modules` symlinks as well as directories?

## Context

Source: `/retro` 2026-12-20 of the `go-port` ticket 03 (D2 storage shape) session (`f3253787-5746-4457-9f85-ce41e0c72d69`).

- **known** `/workspace/chronicler-engine-go/tests/browser/run.py:24-26` checks `os.path.isdir(os.path.join(HERE, "node_modules", "@playwright", "test"))` and exits with code 2 if missing. A fresh linked worktree of `/workspace/chronicler-engine-go` has no `tests/browser/node_modules`, so `./scripts/gate.sh` fails at the browser test step unless an agent manually runs `npm ci` or creates a symlink from the main checkout.
- **known** `/workspace/chronicler-engine-go/.gitignore:3` lists `node_modules/` with a trailing slash. In Git, a trailing slash matches only directories, not symlinks, so a manual symlink `tests/browser/node_modules -> /workspace/chronicler-engine-go/tests/browser/node_modules` shows up as an untracked file (`?? tests/browser/node_modules`) in `git status`.
- **known** Rust's `build.py run` solves the same linked-worktree problem for `.env` by linking it from the main checkout automatically (Decision 97 of this map).

## Done when

1. `/workspace/chronicler-engine-go/.gitignore` ignores `node_modules` whether it is a directory or a symlink (drop the trailing slash).
2. `/workspace/chronicler-engine-go/tests/browser/run.py` detects a linked worktree via `git rev-parse --git-common-dir` and links `tests/browser/node_modules` from the main checkout when the worktree lacks one and the main checkout has it.
3. `./scripts/gate.sh` passes out of the box in a fresh linked worktree of `/workspace/chronicler-engine-go` with `git status` clean.
