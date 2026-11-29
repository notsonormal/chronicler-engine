# Track 03, phase 2: bugs to properties

## Conclusion

The absurd target "turn every bug we ever fixed into a property test" is not reachable, and it is
not worth chasing. Of the 53 fixed bugs, 4 got a property that fails on a real revert (5b9c6994,
99f95b07, f1521a0f, f03ee45f). 1 got a guard property that fails on a mutant, because the old call
site is gone (c5ba1958). For 3e41eb8a the new property fails only on a domain mutant. The real
revert in `runner.rs` passes it, so it does not meet the rule that a revert must fail. The
existing example test catches that revert instead. One more (27f87ba2) is covered by an existing
exhaustive table, and I proved that table bites with a mutant. The other 46 have no
reachable property: the code is gone, the bug lives in the browser tier, or the bug is a missing
step in a sequence that the Job tests already check by example. The real value is in the open
bugs. Four open bugs are now reproduced by tests that fail at HEAD, not by code reading: 14 (the
fired Trigger follows HashMap order), 05 (two added Rooms in one second share an id), 08 (a failed
map write leaves the new World row), and 15 (a unit on a removed Game raises its counters). A
fifth (09, one bad map file stops all seeding) also fails at HEAD. Three small fixes make their
tests pass (fix-08, fix-09, fix-15).

The scout made mistakes. In the "not a bug" sample, 1 of 10 is wrong (10 %). In the "no"
sample, 1 of 5 is debatable (20 %, inferred). Its "yes" list also has one error that the revert
proved: 14c8ec20 is a refactor, not a bug fix.

Cost (known, from nextest Summary lines): the domain properties cost 0.02-0.17 s each. The three
storage properties cost 3-4 s each at 64 cases, because every case runs migrations on a fresh
SQLite database (about 60 ms). I recommend 16 cases for those three (about 1 s each).

All new tests are in `properties.patch` (7 files, +617 lines, all test code). It is at HEAD
behaviour, so 5 tests fail. `python build.py clippy` passes on it (`logs/clippy.log`).

## 1. Spot-check of the scout (known, read with `git show --stat` and diffs)

Sample: the first 10 rows of `shuf` over the 106 "not a bug" rows, and 5 of the 18 "no" rows.

