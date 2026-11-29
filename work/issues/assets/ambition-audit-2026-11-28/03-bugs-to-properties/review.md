# Review of track 03 (bugs to properties)

**Verdict: ACCEPT WITH CORRECTIONS.**

I reran the proofs instead of reading the logs. Every revert proof I ran holds. Every open-bug test I ran
fails at HEAD for the reason the report gives. The tests are real properties. One headline count is wrong,
and some smaller statements are wrong or too strong. The corrections are listed below the table.

Every rerun log is in `review-logs/` beside this file. `review-logs/rrun.sh` is my copy of `run.sh`. It
deletes the proptest seed files before and after each run. Worktree diff md5: before
`ed567b977481749750fc7fcce3bad07e`, after `ed567b977481749750fc7fcce3bad07e`. This equals the md5 of
`properties.patch`. The two ignored seed files in `tests/storage/` were set aside during my runs, then put
back byte for byte (same md5).

## Claims checked

| # | Claim | What I ran or read | Result | Log / note |
|---|---|---|---|---|
| 1 | Only test files differ from HEAD, and the diff equals `properties.patch` | `git status`, `git diff --stat`, `diff` against the patch | CONFIRMED | 7 files, +617, 0 deletions. Byte-identical to the patch. No untracked files |
| 2 | 5b9c6994: the property passes, fails on the revert, passes after restore | ran it at HEAD, with the revert, after restore | CONFIRMED | `r-resp-head` pass. `r-resp-revert` fail: content Absent, `reasoning_content: "a"`. `r-resp-restore` pass |
| 3 | The 5b9c6994 revert is partial, but the claim is fair | `git show 5b9c6994`, and the old `response.rs` | CONFIRMED | The revert restores the core old behaviour: no content, so the `reasoning`/`reasoning_content` text becomes the answer. It keeps today's `ChatAnswer` and the blank-content path. The shrunk input is the exact bug in the commit message. Fair |
| 4 | 99f95b07: the same three runs | ran all three | CONFIRMED | `r-san-head` pass. `r-san-revert` fail: `"{{}}"` became `[FILTERED]`. `r-san-restore` pass. The revert is the old peekable code, copied line for line from `99f95b07^` |
| 5 | f1521a0f: the same three runs | ran all three | CONFIRMED | `r-f1521a0f-revert` fail: id 2, expected 1. Restore pass in `r-world-restore`. The old `INSERT OR REPLACE` is the real pre-fix SQL |
| 6 | f03ee45f: the same three runs | ran all three | CONFIRMED | `r-f03ee45f-revert` fail: key `"a"`, `Ok(1)`. Restore pass in `r-world-restore`. Sending create through the upsert is what the old `create_world` did (`self.seed_world(...)`) |
| 7 | c5ba1958: a mutant fails the property | ran the mutant and the restore | CONFIRMED (mutant) | `r-c5ba1958-mutant` fail: current `"added_a"`. `r-c5ba1958-restore` pass. The old call site in `phases.rs` is gone, so a mutant of `room_by_id` is the only option. The report labels it a mutant. Fair |
| 8 | 3e41eb8a: the property catches a domain mutant only, and the real revert passes | read the logs, did not rerun | CONFIRMED as the report states it | `logs/revert-3e41eb8a-runner-prop` shows 1 passed. The property does **not** meet the anti-gaming rule for this bug. The report body says so, but the Conclusion counts it (correction 1) |
| 9 | 27f87ba2: the existing table catches a mutant | read `logs/fixes-storage.log` | CONFIRMED | The only failure is `each_kind_of_write_raises_exactly_its_kinds` ("the kinds that SetSwipeText moved"). The run had fix-08, fix-15 and the mutant applied together (correction 5) |
| 10 | 14c8ec20 is a refactor, not a bug fix | `git show 14c8ec20`, and read the revert and its log | CONFIRMED | The old `take_while` checks `freed < excess` before it adds the size. That is the same as the new `while` loop. The other `src` change (recorder by `preset_type()`) is equal too, because at that commit `preset_type()` is Impersonate only for `Generation::Impersonate`. `logs/revert-14c8ec20`: 27/27 pass |
| 11 | Issue 14 fails at HEAD | ran it | CONFIRMED | `r-issue14-head`: bert vs anna. My shrunk cast is in a different order from the report's. That is expected, because the failure comes from the HashMap random state. Each run fails with near certainty, but the outcome is random (inferred) |
| 12 | Issue 05 fails at HEAD | ran it | CONFIRMED | `r-issue05-head`: `["far_aab"]` vs `["far_aaa","far_aab"]`. Cause: `Room::new_dynamic` makes the id from `dynamic_{unix seconds}` (`map.rs:52-60`). A case passes only when a second boundary falls between two steps |
| 13 | Issue 08 fails at HEAD | ran it | CONFIRMED | `r-world-head`: name `"Aaax"`, expected `"Aaa"`. The test fails on the assertion, not on setup. Its first assertion, `result.is_err()`, passed |
| 14 | Issue 15 fails at HEAD (the report marks this inferred) | ran the loop form | CONFIRMED, now known | `r-issue15-head`: SetGameFailure on a removed Game returns `Ok(())` and raises `busy_state` from 0 to 1 |
| 15 | Issue 09 fails at HEAD, and fix-09 makes it pass | ran it at HEAD, with `fix-09.patch` applied, then `git apply -R` | CONFIRMED | `r-issue09-head` fail: "the Persona is seeded", worlds=2, bad=0, missing map. `r-fix09` pass. After the reverse, the diff md5 is unchanged |
| 16 | The new tests are real properties | read all of `properties.patch` | CONFIRMED, with notes | See "Test quality" below. No test was weakened. The patch has no `-` lines |
| 17 | Placement passes the guardrails | ran `validate_seam_cases.py` and `check_test_structure.py` (Python, no build slot). Read the allowlist and the file-length rule. Did not run `build.py guardrails`, because the slot was held by cargo-mutants | CONFIRMED (inferred for the Rust guardrails) | Seam cases OK, test structure OK. `assembler_tests.rs` has 1700 non-blank lines, under the 2000 cap. The legacy-list files pass, because the list holds files, not test counts. See correction 7 for the intent of that list |
| 18 | `clippy` passes on the patch | read `logs/clippy.log` | CONFIRMED (read, not rerun) | `[OK] Running clippy` |
| 19 | Scout spot-check: 1/10 wrong (beb6e013), 0-1/5 debatable (7db4ee5b) | `git show` of both | CONFIRMED | beb6e013 moves the heal under the registry write lock. Its message says "post-fix lock-order", so it is a fix. 7db4ee5b says "double-save bug", so calling it property-shaped is fair |
| 20 | Verdict row 994138b6: concurrency, code gone | `git show`, `rg GenerationGuard` | CONFIRMED | `src/server/` and the guard no longer exist |
| 21 | Verdict row 7df55ec9: property-shaped, code gone | `git show`, `ls src/application/message_service.rs` | CONFIRMED | The file and `find_retry_anchor_msg` are gone |
| 22 | Verdict row 4a074808: browser tier only | `git show --stat` and the commit message | OVERSTATED | The commit also changes server answers. Stop now answers 500 when it fails. A swipe switch on a Message that is no longer last answers 409 (`answer_words.rs:30`). Both are HTTP-tier behaviour, not browser-only. "No property needed" may still hold, but the stated reason is wrong |
| 23 | Verdict row 83103583: property-shaped, not done | `git show` | CONFIRMED (judgement) | Seeding and a dangling connection id are guardable rules. The row is reasonable |
| 24 | Verdict row 2bc90d39: tooling | `git show --stat` | CONFIRMED | The fix is in the guardrail's cfg parsing |
| 25 | Storage properties cost 3-4 s each at 64 cases | my nextest lines | CONFIRMED | 3.1-3.6 s each. 6.5 s under load (`r-world-restore`) |
| 26 | A failing proptest writes an untracked `proptest-regressions/` folder that `.gitignore` does not cover | `git status --ignored`, `.gitignore:223`, and the files in the worktree | WRONG in part | The integration tests write `tests/storage/<file>.proptest-regressions`. `.gitignore:223` (`*.proptest-regressions`) ignores those files. Two of them sat in the worktree with old seeds. Only the lib tests use a root `proptest-regressions/` folder, and that folder is not ignored (inferred from proptest's `SourceParallel` default; I did not see it, because it was deleted) |
| 27 | Windows gap: proptest is a non-Windows dev-dependency, but its users have no gate | `Cargo.toml:41-52`, `rg tempfile::` | OVERSTATED | True, but the gap is older and wider. `tempfile`, `tower` and others are in the same non-Windows table, and `run_tests.rs`, `load_tests.rs` and `requires_migration/text_check.rs` already use `tempfile` with no gate. The new modules do not create the gap |

## Test quality (read)

- `prop_only_non_blank_content_becomes_the_answer` is a strong property. It covers 7 body dimensions, and
  its oracle states the whole answer rule, failure kinds included. One branch is loose. When the body has
  an API error, no choices, or a message that is not an object, any `Err` passes. The assertion can still
  fail.
- `prop_only_a_complete_brace_span_is_filtered...` uses a real generator over three shapes, and it catches
  the unclosed-span bug as well as the empty-span bug. The oracle is `prompt.contains(expected)`. With an
  empty `before`/`after` and the Span shape, that becomes "the prompt contains `[FILTERED]`". This is weak
  only if other text in the prompt is filtered too, which is a small risk.
- `prop_drop_to_free_drops_the_fewest...` states both bounds: enough Messages, and no extra Message. It is
  a real universal statement.
- `prop_a_writer_with_no_reading...` is a real property of the domain rule. It cannot see the real
  3e41eb8a regression (row 8).
- The issue 14 and issue 05 properties fail at random at HEAD (HashMap order and wall-clock seconds). They
  fail with near certainty, and they become deterministic once the bug is fixed. That is acceptable for a
  failing reproduction.
- `a_unit_on_a_removed_game_raises_no_per_game_number` is an exhaustive loop over a 6-value domain, not a
  proptest. That is a sound choice. Its CASE tag is valid.
- `prop_a_failed_map_write...` injects the failure with a raw SQLite trigger on `maps`, not through
  `Storage::with_failure`. STRATEGY.md prefers the box's own seam. `world_storage.rs` is not a declaring
  file, so no guardrail applies. The trigger is probably the only way to fail the second statement alone
  (inferred).
- No new test is `#[ignore]`d or skipped. Every assertion I read can fail.

## Required corrections

1. **Conclusion, sentence 2.** "6 got a property with a proof that it fails when the old bug comes back (5
   by revert, 1 by a mutant of the rule)" is wrong. Replace it with: "4 got a property that fails on a real
   revert (5b9c6994, 99f95b07, f1521a0f, f03ee45f). 1 got a guard property that fails on a mutant, because
   the old call site is gone (c5ba1958). For 3e41eb8a the property fails only on a domain mutant. The real
   revert in `runner.rs` passes it, and the existing example test catches that revert instead." This
   matches §2 and §4 of the report itself.
