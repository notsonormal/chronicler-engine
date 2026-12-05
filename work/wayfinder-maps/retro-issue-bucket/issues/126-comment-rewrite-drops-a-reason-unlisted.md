# A comment rewrite drops a reason without listing it

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`chronicler-comment-fixer` lists each deleted comment that states a reason under DELETED REASONS (decision 52). A reason sentence removed inside a rewrite is not listed. Must it be?

## Context

Source: `/retro` 2026-11-22 of [Build the scene entries](../../long-term-memory-and-state/issues/17-build-scene-entries.md), retro session `e91f4262`.

- **known** Comment pass 2 (session `b4a64dd0`) dropped the `lead` sentence of `render_non_blank_layer` inside a rewrite, so it did not appear under DELETED REASONS (`.agents/skills/chronicler-comment-fixer/SKILL.md:144-146`). A second standards review found it, and it was restored.
- **known** The same pass gave a false reason to delete the doc of `Job::run_step` ("`Option<Kind>` carries it"). DELETED REASONS let the coordinator catch it.

## Options to decide

- **A.** One line in the skill: DELETED REASONS also lists each reason sentence that a rewrite removes.

## More evidence (2026-11-23)

Source: `/retro` 2026-11-23 of [Share the retry of the Agent calls and keep the cause of a refused answer](../../long-term-memory-and-state/issues/20-retry-frame-and-refusal-cause.md). Comment pass `5532fe78`, coordinator session `01a205a9`.

- **known** The coordinator's brief asked the pass to "also list any reason sentence removed inside a rewrite". The pass listed seven under a separate heading. So option A works when a brief asks for it.
- **known** A second false "the name carries it" claim. The pass deleted `response.rs:93-95`, "`"length"` is its own failure, because only a larger output budget fixes it", with the reason "fails part 2. The variant name `TokenBudgetSpent` and the `EmptyResponse` field `finish_reason` carry it". Neither name says that only a larger budget fixes it. DELETED REASONS listed it, and the coordinator restored the first sentence (now `response.rs:90`). The first case is `Job::run_step` above.
- **inferred** KEEP part 2 (`chronicler-comment-fixer/SKILL.md:51`) accepts "a symbol name" without saying what it must carry.

## Option added (2026-11-23)

- **B.** A part-2 entry under DELETED REASONS quotes the symbol and the words of the reason that the symbol carries. If the symbol carries only the subject of the comment and not its reason, keep the comment.

## More evidence (2026-11-30, unclebob ticket 22, comment pass `3664fab5`)

- **known** The pass deleted "Only the answers that end normally: a cut-off answer has its own case." above `measured_answers()` in `src/application/agents/memory/agent_tests.rs`. Its DELETED REASONS said "`measured_answers()` does not filter, so the comment is false". But the comment described the data file `measured_answers.json`, which holds only answers that ended normally. The spec review caught the loss, and the coordinator put back a corrected comment above the `include_str!` line.
- **known** The standards review asked for one more deleted reason back: "The create unit serves a new Game, and it raises no Game kind." above `commit_alone` in `tests/storage/changes.rs`.
- **inferred** A new mode: the pass judged a comment false against the code beside it, when the comment was about data. Option B (quote the symbol and the reason for each deletion) would have put the wrong claim in front of the coordinator before the review.

## More evidence (2026-12-02, unclebob ticket 24, comment pass `5e927af6`)

- **known** The pass deleted the first sentence of the `ReservedCut` doc in `src/application/prompting/assembler.rs` ("it only listed the three fields"). The next sentence began "It must come from the same inputs…", so the kept comment opened with an "It" that named nothing. The standards review caught it, and the subject went back.
- **known** It deleted "`entry_tokens` are the sizes of `history` that the cut was made from." on `writer_calls` in `src/domain/model/history_cut.rs`, as "the `debug_assert_eq!` message states the same thing". The line states a rule for the caller. The standards review asked for it back, and it was restored.
- **inferred** A new mode: a deletion inside a multi-sentence comment that leaves the rest unable to stand alone. A check that each kept comment still reads alone after a partial deletion would have caught it.

## More evidence (2026-12-05, long-term-memory ticket 21, comment pass `b447b2e7`)

- **known** The pass deleted the doc of `Job::run_step` again ("Every step goes through here, so a step cannot forget its status name…"), with the reason "body and `Option<Kind>`". It is the same false claim as the first case of this ticket. The standards review asked for it back, and `8cac48ce` restored it.
- **known** Three more deleted reasons came back on the standards review: "The one registry, not a saved record, answers…" above the dock's busy read in `src/adapters/driving/http/app_state.rs` ("`is_busy` carries it"), and two in `assets/styles.css`, the inline error row of the action area ("selector and `height:auto`") and the trailing gaps of the record's disclosures ("`margin-bottom:0` shows it"). The pass listed each deletion with its reason. The coordinator did not catch them before the review.
- **inferred** A property or selector shows what the code does, never why. Option B, applied to CSS, would have kept the two stylesheet comments: the selector carries the subject, not the reason.

## More evidence (2026-12-05, invariant-audit ticket 05, comment pass `01a2483a-4c57`)

- **known** The pass deleted four comments that state an order of steps, each with the reason "the `?` shows it": `GameWriter::stop` ("The read goes before the remove, so a failed read leaves the Job running."), `GameWriter::replace` ("The create runs first, so a failed create leaves the old Game and its holder as they were."), and the two "The pointer moves only after the … landed" comments in `GameCatalogue::create_game` and `GameCatalogue::reset`. The coordinator restored all four (session `01a2483d`).
- **known** `chronicler-comment-fixer/SKILL.md:59` names "an ordering constraint" as a survivor. So decision 96 (a deletion that the KEEP test justifies stands) does not cover these deletions.
- **known** All four functions are hashed by `verify-gate/coverage.toml`, so the deletion and the restore each needed `verify_coverage.py record` (ticket 127).
- **inferred** The `?` shows that an error returns early. It does not show that the order is deliberate, or what a swap would break. This is the same mode as the false "the name carries it" claims above: the code carries the mechanism, not the reason.

## Option added (2026-12-05)

- **C.** The worked-example table of the KEEP test (`SKILL.md:63-78`) holds only deletes. Add one KEEP row: "`// The read goes before the remove, so a failed read leaves the Job running.` above a `?` — keep: the `?` shows the early return, not that the order is a rule."
