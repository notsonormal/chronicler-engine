# `scripts/trial.py` fails with `sqlite3.OperationalError: database is locked` when polling a live server DB

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should `scripts/trial.py` open the live probe server's SQLite database read-only with a generous busy timeout and bounded lock retry so concurrent polling does not crash long 100-Cycle trials?

## Context

Source: `/retro` 2026-12-16 of the `character-and-persona-editor` batch (`91d5ab8e`, subagent `517307ec`, steps 117–148).

- **Known:** `scripts/trial.py:924,928` opens the running probe server's SQLite DB with bare `sqlite3.connect(str(db_path))` (default 5 s timeout, read-write), while the server (`src/adapters/driven/storage/db.rs:17-20`, `journal_mode=delete`, no `busy_timeout`) writes concurrently.
- **Known:** During the Ticket 10 100-Cycle check trial (`517307ec`), both the reference run (after 21 minutes of live API calls) and the candidate run (on Cycle 1) crashed in `scripts/trial.py:241-243` (`rows()`, called from `poll_run` -> `copy_new_calls` at `:721,:751`) with `sqlite3.OperationalError: database is locked`. The runner had to switch both DBs to `WAL` and wrap `trial.py` with `timeout=60` to finish.

## Done when

1. `scripts/trial.py` opens read-only polling connections (`file:...?mode=ro`, `uri=True`) with `timeout=60` (`PRAGMA busy_timeout = 60000`) and retries bounded transient `database is locked` errors in `rows()`.
2. A test in `scripts/tests/test_trial.py` pins the read-only/busy-timeout connection and lock-retry handling, and `python build.py py-tests` passes.