2. **§3, issue 15 note.** Remove "That it fails at HEAD is inferred". The loop form fails at HEAD:
   `review-logs/r-issue15-head.log`, SetGameFailure, `busy_state` 0 to 1, result `Ok(())`.
3. **§2, the run instructions, and §5, the regressions bullet.** The integration-test seeds live in
   `tests/storage/*.proptest-regressions`, and `.gitignore:223` ignores them. Only the lib tests use the
   root `proptest-regressions/` folder. Say to delete both between runs. Say why: proptest replays the
   stored seeds before it generates new cases. A revert run with an old seed file fails on the replayed
   seed, so it does not show that the generator finds the bug. The worktree still holds two such files,
   with seeds for `world_storage.rs` and `changes.rs`.
4. **§5, the Windows bullet.** Say that the gap is older than this patch, and that it is not about proptest
   alone. `tempfile` and `tower` are in the same non-Windows table and are already used with no gate, for
   example in `src/bootstrap/run_tests.rs`.
5. **§2, row 27f87ba2, and §3, row 08.** Say that `logs/fixes-storage.log` is one combined run with
   `fix-08.patch`, `fix-15.patch` and `reverts/mutant-27f87ba2.patch` applied together. Its single failure
   is the mutant target. The fix-08 pass is not shown in its own run.
6. **§4, browser tier row.** Move 4a074808 out of "browser tier only". It changes two HTTP answers: Stop
   answers 500 on failure, and a swipe switch on a Message that is no longer last answers 409. Put it under
   "property-shaped, not done" or "covered by scenarios", with that reason.
7. **§3/§4, a placement note (minor).** Two new properties sit in legacy-list files: `response_tests.rs`
   and `load_tests.rs`. The guardrail passes, but STRATEGY.md says the list "only shrinks", and its intent
   is that new unit tests go to a seam contract or a `domain/model/` file. Say this, or name the seam each
   test should move to before it lands.
8. **§3, issue 14.** Add that the HEAD failure is random: the shrunk cast differs from run to run. Each run
   still fails with near certainty.
