# Build: show the age of each Objective check quote in a trial pack

Type: build (AFK)
Status: resolved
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

## Answer

Built on branch `new-worlds/26-50-trial-tools`.

- `objective_rows` (`scripts/trial.py`) now records `quote`, `quote_at` and `quote_age` for a done Objective. It finds the latest Message at or before the end whose normalised text holds the quote, or the best near match with `difflib.SequenceMatcher` (`autojunk=False`, matching-block share of the quote at least 0.85). An older Swipe state without a quote shows `-`.
- `objective_lines` adds a Quote column with `#<message> (<age> old, stale)` when the age is above 4 Messages, `not found` when no Message holds the quote, and `-` when there is no quote. The quote texts are listed under the table with whitespace joined.
- Tests in `scripts/tests/test_trial.py` cover an exact quote, a paraphrased quote, a lightly paraphrased quote in a long Message, an unrelated long Message, a quote after the end, the latest of two Messages, no match, age 4 not stale, age 5 stale, a quote with line breaks, and an old state without a quote.
- **Outside check:** `s1/achiever/trial-1` gives `the_small_window` at `#35`, 18 old and stale; `s2/explorer/trial-1` gives `where_is_the_base` at `#62`, 6 old and stale. Every other done Objective with a quote matches the Round-2 report's Quote source. The only differences are rows absent from the audit table: `an_evening_at_the_mall` in S1 Achiever (closed by `done_by` at `#15`) and the eight old done Objectives of S2 Explorer (`done_at` null, no quote).
- **Gate:** `python build.py` passed; log `logs/build_20261221_133409_483837.log`.

## Comments

- **2026-12-21, batch review item 5, not done.** The review asked for one shared quote normaliser for `normalize_quote_text` in `scripts/trial.py`, `normalize_for_quote` in `scripts/eval/done_answer.py` and `_normalized` in `scripts/eval/checkers/_story_text.py`. It was left out. Only `scripts/trial.py` has `scripts/` on `sys.path`. The three mark sets differ (`done_answer.py` has no dash map, `_story_text.py` has fewer marks), so sharing one would change what the eval scripts match. Decide where a shared module lives and which mark set wins before anyone unifies them.
