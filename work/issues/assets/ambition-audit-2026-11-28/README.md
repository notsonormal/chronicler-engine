# Ambition audit, 2026-11-28/29

> **The copy in `work/` (2026-11-29).** This folder is a copy of `~/.local/share/chronicler-evidence/issues/40/ambition-audit/`, outside the checkout. It holds this summary, the shared rules, and for each track its inventory or catalogue, its report, its review and its patches. The raw logs, the Kani logs, the scratch scripts and the timing data stay in `~/.local/share/chronicler-evidence/issues/40/ambition-audit/` on the machine of the audit. So a link to one of them in these files does not resolve here. Every `file:line` cites `d0c84fc1` unless the text says otherwise. The work records that carry each finding are in the table *Where each finding went* at the end of this file.

This audit gave four absurd targets to coding agents on purpose. None of the targets was reached. The value is in what blocks each target, and in the bugs found on the way. Every result below was rerun by an independent reviewer, and each track's report carries the reviewer's corrections.

- **Base:** branch `long-term-memory-2` at `d0c84fc1`. The branch moved to `8e1f2c77` during the night (12 commits of issue 28 from another session). All 15 patches of this audit still apply to `8e1f2c77` (`git apply --check`, 2026-11-29).
- **Method:** one read-only scout per track wrote an inventory. Then one Opus agent per track ran experiments in its own locked worktree. Then an Opus reviewer reran each track's proofs: it undid fixes, reran Kani and TLC, and repeated timings. Each reviewer gave ACCEPT WITH CORRECTIONS, and each agent applied its corrections.
- **Rules:** `RULES.md`. A target that is not reached is a valid result. A target reached by cheating is not.
- **Labels:** known = measured or read, with a source. Inferred = reasoned from known facts. Guessed = an estimate.

## Where the findings went (2026-11-29)

The owner answered the questions of this audit on 2026-11-29. Each finding went to the work record that already owns its area. No new map was made. The status of a record is in the record, not here.

