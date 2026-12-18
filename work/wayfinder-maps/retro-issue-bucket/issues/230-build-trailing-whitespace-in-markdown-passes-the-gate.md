# Trailing whitespace in a Markdown file passes the gate

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can the gate fail on trailing whitespace in a tracked `.md` file, the way `cargo fmt --check` fails on a `.rs` file?

## Context

Source: `/retro` 2026-12-18 of the issue 100 session (main checkout session `01a28511-…`, worktree `issue-100`).

- **known** On branch `issue-100/output-room`, commit `a9c91fc2` left a trailing space at the end of `docs/diataxis/reference/narrative/prompt_system.md:125`. `python build.py --no-browser` passed on it (log `logs/build_20261218_180403_787720.log`). The lead found it only with `git diff --check main...HEAD`, and fixed it in `7d0174ba`.
- **known** `scripts/validate_docs.py` has no whitespace check, and Vale does not report trailing spaces.
- **inferred** Two trailing spaces are a Markdown line break. If any doc uses them on purpose, the check must allow that form or the doc must use `<br>`.

## Done when

1. The `clippy` tier (or the docs validation step) fails on a trailing space or tab in a tracked `.md` file and names the file and line.
2. A test covers a hit and a clean file.
3. `python build.py clippy` and the Python tests pass on the current tree.
