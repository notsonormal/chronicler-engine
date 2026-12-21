# Build: show the age of each Objective check quote in a trial pack

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

A trial pack records which Objectives are done. For each of them, show the quote that ended it, the Message that holds the quote, and the age of the quote in Messages. Flag a quote older than 4 Messages, so a person can spot a stale "yes" without a hand audit.

## Context

- **Origin (owner, 2026-12-21, [ticket 44](44-grilling-guard-against-stale-objective-check-quotes.md) point 4).** The engine keeps accepting every Objective check "yes" (Decision 33 of [ticket 21](21-grilling-how-a-story-moves-on.md)). A person checks the quotes instead. In Round 2 that check was a hand audit: the table "Complete `objective_check` "yes" audit" in the [Round-2 report](../assets/new-design-playtest-report-round-2.md) lists each "yes", the Message of its quote and the difference.
- **Low priority.** This changes only the playtest tools, not the engine or World data.

## What already exists (known, `new-worlds/integration@15f0c735`)

- The Swipe state of each Message in a pack's `story.json` carries the Objective map. A done Objective has `state`, `started_at`, `ended_at` and `quote` (for example `"the_chase": {"state": "done", "started_at": 15, "ended_at": 19, "quote": "Past the far towers ..."}` in `~/.local/share/chronicler-evidence/new-worlds/design-round-2/s1/achiever/trial-1/story.json`).
- `scripts/trial.py`:
  - `new_objective_row` (line 1545) defines the row of one Objective.
  - `objective_rows` (line 1559) walks the story and sets `done_at` (line 1589).
  - `objective_record` (line 1636) builds the record that `write_objective_record` (line 2320) saves as `objectives.json`.
  - `objective_lines` (line 1663) renders the Objectives table of `pack.md`.
- Tests: the objective tests in `scripts/tests/test_trial.py` (around lines 2418 and 2600).
- The Go port branch `go-port/18-trial-export` (not yet merged into Rust `main`) also edits the objective code of `scripts/trial.py`. Whichever lands second resolves the conflict.

## The build

1. In `objective_rows`, for each done Objective, read its `quote` from the Swipe state of the Message where it ended. Find the Message that holds the quote: the latest Message, at or before the one where the Objective ended, whose text contains the quote after normalising case, whitespace, quotation marks and dashes. If no Message contains it, take the Message with the best `difflib.SequenceMatcher` ratio against the quote, if that ratio is at least 0.85. Otherwise record the quote as not found.
2. Add `quote`, `quote_at` (a Message id, or `None`) and `quote_age` (`done_at - quote_at` in Message ids, as the Round-2 report counts) to the row. Keep the row shape stable for Objectives that are not done.
3. In `objective_lines`, add a "Quote" column: the Message and age, for example `#35 (18 old, stale)`, with `stale` when the age is above 4, and `not found` when no Message matches. Put the quote text in a list under the table, not in the table cell.
4. Add tests in `scripts/tests/test_trial.py`: an exact quote, a paraphrased quote that still matches, a quote with no match, and a stale quote that gets the flag.

## Checks

- `python build.py py-tests scripts.tests.test_trial`, then `python build.py py-tests` for the whole Python suite.
- **Outside check:** load `setup.json` and `story.json` of the Round-2 packs `s1/achiever/trial-1` and `s2/explorer/trial-1` under `~/.local/share/chronicler-evidence/new-worlds/design-round-2/`, call `objective_record`, and compare with the Round-2 report's audit table. `the_small_window` in S1 Achiever must show its quote at `#35`, 18 old and stale. `where_is_the_base` in S2 Explorer must show `#62`, 6 old and stale. Every other done Objective in those two packs must match the table's "Quote source". Report any difference.

## Not in scope

- Any engine change. The engine never rejects a "yes" because of its quote (Decision 33, kept by ticket 44).
- Rebuilding the old Round-2 packs on disk.

## Failure modes

- **A quote spans two Messages or is heavily paraphrased.** The row says `not found`, which is a signal for a person to read the Message. It is not a failure of the pack.
- **An older Swipe state has no `quote` field (packs from before Objectives quoted).** The column shows `-`, and the build does not fail.