| Finding | Record |
|---|---|
| Land A1, the private slot lock of the Python tests | [issue 31](../../closed/31-chore-python-tests-take-the-machine-wide-build-slot.md) |
| The two slowest integration tests | [issue 32](../../closed/32-chore-the-slowest-integration-tests-read-the-story-again-for-each-message.md) |
| Stream the Narration to the screen | [issue 30](../../pending/30-feature-stream-the-narration-to-the-screen.md) |
| One shared HTTP client | [fable-audit ticket 06](../../../wayfinder-maps/fable-audit/issues/06-task-engine-fixes-second-group.md), Comments |
| The story memory writer after the response (owner decision) | [long-term memory ticket 21](../../../wayfinder-maps/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md) |
| The deletion patches of track 02 | [issue 33](../../pending/33-chore-land-the-ambition-audit-deletions.md) |
| The Windows dev-dependency gap | [issue 34](../../pending/34-bug-the-lib-tests-need-dev-dependencies-that-windows-does-not-get.md) |
| Owner decisions on issues 07, 12, 13 and 14 | [issue 07](../../closed/07-bug-times-met-counts-every-entry.md), [issue 12](../../closed/12-bug-failed-job-with-no-failure-line.md), [issue 13](../../closed/13-question-accept-keeps-the-options-failure.md), [issue 14](../../closed/14-bug-trigger-choice-follows-hash-order.md) |
| B7, a Character present twice | [invariant-audit ticket 17](../../../wayfinder-maps/invariant-audit/issues/17-task-a-character-named-twice-is-present-twice.md) |
| D3b, a marker left after one clean pass | [invariant-audit ticket 18](../../../wayfinder-maps/invariant-audit/issues/18-task-one-clean-pass-leaves-a-turn-marker.md) |
| C6 and C8, one long Message passes the writer call limit | [invariant-audit ticket 19](../../../wayfinder-maps/invariant-audit/issues/19-task-one-long-message-passes-the-writer-call-limit.md) |
| The 16,000-character limit on typed Input (owner decision), and D1, D1b and D2 | [invariant-audit ticket 04](../../../wayfinder-maps/invariant-audit/issues/04-task-size-limits-of-agent-calls.md) and [issue 06](../../pending/06-bug-overflow-guard-asks-for-a-one-token-answer.md), Comments |
| G1, G2, F7, issue 08 | invariant-audit tickets [11](../../../wayfinder-maps/invariant-audit/issues/11-grilling-story-record-writes.md), [02](../../../wayfinder-maps/invariant-audit/issues/02-grilling-runtime-world-validation.md), [05](../../../wayfinder-maps/invariant-audit/issues/05-task-read-the-active-game-once.md) and [07](../../../wayfinder-maps/invariant-audit/issues/07-task-all-or-nothing-world-edit-and-reset.md), Comments |
| G3, and the sanitizer table test | fable-audit tickets [02](../../../wayfinder-maps/fable-audit/issues/02-task-engine-fixes.md) and [07](../../../wayfinder-maps/fable-audit/issues/07-task-pin-what-the-mutation-run-missed.md), Comments |
| The failing tests and fixes of issues 05, 08, 09 and 15 | Those issues, Comments |
| A large untracked folder stalls `build.py` | [issue 35](../../closed/35-bug-build-py-stalls-on-a-large-untracked-folder.md) |
| Merge the integration test roots into one binary | [issue 36](../../closed/36-chore-merge-the-integration-test-roots-into-one-binary.md) |
| Run only the tests that a change can reach | [issue 37](../../pending/37-feature-run-only-the-tests-a-change-can-reach.md) |
| SQLite WAL and `synchronous=NORMAL` | [issue 38](../../closed/38-question-sqlite-wal-and-synchronous-normal.md) |
| Release Send when the Narration is saved | [issue 39](../../pending/39-question-release-send-when-the-narration-is-saved.md) |
| The passing properties and the Kani proofs | [issue 40](../../pending/40-chore-keep-the-audit-properties-and-proofs-as-regular-checks.md) |
| The probe database ran a draft of migration step 35 | [issue 41](../../closed/41-bug-the-probe-database-ran-a-draft-of-migration-step-35.md) |
| The deletion ideas that the audit did not try | [issue 42](../../pending/42-chore-the-other-deletion-ideas-of-the-ambition-audit.md) |

Not filed: the test reduction (the owner put it off on 2026-11-29), the build slot queue (already [retro-issue-bucket issue 129](../../../wayfinder-maps/retro-issue-bucket/issues/129-build-slot-has-no-order.md)), the test machinery in the binary (decided on 2026-10-20), and a crate split or Cranelift (declined on 2026-10-16, platform-choice ticket 07). Two speed ideas were left out on purpose: one browser page per test runner, because it gives up the isolation of the browser tests for a guessed saving of 20 to 25 % of that tier, and `clippy --lib` for a change in `src/` only, a guessed 10 s per run.

## The four targets

| Target | Result | Distance | What blocks it |
|---|---|---|---|
| Make it 100× faster | Dev loop: 2–3× on a busy machine, about 1.3× on an idle one. Player turn: about 1.15× on a normal turn, 5–13× on a turn with a history cut | Far | The dev loop waits for the one build slot more than it works. A turn is model time: the engine's own work is under 0.15 s of a 3–5 s turn |
| Delete half the codebase | 824 Rust code lines deleted (0.9 %), every gate passes, 590 of 590 spec scenarios covered | 1.9 % of the target | 77 % of the Rust code is tests, and each of the 590 spec scenarios must keep a covering test. Production code is 18,790 lines, and almost none of it is dead |
| Turn every fixed bug into a property test | 5 of 53 real bug fixes have a property test that fails when the old bug comes back | 9 % | The other 48: an example test already covers the bug, the bug lives in the browser, or the code the fix touched is gone |
| Prove the implicit invariants or find counterexamples | Of 60 invariants: 3 proven within small bounds (Kani), 9 broken, 26 not checked. One more broken rule (B7) is outside the list | 3 proofs | Most rules live only in a comment or a spec sentence. Kani runs out of memory at about 3.7 GB, and it cannot model concurrency |

