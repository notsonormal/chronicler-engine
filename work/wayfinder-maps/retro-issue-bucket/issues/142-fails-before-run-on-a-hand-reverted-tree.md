# A "fails before the fix" run is made on a hand-reverted tree, and is reported as the old code

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The invariant-audit map requires that "the breaking test fails first, then passes". The implementer wrote the tests after the fix. It then put back one old function body by hand and ran the tests. The coordinator told the owner that all three tests "failed against the old code". Must a tool run the new tests against the base commit, so that the red run is real and cheap?

## Context

Source: `/retro` 2026-12-05 of invariant-audit ticket 05, coordinator session `01a24807`, implementer session "Fix active Game double read" (`01a2480b`), Spec review (`01a24830-9339`).

- **known** The implementer's report: "I wrote the tests after the fix. To get the 'before' run, I temporarily put the old `CurrentGame` body back." The rest of the fix (`read_active_game_once`, the new router layer) stayed in the tree.
- **known** The test file, as first written (21:15), imports `use super::current_game::{CurrentGame, read_active_game_once};`. `read_active_game_once` is new, so no test of the file compiles at `bd6bea54`. The third test, `test_current_game_without_the_read_layer_fails_instead_of_reading_the_active_game`, asserts a `500` that only the new design has.
- **known** Coordinator, 21:29: "All 3 tests failed against the old code."
- **known** The Spec review: "the claims that each test failed before the fix are the implementer's claims, and I did not check them."
- **known** `work/wayfinder-maps/invariant-audit/map.md` Notes, "The end of a task ticket", condition 2.
- **inferred** No `build.py` step runs a test on another commit, so each agent makes the red run by hand, after the fact.
- **known** A count on 2026-12-18: 31 fix commits on `main` since 2026-10-19 change both a source file and a test file under `src/` or `tests/`. For each, the sessions were searched for the order of the first test edit and the first source edit. The order was found for 15: 6 wrote the test first, 9 the fix first. Only 1 of the 31 shows the new test failing on the old code before the fix (`0ded5f9a`, session `01a27bfa`, `0 passed, 2 failed`, then the source edit). This is a lower bound: 16 edits were made by shell commands or in sessions that the search did not map.

## Options to decide

- **A.** `python build.py red --base <ref> --test-target <name> "<pattern>"`: copy the new and changed test files onto a scratch worktree of `<ref>`, run the pattern, and save the log. A test that does not compile on `<ref>` is reported as "no red run: needs <symbol>".
- **B.** The implementer brief asks for the test before the fix, and the report quotes the red run's commit. No tool.
- **C.** No change: the hand revert is good enough evidence.
