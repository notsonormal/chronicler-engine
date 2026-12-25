# A five-part issue goes to one implementer, which runs 93 minutes with three compactions

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

When must the coordinator split a ready issue into slices (the slice mode of `/simple-after-plan`) instead of giving it to one implementer?

## Context

Source: `/retro` 2026-11-29, the chief-of-staff session of [issue 45](../../../issues/closed/45-task-apply-the-guardrail-value-audit.md); implementer session `327c0e75-53e0-4b81-b142-455d19d09880`.

- **known** Issue 45 had five parts (delete 9 rules, move 10, delete import ordering, fix form-field safety, speed work) and an outside check across all of them. The coordinator gave all of it to one `strong-implementer`.
- **known** The run took 93.6 minutes and 226 turns, cost $14.07, reached the 200k peak context, and was compacted 3 times. It waited 586 s in total for the build slot.
- **known** The result was good: the full gate passed, and the two code reviews found no missing requirement. The reviews still found 10 smaller faults, fixed by a second implementer in 8 minutes.
- **inferred** Each compaction risks losing the decisions of the brief. Five commits, one per part, would also have given the owner smaller diffs to read.
- `/simple-after-plan` has a slice mode, but nothing says when to use it ("when the plan or the owner asks for it").

## Options to decide

- **A.** A rule in `/simple-after-plan` or the chief-of-staff skill: an issue with more than about three independent parts goes out in slices, one commit each.
- **B.** The plan review (`/improve-ai-plan`) proposes the slices, and the issue lists them.
- **C.** Nothing: one run cost less coordination than five, and the result held.

## Recurrence (2026-12-06, Game management ticket 08, builder `01a24c9a-6267`)

- **known** Ticket 08 "Build the Game settings dialog" went to one `strong-implementer` with six parts: the dialog, the removal of the settings strip and the Rename dialog, the removal of four routes with their specs and tests, the rename of the gate model words through `/verify-gate`, a mutation proof for each group of values, and screenshots.
- **known** The run took 65 minutes and 389 turns, and cost $18.54. Its context was compacted 4 times, each at about 200k tokens (18:31, 18:40, 18:49, 19:09). The tool results held 1.3 million characters.

## Recurrence (2026-12-13, `turn-flow` ticket 06, builder `01a26f7c-6548`)

- **known** Ticket `06` had 7 parts (atomic `save_text`, `PendingRow` + `#pending-row`, single-Job Stop, Action/Impersonate restore, `"Continue"` label, model-only `Retry`, specs + `/verify-gate` pass 1) and went to one `strong-implementer` (`a1`, session `01a26f7c-6548`).
- **known** Across its initial build plus three review/fix turns, `a1` ran 336 assistant turns and 337 tool calls with 3 compactions. The final code and full gate passed cleanly, though splitting into 2–3 slices would have kept diffs smaller and caught the `PendingTurn` naming drift before all 66 hits landed.
- **known** The gate passed. But the document review found 20 problems, among them 9 scenarios whose Then could not fail. The code review found 12 more items.
- **inferred** The mutation proof, the step that guards the test values, ran at 19:11, after the fourth compaction. The builder found its earlier work with `recall`. See 147 (retro ticket 147, closed 2026-12-18).

## Recurrence (2026-12-07, Game management ticket 09, builder `01a24d90-09e8`)

- **known** Ticket 09 went to one `strong-implementer`: the menu, the tab change, the keyboard rules, specs and tests on three tiers, a mutation for each value, and three screenshots. It ran 40 minutes and 191 turns, and was compacted twice (23:00 and 23:10).
- **known** The compaction cut the brief after its first 256 words, so the builder lost the proof steps and the report format. Ticket 150 has the mechanism and the evidence; it closed on 2026-12-15 (map Decisions so far, [`assets/150-compaction-trial/`](../assets/150-compaction-trial/)).

## Recurrence (2026-12-16, Issues 95 + 89 Part 2, builder `82fb41cc-64a7`)

- **known** The coordinator (`8a109155`) sent [issue 95](../../../issues/closed/95-feature-compact-action-bar.md), Part 2 of [issue 89](../../../issues/closed/89-feature-options-button-and-guided-options.md), and a live result prototype (`tmp/prototype-95-result/`) to one implementer (`82fb41cc`).
- **known** The run spanned 532 transcript events (`17:46`–`18:12`), compacted at step 202 (`cache_read_tokens: 509,701`), changed 40 files in `420bd768`, and produced review fixes across 17 files (`5079b9db`). Splitting Issue 95 + Issue 89 Part 2 + prototype (or Issue 95 into slices) was skipped without a rule.


## Recurrence (2026-12-16, `test-suite-lean` ticket 14, builder `f26d96b4-8bbf`)

- **known** The coordinator (`eca986ae`) sent all 8 Decisions of [ticket 14](../../../_closed/test-suite-lean/issues/14-build-prune-and-re-tier-browser-tests.md) across `docs/specs/`, `tests/STRATEGY.md`, `tests/http/`, `tests/browser/stub/`, `tests/test_utils/stub_server/`, and `tests/browser/` to one `strong-implementer` (`f26d96b4`).
- **known** The run spanned 50 minutes (`20:07:30Z`–`20:57:57Z`), 919 transcript events, and 274 planner turns (`439 read_file`, `97 edit_file` with 17 target-not-found retries, `89 run_command`), compacting twice around 512k tokens (step 146: `512,049 -> 21,039`; step 526: `509,181 -> 16,693`).
- **known** Initial commit `c3d0e7a9` changed 49 files (`+2546 / -5488`) with an 8,604-line `tests.patch`; the parallel reviews produced 11 fixes across 13 files (`651bc74d`: duplicate `Rewrite` helpers, deprecated `struct Turn`, 4 repeated `reportAnswer` descriptions, missing `run_without_convergence` convergence switch) plus 45 comment lines cleaned across 12 files (`2987ffc6`).

## Recurrence (2026-12-25, the Rust catch-up of the Go port)

Source: `/retro` 2026-12-25 of [the Rust catch-up](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md), coordinator session `01a299f5-da2b-77a4-aa3b-9ea1088fc873`. All 26 sub-agents together: 4,574 turns, 138 compactions, $175.64 at list price.

- **known** One agent did the whole research of ticket 44: a list of 64 Rust commits, 44 changed scenarios, a trial sync at five commits, and the plan. It ran 1,297 turns with 47 compactions, called `recall` 239 times, and cost $46.68. That is 27 % of the cost of all sub-agents. The coordinator's check then found two facts that the report had missed, and rule R16 of the report was wrong.
- **known** The build work was split before it started, into nine tickets with one review each. Only one of them still grew large: ticket 52 (the Objective check in the Job) took 567 turns and 22 compactions. Only the review of the first slice found blockers.
- **inferred** This supports option B, and extends it to research: split a research ticket when it has more than one kind of result, such as an inventory, a trial and a plan.