## What to do next, ranked

1. **Land `01-faster/A1-pyslot.patch`** (5 lines, test support only). With it, the Python tests stop taking the machine-wide build slot. Reviewer rerun: 71 s → 14 s while another process held the slot. On 2026-11-28 the worst single Python step was 1,220 s, mostly waiting for the slot. Issue 129, filed tonight by the issue 28 retro, asks the larger question: should the slot serve its waiters in order?
2. **Fix the new broken rules from track 04.** Nothing in `work/` records these three:
   - **B7:** a Quantifier answer that names one Character twice, such as `["carla","carla"]`, makes that Character present twice and raises `times_met` by 2. The fix: remove repeats in `known_ids_among` (`quantifier/utils/parser.rs:32`), or make the Characters present a set.
   - **C6/C8:** one Message above the call limit of the story memory writer (about 16,000 characters) goes into a writer call alone and breaks the limit that `history_cut.rs` states. This needs your decision first (question 5 below).
   - **D3b:** one pass of `sanitize_llm_output` can leave a turn marker in the stored Narration, for example from the input `<thought><channel|>`.
3. **Use the failing tests to close known tickets.** These tests fail at `d0c84fc1` and are ready to pair with fixes:

   | Defect | Already filed as | Test and fix from this audit |
   |---|---|---|
   | The prompt can pass its input limit, and the engine then asks for a 1-token answer (D1, D1b, D2) | issue 06; invariant-audit ticket 04 (llm-10) | `04-invariants/checks.patch`, `checks2.patch`; Kani counterexample for D2 |
   | Story text can close a prompt block, for example `</ConversationHistory>` (G3) | fable-audit ticket 02, change 7 | `04-invariants/checks.patch` |
   | A request can act on the wrong Game after a Game switch in another tab (F7) | invariant-audit ticket 05 | TLC trace `04-invariants/tla/F7TwoReads.out`; the fix model `F7OneRead.tla` passes. Exposed routes: `/action`, `/action/check`, `/reset` (the worst case), Autoplay start, `/status/reset-busy` |
   | A stored Swipe index past the last Swipe reads back as 0 with no error (G1) | invariant-audit storage-03 | `04-invariants/checks2.patch` |
   | Unknown keys in World and Character files load with no error (G2) | invariant-audit ticket 02 (grilling) | `04-invariants/checks2.patch`, `g2/check_unknown_keys.out` |
   | The fired Trigger follows HashMap order (issue 14) | issue 14; invariant-audit world-04; fable-audit ticket 02 | `03-bugs-to-properties/properties.patch` |
   | A failed map write keeps the new World row (issue 08) | issue 08; invariant-audit ticket 07 | `properties.patch` + `fix-08.patch` |
   | One bad map file stops all seeding (issue 09) | issue 09 | `properties.patch` + `fix-09.patch` |
   | A write on a removed Game raises its change counter (issue 15) | issue 15 | `properties.patch` + `fix-15.patch` |
   | Two Rooms added in the same second get the same id (issue 05) | issue 05 | `properties.patch` (no fix written) |

4. **Make turns with a history cut faster.** On those turns, the story memory writer runs before the Narration and adds 17–51 s (known, track 01). Moving it after the Narration or between turns gives 5–13× on those turns. This needs your decision (question 6 below).
5. **The two known turn-speed fixes, now measured.** Both were already in `fable-audit/assets/engine-defects-and-risks.md` §7. Track 01 measured them:
   - **One shared HTTP client:** each model call builds a new client, which costs 0.21 s per call (median). That is 8–12 % of a normal turn.
   - **Streaming the Narration:** the first word would show 1.0–1.5 s sooner, 1.6–2.6× faster.
