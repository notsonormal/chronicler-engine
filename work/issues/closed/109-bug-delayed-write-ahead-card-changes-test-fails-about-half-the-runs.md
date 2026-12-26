# `test_delayed_write_ahead_skips_duplicate_changes_and_author_edit_conflict_stays_safe` fails about half of its repeated runs

Source: the issue 104 branch (`issue-104/busy-state-gap-scenarios`), 2026-12-20. The test failed in one `--no-browser` run of that branch, and a `--repeat` run showed that it also fails on main.

## The defect

`tests/http/story_memory/card_changes.rs` (the test `test_delayed_write_ahead_skips_duplicate_changes_and_author_edit_conflict_stays_safe`, ending at the assertion `later valid change applies after skipped stale change`) fails in some runs. It fails with:

```
later valid change applies after skipped stale change: <CharacterCards> ...
```

- **Known:** `python build.py test-pattern test_delayed_write_ahead_skips_duplicate --test-target http --repeat 40` on the `src/` of main (commit `3497a4d8`, which differs from main only in `docs/specs/`) passed 19 of 40 runs and stopped at the first failure. Runs on the branch's `src/` (the issue 104 fixes) gave 3 of 10, 10 of 60 and 7 of 60 passing runs. A run of 10 passed in two other tries, so the rate varies.
- **Known:** the failing assertion is the last one, after the third Action. The prompt of the third narrator call lacks the line `- Test Player: Saved by second job.`.
- **Inferred:** the test releases the held write ahead of the first Job (`hold_wa.release()`) after it waited only for the second Job's narrator call (`wait_for_condition_async`, 2 s, 10 ms poll). The write ahead of the second Job and the delayed write ahead of the first Job are then in a race, and `story.settle()` waits for the status, not for the delayed write to land. A third Action that starts before the later valid change is saved shows no such change.
- **Guessed:** the race is in the test (what it waits for), not in the production code. The check that would tell is a wait for the saved change before the third Action.

## Done when

- The cause is found: a missing wait in the test, or a real order bug of the delayed write ahead.
- If it is the test, it waits for the effect that the assertion needs. If it is the code, a fix and a test that fails without it.
- `python build.py test-pattern test_delayed_write_ahead_skips_duplicate --test-target http --repeat 100` passes all runs.

## Comments

- 2026-12-23: Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. The fault is in the wait of the Rust test. The Go test waits for the saved entry and for both Jobs. Until the switch, the Rust test can still fail at random: run it again.