| Commit | Scout said | My verdict |
|---|---|---|
| a72fe79c | feature | agree (mixed feature commit; "Docker fixes" is a port remap in config) |
| beb6e013 | test-only | **wrong**: `gate.rs` and `slot.rs` move the `is_generating` writes inside the registry lock. This fixes a race (the commit's plan is 7adaf39a). It is a real concurrency fix, not property-shaped, and the code is gone |
| 98a7abb5 | docs and comments | agree (no non-comment `src` line changes) |
| b71ef95c | flaky test | agree |
| 38f02522 | env and config | agree (agent files, comment-finder script) |
| 7adaf39a | build fix and plan | agree (one test line and a plan file) |
| 94585f88 | refactor | agree (inferred: 85 files, only spot-read) |
| ddd73e96 | refactor | agree (`CONNECTION_SLOTS` is extracted, same behaviour) |
| fa85b2a2 | revert | agree |
| 893e3d94 | docs and plan | agree |
| d61955d8 (no) | sequence | agree: a missing status step, and the pipeline is gone |
| e29acc66 (no) | storage | agree: the arrival task is gone |
| cc2fbc58 (no) | UI | agree: CSS layout |
| 7db4ee5b (no) | storage | **debatable**: "a call is recorded exactly once" is property-shaped (partly). The Mock code is gone, so there is no practical effect |
| 92662ebc (no) | HTTP | agree at HEAD: the template is gone |

Error rate: 1 of 10 in the "not a bug" sample, and 0-1 of 5 in the "no" sample. One more error is
outside the sample. For 14c8ec20 the scout said "yes, the guard dropped one too few". I put the
old `take_while` count back into `drop_to_free` (`reverts/revert-14c8ec20.patch`), and all 27
history-cut tests still pass, the new property included (`logs/revert-14c8ec20.log`). The old
`take_while` checks `freed < excess` before it adds the size, which is the same as the new
`while` loop. The commit message says "review fixes". Verdict: refactor, not a bug fix (inferred
from the passing revert and the diff).

## 2. Fixed bugs: anti-gaming proofs

Every run is `run.sh <tag> <pattern> <target>` from this folder. The script wraps
`python build.py test-pattern` in the worktree and writes `logs/<tag>.log`. To revert, run
`git -C ../../ambition-wt/properties apply reverts/<patch>`. To restore, run
`git -C ../../ambition-wt/properties checkout -- <file>`. Between runs, delete both the
worktree's root `proptest-regressions/` folder (lib tests) and `tests/storage/*.proptest-regressions`
(integration tests). The reason: proptest replays the stored failing seeds before it generates new
cases. A revert run with an old seed file fails on the replayed seed, so it does not show that the
generator finds the bug. The storage files are easy to miss, because `.gitignore:223`
(`*.proptest-regressions`) hides them from `git status`. Two of them are still in the worktree, for
`world_storage.rs` and `changes.rs`.

| Bug | Property (file) | HEAD | Old bug back: shrunk input | Restore |
|---|---|---|---|---|
| 5b9c6994 reasoning-only reply became text | `prop_only_non_blank_content_becomes_the_answer` (`response_tests.rs`) | pass `resp-head` | fail `resp-revert`: content absent, `reasoning_content: "a"` | pass `resp-restore` |
| 3e41eb8a failed writer emptied the Room | `prop_a_writer_with_no_reading_keeps_the_room_and_the_characters_present` (`game_rules_tests.rs`) | pass | domain mutant fails `revert-3e41eb8a`: mask [F,T,F,F]. **The real revert in `runner.rs` passes the property** (`revert-3e41eb8a-runner-prop`). The existing example `test_after_narration_keeps_the_state_when_the_agent_fails` catches it (`revert-3e41eb8a-runner-example`) | pass |
| 99f95b07 sanitizer lost characters | `prop_only_a_complete_brace_span_is_filtered_from_the_players_text` (`assembler_tests.rs`, CASE `assembler-input-braces-property`) | pass `head-sanitize` | fail `revert-99f95b07`: `"{{}}"` became `[FILTERED]` | pass |
| f1521a0f re-seed gave a new World id | `prop_a_reseed_keeps_the_world_id_and_its_characters` (`tests/storage/world_storage.rs`) | pass `head-prop_a_reseed_keeps` | fail `revert-f1521a0f`: id 2, expected 1 | pass (the HEAD run) |
| f03ee45f create replaced an existing World | `prop_a_create_on_an_existing_key_is_refused_and_changes_nothing` (same file) | pass | fail `revert-f03ee45f`: key "a", `Ok(1)` | pass (the HEAD run) |
| c5ba1958 added Room not found (rule guard) | `prop_the_room_is_found_for_a_map_room_and_an_added_room` | pass | mutant fails `mutant-c5ba1958`: current "added_a" | pass |
| 27f87ba2 write raised no number | existing `each_kind_of_write_raises_exactly_its_kinds` (14-value table, `tests/storage/changes.rs`) | pass | `reverts/mutant-27f87ba2.patch` (SetSwipeText raises nothing) fails it (`fixes-storage`, a combined run, see below) | pass |
| 14c8ec20 | `prop_drop_to_free_drops_the_fewest_messages_that_reach_the_excess` (`history_cut_tests.rs`) | pass | not a bug, see §1. The property stays as a guard. Track 04 owns the cut invariants | — |

`logs/fixes-storage.log` is one combined run with `fix-08.patch`, `fix-15.patch` and
`reverts/mutant-27f87ba2.patch` applied together. Its single failure is the mutant target.

The 5b9c6994 revert is partial (known). It puts back the reasoning fallback, but it keeps today's
`ChatAnswer` shape and the blank-content refusal. The 3e41eb8a lesson (known): a property next to
the domain rule cannot see a revert at the call site. I added no property to the legacy-listed
`runner_tests.rs`, because its existing example test already catches the revert.

Not done in this pass: 856e36a5 has no legal unit-test place for `job.rs`, and it needs an HTTP
test. 38c14796 and 5fa46615 (shortlist items 17 and 18) ran out of time. 1fceb065 (TypeScript) is
skipped on purpose.

## 3. Open bugs: tests that fail at HEAD (known, logs cited)

| Issue | Test | HEAD result (shrunk) | Fix |
|---|---|---|---|
| 14 Trigger follows HashMap order | `prop_one_state_fires_the_same_trigger_on_every_read_of_the_world` | fail: anna vs bert, cast [bert,anna,carla,dora]. The failure comes from the random HashMap order, so the shrunk cast differs from run to run (the review's rerun got bert vs anna). Each run still fails with near certainty | needs an owner decision on the order |
| 05 added Rooms share an id | `prop_each_walk_to_an_unknown_place_adds_its_own_room` | fail: ["far_aab"] vs ["far_aaa","far_aab"] | none written |
| 08 map write outside the transaction | `prop_a_failed_map_write_leaves_the_world_row_unchanged` (a SQLite trigger fails the map UPDATE) | fail: name "Aaax", expected "Aaa" | `fix-08.patch` (one transaction): passes in the combined run `fixes-storage` (with fix-15 and the 27f87ba2 mutant also applied). There is no separate fix-08 run |
| 15 a unit on a removed Game raises its counter | `a_unit_on_a_removed_game_raises_no_per_game_number` (CASE `storage-changes-tx-removed-game`, a loop over the 6 Game-row writes) | fail: SetGameFailure on a removed Game returns `Ok(())` and raises busy_state from 0 to 1 (proptest form `logs/head-removed-game.log`; loop form `review-logs/r-issue15-head.log`) | `fix-15.patch` (checks the changed rows): passes (`fix-15`, `fixes-storage`) |
| 09 one bad map file stops seeding | `prop_one_world_with_a_bad_map_does_not_stop_the_other_seeds` (lib, 32 cases) | fail: 2 Worlds, bad=0, missing map, then the Persona is not seeded (`head-lib-all`) | `fix-09.patch` (warn and skip): passes (`fix-09`) |
| 07 times_met | `prop_times_met_rises_only_when_the_character_enters` (the undisputed half only) | pass | needs a decision: every entry, or distinct visits |

Notes. Issue 15 is a loop and not a proptest, because the domain has 6 values. As a proptest it
cost 13.8 s for 256 fresh databases. The loop form fails at HEAD (known,
`review-logs/r-issue15-head.log`) and passes with fix-15. A unit that deletes a removed Game also
raises the `games` number (`head-removed-game`, first run). I left that out of the property,
because storage.md:68 speaks only of per-Game numbers.

Placement: two new properties sit in files on the legacy list:
`prop_only_non_blank_content_becomes_the_answer` in `response_tests.rs`, and
`prop_one_world_with_a_bad_map_does_not_stop_the_other_seeds` in `load_tests.rs`. The guardrail
allows this, because the list holds files and not test counts. But `tests/STRATEGY.md` says that
list only shrinks. For a real merge, I recommend moving the answer-rule property to the seam
contract `adapters/driven/llm/providers/chat_completions_tests.rs` with one CASE tag, and moving
the seeding property to the `bootstrap` integration binary (`tests/bootstrap/`).

Skipped: 11 and 18 (no JS test harness for property tests), 12 and 13 (they need owner decisions),
16 (its real seam is the HTTP handler, and its fix belongs with fix-08 because both change
`update_world`), and 06 (track 04 owns the token budget).

## 4. One verdict row for each of the 53 fixed bugs

- **Property and revert proof:** 5b9c6994, 99f95b07, f1521a0f, f03ee45f.
- **Property and a mutant proof, with an existing example test for the call-site revert:**
  3e41eb8a.
- **Property guard and a mutant proof (the rule survives):** c5ba1958.
- **Existing exhaustive table, mutant proven:** 27f87ba2.
- **Not a bug (the revert proves it), guard property kept:** 14c8ec20.
- **Property-shaped, not done:** 856e36a5 (needs an HTTP-tier test). Also 4a074808: besides the
  browser fixes, it changes two HTTP answers. Stop answers 500 when it fails, and a swipe switch on
  a Message that is no longer last answers 409 (`answer_words.rs:30`). Both are HTTP-tier rules. A
  property may not be needed, but the reason is not "browser only".
- **Property-shaped, partly done or guards possible, not done:** 38c14796, 5fa46615 and
  7c31e60b (the status and step rules), 83103583, b12f0786, 8449a491.
- **Property-shaped, but the code is gone:** 7df55ec9, 72cfffdc and 87149457.
- **Not property-shaped, concurrency or a sequence whose code is gone:** 994138b6, b319579d,
  d61955d8, 2fd24857, df75ab4d, 2b577288, 9657b2fe, e29acc66 and 7db4ee5b.
- **Browser tier only (proptest cannot drive Playwright):** fcd76b9f, 82531b0b,
  067ac8f2, 9b78b671, c754deb9, 29fb773a, 775cc2aa, d7ab963b, d71af65c, 5b3fd846, a9a93b71,
  8f4f9528, f2cb3c51, ddf25435, cc2fbc58, a68ad764, 782ca8e5, e539bb7d, e63ddb1a, cdd0e25c and
  92662ebc.
- **Tooling, skipped:** 1fceb065 and 10a375e0 (TypeScript), and 2bc90d39 and 77d58430.

## 5. Findings for the owner

- **Windows gap (known, not fixed):** proptest is a dev-dependency only under
  `cfg(not(windows))` (Cargo.toml:41,49). The existing `game_rules_tests` and all my new modules
  use it with no gate. So `cargo test` cannot build on Windows. This gap is older than this patch,
  and it is not about proptest alone. `tempfile` (Cargo.toml:51) and `tower` (:43) are in the same
  non-Windows table. Both are already used with no gate, for example `tempfile` in
  `src/bootstrap/run_tests.rs`. The new modules widen the gap but do not create it.
- The in-memory and SQLite world-storage test pairs now run the same code, because
  `new_in_memory` is SQLite `:memory:`. This duplication is left to another track.
- A failing proptest saves its seed and replays it first on every later run. The lib tests write a
  root `proptest-regressions/` folder, which is not ignored (inferred from proptest's default). The
  integration tests write `tests/storage/<file>.proptest-regressions`, which `.gitignore:223`
  ignores, so these files are easy to miss.

## Review corrections applied

An Opus review (`review.md`, ACCEPT WITH CORRECTIONS) reran the proofs. I applied its 8 required
corrections:

1. The headline count is now 4 real-revert proofs plus 1 mutant proof. 3e41eb8a is not counted.
2. Issue 15 failing at HEAD is now known (`review-logs/r-issue15-head.log`).
3. The run steps now say to delete both seed locations, and why.
4. The Windows gap is older than this patch and also affects `tempfile` and `tower`.
5. `fixes-storage.log` is labelled as one combined run.
6. 4a074808 moved out of "browser tier only", because it changes two HTTP answers.
7. A placement note for the two properties in legacy-list files, with a target for each.
8. Issue 14: the HEAD failure is random, so the shrunk cast varies between runs.