6. **Smaller dev-loop fixes:**
   - **The slowest test:** `story_memory::test_a_cut_over_one_call_makes_several_writer_calls_before_the_narration` takes 16 s. The test reads the 400-Message story again for each of about 200 Message ids (known). A test-only fix reads the story once. It should run in under 1 s (inferred, not measured).
   - **Fewer test binaries:** merging the integration test roots into one binary saves about 6–8 s per full relink (inferred).
7. **The deletion patches of track 02 are safe to land, but small:**
   - **`02-delete-half/A-free.patch`:** dead code and the `parking_lot` dependency, about 200 lines.
   - **`B-dedup-actions.patch`:** repeated setup in one test file. The same tests still catch three deliberate bugs.
   - **`C-traits.patch`:** removes the three Agent hook traits.
   - **`D-quarantine.patch`:** 14 duplicate quarantined tests, each with a reviewed twin.

   More test deduplication would give about 4,200–5,900 more lines (inferred).

## Questions only you can answer

1. **Issue 14:** when several Triggers match, which one fires? This is already ticket 01 of `invariant-audit`.
2. **Issue 07:** does `times_met` count every entry of a Character, or only distinct visits?
3. **Issues 12 and 13:** what should happen in each case? The track 03 report has the details.
4. **The browser tier:** about 16,000 lines and 220 s of each full gate. In a sample of 15 browser scenarios, none was fully covered by an HTTP test, so the tier is the only check of client-side behaviour. I recommend that you keep it.
5. **A Message above the writer call limit (C6/C8):** split it, or refuse such long input at the HTTP edge?
6. **The story memory writer off the Send path:** may the next Narration miss the newest memory entry for one turn, in return for cut turns of about 4 s instead of 21–52 s?

## The tracks

Each folder holds the scout's inventory, the experiment report (`report.md`, conclusion first), the reviewer's `review.md`, the patches and the evidence files.

### 01-faster

- **Dev loop.** On 2026-11-28, 186 build runs across all checkouts waited 17,186 s for the build slot and spent 9,794 s working (known; summed over overlapping runs, so it undercounts the waits). The slot has no queue: the first process to poll after a release wins, and one step waited 1,585 s. The waits came mostly from long holders: a `cargo-mutants` run from another session, and tonight's Kani proofs.
- **Lowest possible gate.** Without slot waits, the full gate takes about 440 s, and its work cannot go below about 300 s on this machine. The browser tier takes 214–237 s of that, CPU-bound with three Chromiums on three CPUs.
- **The only 100× lever:** run only the tests that a change can reach. That needs a map from modules to tests, which nobody keeps today (guessed effort: large).
- **Player turn.** A normal turn shows the Narration after 2.8–3.6 s. The engine's own work is under 0.15 s, and the rest is model time. The track used 20 of the 24 real model calls it was allowed (DeepSeek V4.1 Flash via OpenCode Go).
- **SQLite.** WAL with `synchronous=NORMAL` takes a commit from 2.43 ms to 0.04 ms. That is under 0.5 % of a turn, so it matters only under concurrency.

### 02-delete-half

- **What went:** 10 dead production items with their own tests; repeated setup in `tests/http/actions.rs` (1,047 → 798 lines, same 27 test names and scenario tags); the three Agent hook traits; 14 duplicate quarantined tests (quarantine count 67 → 53).
- **What the review caught:** one deleted quarantined test (`test_create_game_with_world_key`) was the only check that a new Game stores its World. It is restored.
- **Not done:** flattening the `http/<area>/handlers/` folders. A guardrail check runs only on paths that contain `/handlers/`, so flattening would switch that check off without anyone noticing. It would also save only about 90 lines.
- **How far half is:** about 6–8 % without decisions from you. With the browser tier and the guardrail tests deleted, about 33–35 %.
- **The line count covers Rust only.** It leaves out about 15,500 lines of Python, 3,900 lines of dashboard JavaScript and CSS, and 22,600 lines of agent tooling.
- **Already decided:** the test machinery ships in the production binary, because `testing` is a default feature. You decided on 2026-10-20 to keep it (`work/_closed/rust-rebuild-build/issues/22-test-machinery-in-production.md`).

