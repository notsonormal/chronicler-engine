# The review bundle takes the whole tree, also the files of another session

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`/code-review` builds its bundle with `scripts/prepare_review_bundle.py --uncommitted`. When another session edits the same checkout, the bundle also holds that session's files. How does a session review only its own files?

## Context

Source: `/retro` 2026-11-02, the session of layout-trials ticket 11 (`work/_closed/layout-trials/issues/11-session-per-agent.md`).

- **known** At review time the tree held my 3 files and 8 files of a ticket-12 session (`data/characters/…`, `data/worlds/redmist_estate/…`, `data/personas/julian.json`, `work/_closed/layout-trials/issues/12-…`).
- **known** `prepare_review_bundle.py --help`: `--uncommitted | --ref REF`, `--worktree`, `--out DIR`. It has no path filter.
- **known** I built the bundle by hand: `git diff HEAD -- <3 paths> > tmp/review/lt11/change.patch`. The README of the script and its per-area patches were then missing.
- **known** `comment_finder.py` already has `--files`, so `/simple-after-plan` step 1 can name a file scope there but not for the review.
- **known** Again on 2026-11-09 (statechart-models ticket 14): the bundle held the untracked `work/wayfinder-maps/invariant-audit/`, `.scratch/state-machines-*/` and a `.scratch/weekly-retro-*` edit of other sessions. `tooling.patch` was 830 KB. Both reviewer briefs had to name the paths to ignore.

## Options to decide

- **A.** `prepare_review_bundle.py` takes a pathspec (`-- <paths>`), passed to every `git diff` and to the untracked list.
- **B.** A line in `.agents/skills/code-review/SKILL.md`: with a shared tree, build the bundle by hand with `git diff HEAD -- <paths>`.
- **C.** Nothing: commit first, then review with `--ref`.

## Recurrence (2026-11-02, layout-trials ticket 15)

Source: `/retro` of the coordinator session of [Try the history in the ME format](../../../_closed/layout-trials/issues/15-history-in-me-format.md).

- **known** The tree held 5 changed and 14 untracked files of `work/wayfinder-maps/character-art-from-code/` from another session. `prepare_review_bundle.py --uncommitted` put them in `tooling.patch` (1174 lines, of which 400 were this ticket's).
- **known** The coordinator wrote `tooling-lt15.patch` with `awk` and told both reviewers to ignore the other files. The comment pass used `comment_finder.py --files` with a hand-built list (`~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/code-files.txt`).
- **Won't do check.** D2 lists "a review bundle holds other efforts' files (32)", with the reason "many efforts share one checkout". Option A does not fight the shared checkout. It lets a session review its own files in it. Two hand-built bundles in one day are the new evidence.

## Recurrence (2026-11-13, long-term-memory-and-state session `01a1cc56`)

- **known** `tooling.patch` was 830 KB, nearly all `work/` evidence; both reviewer briefs had to say "skip `work/` entirely".

## More evidence (2026-11-28)

Source: `/retro` 2026-11-28, chief-of-staff session of the unclebob-quality-tools map.
- **known** The checkout held uncommitted work of four other efforts. Two bundles (`~/.local/share/chronicler-evidence/retro-issue-bucket/review/81f7462d-uncommitted`, `~/.local/share/chronicler-evidence/retro-issue-bucket/review/cos-final`) took the whole tree, so each reviewer brief carried a hand-made file list (`tmp/cos-scope.txt`, 39 paths) and an `awk` recipe. A `--files` option would remove this.

## Further evidence (2026-11-29, one-off issues 07, 12, 13 and 14)

- **known** The bundle `~/.local/share/chronicler-evidence/retro-issue-bucket/review/i07-14` held the files of two other sessions: `build.py`, `scripts/build_history.py` and its test, `fable-audit/issues/08-…`, and `comparison-research/issues/14-browser-tests-wait-on-events.md`. Both reviewer briefs named the first four paths to ignore. The fifth was missed, and the Spec reviewer (`ae0efcf2`) reported it as scope creep. Option A would have kept it out.

## Recurrence (2026-12-13, session `01a26f72`, Standards `01a26fa8-db2d`, Spec `01a26fa8-db36`)

- **known** `prepare_review_bundle.py --uncommitted` bundled unrelated uncommitted edits from other sessions (`AGENTS.md`, `.agents/skills/*/SKILL.md`, `work/wayfinder-maps/**`) into `tooling.patch` alongside the 3 files in scope (`ENVIRONMENT.md`, `scripts/remove_worktrees.py`, `scripts/tests/test_remove_worktrees.py`). Both reviewer briefs had to list the 3 paths and instruct reviewers to ignore the rest; the Standards reviewer fell back to `git diff HEAD -- <3 paths>`.
