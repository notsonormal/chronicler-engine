# A fresh worktree fails the work-record link check

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should a work record link into the git-ignored `tmp/` folder?

## Context

Source: `/retro` 2026-12-05, the chief-of-staff session of unclebob tickets 26, 27 and 29 ([map](../../unclebob-quality-tools/map.md)).

- **known** `work/wiki/compaction-method-pi-blackhole.md` links three files under `tmp/compact-report-nov/`. `tmp/` is git-ignored, so a new linked worktree lacks them, and `validate-work-records` fails in `python build.py` and `--no-browser`.
- **known** Two implementers this session (tickets 26 and 29) hit it and copied the files from the main checkout into their worktree's `tmp/`.

## Options to decide

- **A.** Move the three files under `work/` (an asset folder) and fix the links.
- **B.** `validate_work_records.py` refuses a link into `tmp/`, so it cannot recur.
- **C.** Both.
