# Make one pass of the output cleaner remove every turn marker

Type: task (AFK, decide and do)
Status: resolved
Blocked by: —

## Question

Make `sanitize_llm_output` remove every turn marker in its one pass. Choose the fix, and put it in place.

The cleaner runs once on each model answer (`src/application/llm_recorder.rs:123`). Its four rules run in a fixed order (`src/application/prompting/sanitize.rs:8-30`, known at `8e1f2c77`):

1. remove a `<channel|>` at the start of the text;
2. remove `<thought>…</thought>` blocks;
3. remove `<|channel>thought…<channel|>` blocks;
4. remove `<|turn>model`, `<turn|>` and `<|turn>`.

Rule 1 runs before rule 2. So an answer that starts with a thought block and then a channel marker keeps the marker: `<thought>x</thought><channel|>text` gives `<channel|>text`. That text is stored as the Narration and shown to the player. A second pass would remove the marker, so the cleaner is also not idempotent.

The candidate fixes: run the leading-marker rule after the block rules; or loop the rules until the text does not change; or one regex for all markers. Decide also whether a `<channel|>` in the middle of the text is a marker. Today only the leading one is removed.

How often a model writes this is not known. The markers come from Gemma-style models (inferred from the marker names).

## Context

- Found by the ambition audit of 2026-11-28 as D3b (and D3, "the cleaner is idempotent"). [The audit summary](../../../issues/assets/ambition-audit-2026-11-28/README.md), and `04-invariants/report.md` next to it, rows D3 and D3b. The minimal witness of D3b is `<thought><channel|>`, and the minimal witness of D3 is `<channel|><channel|>`.
- Tests that fail today: `prop_audit_d3_sanitize_leaves_no_marker`, `prop_audit_d3_sanitize_is_idempotent` and `test_audit_d3_the_scout_witness` in `04-invariants/checks.patch` (in `src/application/prompting/invariants_audit_tests.rs`, which the unit-test guardrail does not allow). Place them under "The one rule" of `tests/STRATEGY.md`.
- Two tickets of the fable-audit map touch the same function. Change 4 of [ticket 07](../../fable-audit/issues/07-task-pin-what-the-mutation-run-missed.md) adds a table test for `sanitize_llm_output`. Change 5 of [ticket 06](../../fable-audit/issues/06-task-engine-fixes-second-group.md) looks at the trim of every line. Whichever runs first, write one line in the others.
- The six end conditions of the map Notes apply.

## Answer

**Go port note (2026-12-20):** Closed for Go in [go-port ticket 04](../../go-port/issues/04-build-rework-the-first-slice.md) (S1, Go `main` `fa87eed`): `calls.CleanAnswer` runs to a fixed point so leading/nested turn and channel markers strip cleanly in one pass and remain idempotent, verified by unit and `rapid` property tests. Rust remains untouched until the switch.

Closed on 2026-12-23 (owner): already fixed or settled. The Gemma markers and their cleaner are gone; the cleaner handles only `<br>` tags and spaces. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.
