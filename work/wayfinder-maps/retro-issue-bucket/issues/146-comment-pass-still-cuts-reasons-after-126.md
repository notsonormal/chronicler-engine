# The comment pass still cuts reasons after the fix of ticket 126

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Decision 126 (2026-12-05) changed `chronicler-comment-fixer/SKILL.md`: a part-2 deletion quotes the symbol and the words of the reason it carries, or the comment stays. Its record says "Unchecked: no comment pass since". The first pass since then still cut reasons at about the old rate. Does the fix need more, and what?

## Context

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a2474f`. This ticket names decision 126 in Decisions so far and brings new evidence against it.

- **known** The comment pass (implementer, 2026-12-06 00:55) read `.agents/skills/chronicler-comment-fixer/SKILL.md` after `96d5205f`. It deleted 63 comment lines and rewrote 11 in the worktree `spec-test-checks`.
- **known** The coordinator restored one deleted reason (`tests/http/swipe_new.rs`, 11.9: "the redo starts from the state before … that movement"). The standards reviewer found four more: `tests/http/swipe_new.rs` 22.4 (the test must keep the storage instance the app reads), `tests/http/settings.rs` `slot_settings` (each Connection has its own model name), `src/application/prompting/assembler_tests.rs` `unreserved_history_space` (the empty history is why the tolerance applies), `tests/http/prompt_presets.rs` (a panel-wide check could pass on another preset's badge).
- **inferred** 5 of 63 deletions, about 1 in 12, against the "about 1 in 10" recorded for 126. One sample, so the rate is rough.
- **unknown** Whether the pass quoted the reasons as the fixed skill asks. Its report does not show per-deletion quotes.

## Options to decide

- **A.** The fixer's report lists each part-2 deletion with its quote, so the coordinator checks them in one read.
- **B.** The comment pass deletes nothing in part 2; it only marks candidates, and the standards review decides.
- **C.** No change: the standards review catches the cuts, and its cost is small.
