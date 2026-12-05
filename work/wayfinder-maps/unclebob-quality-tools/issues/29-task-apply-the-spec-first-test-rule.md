# Task: write the spec-first test rule, name its exceptions, and delete the tests it rules out

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Apply [ticket 25](./25-grilling-act-on-redundant-tests.md)'s answer: write the rule into `tests/STRATEGY.md` with each exception named, then delete the unit, storage and untagged HTTP tests that add nothing beyond the spec tests.

## Context

- Candidates at `2c629fe0`: the 1,275 non-spec tests outside `cover_with_tags_extra` in `assets/20-run/cover.json`, plus the 86 delete verdicts of [asset 20](../assets/20-redundant-tests.md) (some overlap).
- A candidate stays when it checks something mutants cannot see that no spec test checks (serde attributes and stored formats, string literals, data files), or when it tests a named exception: a complex pure function whose edge inputs no spec scenario reaches.
- Scenario deletions of [ticket 28](./28-grilling-review-spec-scenarios.md) can change which unit tests are needed; re-derive the candidate list from a fresh limited run, not from the old matrix, for any file 28 has touched.

- Spec tests too ([ticket 28](./28-grilling-review-spec-scenarios.md), owner 2026-12-04): each spec test is checked for three things: it checks a result the player can see, not an internal detail; it is not the same promise as another scenario with different values; it checks what the scenario claims, not only the status. A test that fails is fixed, or merged with its twin. A merge that removes a scenario changes the spec text too, and goes in the report for the owner before it lands. No spec item is dropped because the agent judges it unimportant.
- A removed test needs no replacement when another kept test catches its mutants. When a batch's mutation run shows a new survivor, it gets one of the outcomes of `guardrails.md` §Mutation Testing: another kept test catches it, its code is deleted (behaviour nobody needs), an `[[accepted]]` entry with its reason, or a new unit test (only when the behaviour is still wanted and the removed test was a poor way to check it, as for the named exceptions). Only 66 spec tests catch a mutant no other spec test catches, at `2c629fe0`.

## Done when

- The report lists each spec-test merge or fix with its reason; scenario removals wait for the owner.
- `tests/STRATEGY.md` states the rule and lists each exception function with its reason, in a few lines.
- A script check first: for each candidate, the literal values it asserts that no spec test asserts; those candidates are read before any verdict.
- Deletions land in batches by production file. Each batch has a `python build.py mutants start --all --file <its production files>` run with no new survivor, and `python build.py --no-browser` passes.

## Round 1 (2026-12-04/05)

- Phase 1 (strong implementer): `tests/STRATEGY.md` rule and five exception functions written in the worktree `spec-first-tests`. The literal-value pre-filter failed its kill test against asset 20's reading (best gap about 15 points), so the agent stopped before the batches.
- That reading used the old keep reason "pins its own input", which ticket 25's rule does not have. The owner chose: no reading except for candidates that test an exception function or a stored format; every other candidate goes, proven per batch. The owner also added the parsers of model answers (Options, Quantifier, story memory) as a sixth exception: the scripted model of the spec tests sends only clean answers.
- Coordinator decision on the proof: `src/` and `tests/` at HEAD equal `2c629fe0`, so the matrix is exact for a batch that only deletes tests. Each batch is proven offline (every caught mutant keeps a failing test among the remaining tests). The first batch is also proven by a real `mutants start --all --file` run, to show that the offline check agrees with a run; later batches rely on the offline check plus `--no-browser`. A batch that edits a test, or follows a `src/` change in the tested files, needs a real run.
- Out of this ticket (owner, 2026-12-05): the 67 tests of `tests/http/requires_migration/`. They wait for a spec, so "no spec test checks this" holds for them by definition, and deleting them would decide the quarantine drain inside a cleanup ticket. Their data went to the drain plan as [asset 29-requires-migration-vs-specs](../assets/29-requires-migration-vs-specs.md). No batch deletes a test under that folder. (The phase 2 agent started before this line; the coordinator restores any such deletion.)

## Round 2 (2026-12-05)

- Phase 2 (strong implementer, worktree `spec-first-tests`): parser exception added (`tests/STRATEGY.md` now lists six rows, with `Encounters::check_condition` under the game rules). 107 batches, one per production file, 1,031 tests deleted, 45 emptied test files removed with their `mod` lines, plus two `#[cfg(test)]` helpers and two fixtures left unused. The offline proof (`20-run/offline_proof.py`) leaves 0 uncaught mutants after every batch.
- Batch 1 (78 of asset 20's 86 deletes; the rule keeps 6 format and 2 exception tests) was also run for real: `20261205-014601-all` on a `git stash create` snapshot of the worktree (no ref or file touched), 382 mutants, 299 caught, 11 missed (all known), 72 unviable. Every mutant the offline proof keeps caught was caught: 0 disagreements.
- The agent started before the quarantine line above and deleted 62 tests under `tests/http/requires_migration/`. The coordinator restored the folder; the pin of 67 was untouched.
- Result: 856 tests left (794 plus the 62 restored), of 1,825. Full gate with the browser tier passed (`logs/build_20261205_052832_1743106.log`, 239 guardrail, 856 integration, 3 skipped, 44 browser). Exception-function test files are intact (history cut 31, game rules 38, token budget 6, Options parser 11).
- Left: the 76 keep-format tests are kept but were not read (the script's check is wide: any `serde_json`, SQL or data-file test with a value of its own); the 34 flagged spec tests in the last section of [29-batches.md](../assets/29-batches.md) wait for the owner.

## Round 3 (2026-12-05, after-plan review)

- The spec review found that the sorting script decided "stored format" and "exception" by name only, so tests that pin a stored format, or reach an exception function through a helper, were deleted (for example the old-key Swipe state tests and the 500/501-byte edges of `failure_body_head`). A strong implementer read all 969 deleted tests at HEAD (`20-run/restore_review.tsv`): 36 stored format, 14 exception edges, 919 neither. The 50 were restored verbatim. Offline proof: 919 deleted, 906 left, 0 uncaught.
- Standards review fixes: the mock provider settings and the injected environment lookup in `settings.rs` that only deleted tests used are gone (with `mock_tests.rs`, which tested only the mock); three functions are private again; `STRATEGY.md` rule 2 is one closed list of three cases; two `tests/storage/` summaries name what remains; `docs/AGENTS.md` points to the rule.
- Full gate passed: `logs/build_20261205_113053_2405660.log` (239 guardrail, 905 integration, 3 skipped, 44 browser).

## Answer

2026-12-05: the unit-test half is committed as `d259b339`. `tests/STRATEGY.md` rule 2 keeps a non-spec test only for a mutant no spec test catches, a fact mutants cannot change (stored format, serde attribute, data file), or the edges of the six listed exception functions. 919 tests deleted, 905 remain of 1,825 (plus 3 skipped); 50 wrongly deleted tests were restored after the spec review (Round 3). Offline proof: 0 uncaught mutants; batch 1 real run agreed. Full gate green: `build_20261205_125509_2846536`. The spec-test half (34 flagged tests) graduated to [Task: check the flagged spec tests](./30-task-check-the-flagged-spec-tests.md).
