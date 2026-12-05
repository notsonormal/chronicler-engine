# Structure-index test: results

The generated structure index does not earn its place. Neither pre-registered rule passes.

## Conditions and runs

- H: root `AGENTS.md` with the generated `## Structure` section, 29,480 bytes.
- N: the same file without that section, 5,637 bytes.
- Both trees come from `long-term-memory-2` head 0ea13ccf. Every other file is the same.
- 5 replicates per task and condition, 20 runs, all finished. The issue texts name no file, line or code symbol.
- The first-turn context was 16,931 tokens in H and 8,414 in N (medians). So the index added about 8,500 tokens to every turn.

## Medians

| Task | Cond | Composite | Automated | Judges | Cost $ | Turns | Calls before first edit | Wall s |
|---|---|---|---|---|---|---|---|---|
| T1 | H | 9.5 | 5.0 | 4.5 | 0.109 | 12 | 6 | 386 |
| T1 | N | 10.0 | 5.0 | 5.0 | 0.149 | 14 | 7 | 502 |
| T2 | H | 10.0 | 5.0 | 5.0 | 0.153 | 13 | 7 | 360 |
| T2 | N | 10.0 | 5.0 | 5.0 | 0.123 | 12 | 8 | 287 |

## The rules

- Rule 1 (median composite of H at least N + 1.0 on one task) fails. H is 0.5 lower on T1 and equal on T2. It cannot pass under any judge aggregation: N's medians are 10.0 on both tasks, the maximum, so H cannot be 1.0 higher.
- Rule 2 (median cost of H at most 0.8 of N on both tasks) fails. The ratio is 0.73 on T1 and 1.24 on T2.

The cost figures are noisy. Cache writes differ from run to run, and that is why H was cheaper on T1. The cache reads match the index's size: on T2, H read about 132,000 more cached tokens per run than N, close to 13 turns of 8,500 tokens.

## Where the file names came from

- In all 20 runs every automated score is 5.0. Every run passed the gate and every hidden probe.
- H runs opened 37 source files. The index was the only earlier source of a name once: `src/error.rs`, in one T2 run. That is also the usual Rust place for an error type.
- N runs opened 39 source files without the index. One name was not seen before it was opened (`swipe_state.rs`, from the domain term "Swipe state"). One was guessed from its test file.
- By-name searches (find, fd, ls, rg --files): 2 in all H runs, 1 in all N runs. Text searches dominate in both.
- No run opened `tests/AGENTS.md`, whose test-file index was in both conditions.

## Judging

- Three judges per task (judge-deepseek, judge-glm, judge-qwen), blinded, against the same rubric as the first ablation.
- Two judge-qwen sessions ran again before unblinding (see the pre-registration). The first T2 session graded nothing. The first T1 session lost packet 0a062d to the 50 KB output limit and scored it 0.
- All eight judge sessions stayed inside the judging folder and ran no git, cargo or build command. The one flag from `judge_audit.py` is an `awk` pattern, not a path.
- judge-deepseek and judge-glm gave identical T2 totals. The rerun of judge-qwen on T1 says some tests "pass on base" though they call a new function that does not exist there. That is a rubric reading, so its scores stand.

## Consequence

The pre-registered plan applies: delete the line-2 `//!` summary of each production source file and its check in `tests/infrastructure/guardrails/structure.rs`, and keep the line-1 DOC anchor.

- 228 production files in `src/` carry the line-2 summary.
- The only other reader is one line of `.agents/skills/chronicler-comment-fixer/SKILL.md`. The audit tree's `CODING_STANDARDS.md` no longer states the rule, and the generators are already deleted.
- The line-1 summaries of the 138 files under `tests/` and the 10 files under `src/test_support/` fed the index in `tests/AGENTS.md`. This test did not vary that index, so it says nothing direct about them. They are checked by `structure.rs` and by `TEST_SUPPORT_SUMMARY_REQUIRED` in `scripts/validate_docs.py`.

## Limits

- Five replicates per cell detect only large effects.
- Both tasks are back-end bug fixes of a few files.
- The issue texts name no file, which favours the index. In logged sessions about half of all file names came from the task or a work record. So this null result is strong.
- One model was tested.

## Applied (2026-12-05, approved by the owner)

Both the production summaries and the test-file summaries are deleted in the agent-text-audit worktree. Nothing is committed.

- The summary line is gone from 226 production files in `src/`, 138 files under `tests/` and 8 files under `src/test_support/`. Files with an anchor keep it on line 1.
- Four files keep their whole module doc, because there the summary is the first line of a longer doc and the next paragraph depends on it: `src/application/connection_test_service.rs`, `src/application/settings_service.rs`, `src/test_support/chat_completions_mock.rs` and `src/test_support/scripted_model.rs`.
- `tests/infrastructure/guardrails/structure.rs` no longer requires a summary. It still requires one DOC anchor on line 1 of each production file, and it still forbids an anchor in a test file and a `//!` header in a unit-test file of `src/`. A second anchor on line 2 is still an error, now with its own test.
- `scripts/validate_docs.py` lost `TEST_SUPPORT_SUMMARY_REQUIRED`. The two anchor rules for test files stay.
- `.agents/skills/chronicler-comment-fixer/SKILL.md` no longer lists module summaries as a kept comment class. The same edit fixed two stale claims in that passage: it named the deleted `generate_guardrails_doc.py`, and it pointed at a `CODING_STANDARDS.md` section that no longer states the anchor rules.
- `python build.py --no-browser` passes: 270 guardrail tests, 1,825 integration tests with 3 skipped, and the Python tests.
