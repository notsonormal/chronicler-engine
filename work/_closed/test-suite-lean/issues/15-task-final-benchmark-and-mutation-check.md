# Run final wall-time benchmark and targeted mutation check

Type: task (AFK)
Status: resolved
Blocked by: 14

## Question

Verify the Destination of [Lean and fast integration and browser tests](../map.md) after [Prune and re-tier the browser test suite](14-build-prune-and-re-tier-browser-tests.md) lands on `main`:

1. **Before/after wall-time benchmark:** Run `python build.py integration`, `python build.py browser`, and full `python build.py` on an uncontended checkout, and compare wall times and test/scenario counts against the `chronicler-engine@1ba2812b` baseline (`browser` 200–228 s, `integration` 21–30 s uncontended, full gate 373–376 s; 720 scenarios; 49 Chromium launches). Note host differences (`wsl` vs `minipc`) clearly.
2. **Targeted mutation check:** Run `python build.py mutants` on production modules touched by deleted or merged tests across [ticket 06](06-task-drain-requires-migration-quarantine.md), [ticket 09](09-task-http-shared-rule-cleanup.md), [ticket 10](10-task-move-markup-and-style-checks.md), and [ticket 14](14-build-prune-and-re-tier-browser-tests.md) to confirm fault-detection coverage did not drop. Any new surviving mutant is either caught by a test or presented to the owner for explicit acceptance.
3. **Ambition audit Idea 1 check:** After ticket 14 lands, check how much repeated test set-up remains across `tests/http/` and `tests/browser/` (Idea 1 in `map.md` `Not yet specified`) so the owner can decide whether to close the map or add one last setup-dedup ticket.

## Done when

- Benchmark numbers and targeted mutation results are recorded under `## Answer` (with raw logs in `~/.local/share/chronicler-evidence/test-suite-lean/` if kept).
- Any regression in surviving mutants is resolved or explicitly accepted by the owner.
- Map readiness to close (and Idea 1 disposition) is reported to the owner.

## Answer

Resolved 2026-12-17 on `wsl` (8 CPUs; nextest `test-threads = 3`) at `main@ebb5d67f`. Raw logs, browser JUnit reports and both mutation run folders: `~/.local/share/chronicler-evidence/test-suite-lean/` (`t15-benchmark-wsl/`, `20261217-001345-all/`, `20261217-015230-all/`).

### 1. Wall-time benchmark

The map's baseline numbers (`browser` 200–228 s, full gate 373–376 s) were measured on the 3-CPU `minipc` under load. To compare like with like, `1ba2812b` was re-run on `wsl` in a temporary worktree, alternating with `main`, both warm.

| Step | `1ba2812b` on `wsl` | `ebb5d67f` on `wsl` |
|---|---|---|
| `integration` | 8.6–9.3 s (996 tests) | 10.3–11.7 s (1,059 tests) |
| `browser` wall | 45.4–52.9 s (49 tests) | 44.1–53.3 s (13 tests, 12 Chromium-launching runners) |
| `browser` CPU (user + sys, one paired run) | 93.8 s | 64.3 s |
| `browser` test-seconds (JUnit sum) | 127.3 s | 119.6 s |
| full gate | 82.8–102.3 s (`py-tests` 18.9 s; one known focus-check flake both runs) | 59.7–71.8 s |
| declared scenarios | 720 | 720 (other efforts added scenarios after ticket 14's 711) |

- Known: on `wsl`, `browser` wall time did not change. It is bound by its 3 test threads and the longest batches (`run_full_stack_batch_2` 14.8 s, `run_full_stack_batch_1` 12.6 s), not by CPU. CPU work fell about 31 %.
- Inferred: on the 3-CPU `minipc`, the CPU saved turns into wall time; ticket 12 measured `browser` 112.7–127.5 s against 305.3 s there, and ticket 14 a 69.68 s full gate. No same-day `minipc` re-run of `1ba2812b` was made.
- Known: the full gate is 23–30 s faster on `wsl`, mostly from skipping `py-tests` (ticket 07) and from clippy/compile changes (ticket 03).
- Known: `integration` grew by 63 tests from other efforts; tickets 06 and 09 removed tests, but the step was never a bottleneck.

### 2. Targeted mutation check

`scripts/mutation.py` runs only `--lib`, `storage`, `bootstrap` and `http` (`TEST_TARGETS`, same at `1ba2812b`). The browser binary never catches a mutant, and cargo-mutants cannot mutate JS, CSS or template bodies. So the browser deletions of tickets 10 and 14 cannot show up in a mutation run; this check covers tickets 06 and 09.

Selection (12 files, the HTTP handlers and services whose deleted tests touched them most; chosen by a scout from the ticket 06/09 diffs; the full 59-file candidate list is in `tmp/mutants-list-candidate-head.out` of that session, not kept): `settings/handlers/settings.rs`, `prompt_presets/handlers/prompt_presets.rs`, `screen/handlers/parts.rs`, `worlds/handlers/worlds.rs`, `rewrite/handlers/rewrite.rs`, `utils/error.rs`, `games/handlers/games.rs`, `screen/handlers/screen.rs`, `chat_window/handlers/chat_window.rs`, `application/prompt_preset_service.rs`, `action/handlers/actions.rs`, `history/handlers/history.rs`.

- Run `20261217-001345-all` at `ebb5d67f`: 377 mutants, 243 caught, **2 missed**, 132 unviable, 0 timeout (about 95 min).
- Both survivors are in `PromptPresetService::next_copy_name` (`+=` to `-=` and to `*=` on `copy_number`). The only test reaches "(Copy 2)", never "(Copy 3)".
- Run `20261217-015230-all` at `1ba2812b`, `--function PromptPresetService::next_copy_name`: the same 2 mutants missed. **Not a regression**: the gap predates this map, and no deleted test covered it.
- No new surviving mutant in the selection. A full baseline run of all 12 files was not made, because the only survivors were already proven to survive at baseline.

### 3. Remaining repeated set-up (ambition audit Idea 1)

A scout measured `tests/http/` and `tests/browser/` at `ebb5d67f` with line-window clone detection (5-line windows, normalized): 299 disjoint repeated blocks, 4,314 lines; an estimated **~1,000 net lines** a dedup would remove (~370 of them pure set-up), about 2 % of the test code, mostly blocks that repeat 2–3 times. The audit's 4,200–5,900 estimate covered all test files including `requires_migration/`, which ticket 06 deleted. Helpers exist but are often bypassed (`TestAppBuilder::default_test` 187 uses beside `app_with_script` 99; `click_and_settle` 47 uses beside 105 raw click chains). Top files: `tests/http/swipe_new.rs`, `tests/http/prompt_presets.rs`, `tests/http/actions.rs`, then `tests/browser/stub/action_controls.rs`. Wall-time effect: none expected. Recommendation: no dedup ticket on this map; close the map. Owner decides.

### Owner decisions, 2026-12-17

- Close the map with no set-up dedup ticket (Idea 1 ruled out of scope).
- Cover the `next_copy_name` gap with a test: scenario `21.33` now duplicates a third time and checks "Original (Copy 3)". Mutation run `20261217-030407-all`: 4 of 4 caught. Commit `6c088520` on branch `test-suite-lean/15-copy-3`, awaiting merge approval.