### 03-bugs-to-properties

- **Which fixes count.** 966 commits hold 53 real bug fixes. Five now have a property test that fails when the old bug comes back. Four were proven by undoing the fix (5b9c6994, 99f95b07, f1521a0f, f03ee45f). One was proven by a deliberate small bug in the rule (c5ba1958).
- **One test that does not count:** the 3e41eb8a property still passes when that fix is undone, so it does not meet the audit rule.
- **Errors in the scout's sorting:** in a sample of 10 commits sorted as "not a bug", 1 was a bug fix. Commit 14c8ec20 was sorted as a bug fix, but undoing it changes no behaviour.
- **Cost:** the three World-storage properties take about 4 s each, because each case migrates a fresh database. 16 cases are enough for them.
- **Windows:** proptest, `tempfile` and `tower` are dev-dependencies only off Windows. So the tests cannot build on Windows. This is older than the audit.

### 04-invariants

- **Read first:** the "Final verdicts (after review)" section at the top of `report.md` lists the broken rules in order of value, the rules that hold, and 10 ranked fixes.
- **What "proven" means here:** Kani checked every input inside small stated bounds, for example at most 5 history rows or at most 2 Swipes. It did not check all inputs. The three proofs:
  - **D5:** the memory reserve leaves the history at least half its space.
  - **C4:** the cover mark counts only the covered Messages at the front.
  - **S2:** the active Swipe index stays inside its Swipes, for the domain methods only.
- **Kani overturned one result of random testing:** D2 held under 3,000 random cases, but Kani found the exact-fill case that breaks it.
- **The audit missed earlier work at first:** the track 04 scout did not read the earlier invariant audit (`work/wayfinder-maps/invariant-audit/`, 53 invariants, 2026-11-08). The two lists overlap. The table in step 3 of the ranked list names the known tickets. B7, C6/C8 and D3b appear in neither the earlier audit nor any ticket (inferred: a text search of `work/` finds none).

## Did the absurd targets help?

Mostly yes (inferred). The targets forced the agents past local edits to structural causes:

- the build slot and the model-bound turn (track 01);
- the share of test code and the spec rule (track 02);
- the browser tier and the lost code paths (track 03);
- rules held only by comments (track 04).

The risk of gaming showed up as expected, and the reviewers caught each case:

- one weaker test twin was deleted;
- a count of 6 proven fixes was really 5;
- a deletion estimate was extrapolated from one unusually duplicated file;
- the first track 04 agent skipped Kani.

So keep the independent rerun step if you use this method again.

## Where things are

- **Reports:** `~/.local/share/chronicler-evidence/issues/40/ambition-audit/<track>/`, 16 MB in total. `RULES.md` holds the agent rules.
- **Worktrees:** `tmp/ambition-wt/{faster,delete-half,properties,invariants}`, all detached at `d0c84fc1`. Each holds its uncommitted changes and is locked with the reason "ambition audit 2026-11-28 (do not remove)". Together they use 16 GB, mostly cargo target folders (`invariants/target-kani` is 1.4 GB).
- **Clean-up when you are done:** run `git worktree unlock <path>` and `git worktree remove --force <path>` for each worktree. The patches in the report folders keep every change. I left one orphaned track 01 browser test process running for 2 h 45 min; I stopped it on 2026-11-29.
- **Main checkout:** no audit agent changed it. Kani 0.68.0 is installed in `~/.cargo/bin`, with its files in `~/.kani` (485 MB) and the toolchain `nightly-2026-08-21` in `/usr/local/rustup`.
