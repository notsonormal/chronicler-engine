# The story memory writer fails when the Connection reasons at effort "low"

Source: prompt-evals ticket 08, the three Autoplay runs cut short by a session crash (2026-12-11). Databases `db/eval08_third.db`, `db/eval08_second.db`, `db/eval08_if.db` in the main checkout.

## The defect (known, measured)

Commit `7e3de527` (merged as `cab4ef0d`, 2026-12-11) moved both seeded OpenCode Go DeepSeek Connections in `data/settings.json` from `reasoning_effort` "none" to "low". The story memory writer asks for `MEMORY_WRITER_ANSWER_TOKENS = 2_000` (`src/application/prompting/token_budget.rs:91`, used in `story_memory_call`, `src/application/pipeline/job.rs`). Reasoning counts against that budget.

In the cut-short runs (22, 24 and 25 Cycles of 100):

- Novel third person: 6 of 6 memory calls failed. Novel second person: 3 of 3 failed.
- 7 of the 9 spent all 2,000 tokens on reasoning and wrote nothing (`LlmFailure::TokenBudgetSpent`). The other 2 were cut off inside the answer (`finish_reason: length`).
- Interactive Fiction: 1 of 25 Narrator calls spent all 2,048 tokens on reasoning and wrote nothing.

The check before the merge looked only at Narrator answers (issue 73, reasoning medium, at most 607 reasoning tokens). It never looked at the memory writer.

## Impact (inferred)

Every database created since `cab4ef0d` writes no story memory, so long Games lose what the memory should carry. Older databases keep "none" until someone edits the Connection, so they are not affected. Ticket 08's new Autoplay case sets must wait for the fix, or their story points come from Games without memory.

## Options

- Give reasoning room: measure how many tokens the memory writer and the Narrator use at "low", and raise their budgets to fit.
- The memory writer always sends "none", whatever the Connection says.
- Revert the default to "none". This loses the Quantifier's gain on the Characters present (85.4 % to 99.2 %, prompt-evals `jev-quantifier.md`).

## Done when

- One option is chosen and built, and a test pins it.
- Every call kind that reads the Narration Connection or the Quantifier Connection (Narrator, Quantifier, story memory writer, Trigger narration, Impersonate, Options) is checked at "low". The merge of `7e3de527` checked only the Narrator (retro 2026-12-12).
- A short Autoplay run at "low" shows memory calls that succeed.

## Comments

- **Owner, 2026-12-11.** Fix this after prompt-evals tickets 07 and 08 are done. The fix gives reasoning room (the first option): the owner expects the budget to need at least doubling. Measure the token use at "low" first to set the number.
- **Owner, 2026-12-12.** Keep reasoning effort "low" on the story memory writer (as built), accepting the occasional 1 to 1.5 minute wait instead of a separate reasoning-off setting.

## Answer

Merged on `main` as `3ca2b65d` (code commit `14a7a0ee` on `issue-78-memory-budget`).

- **Sizing rule (known, measured):** Each call kind was measured at reasoning effort `low` with a high response ceiling (`scripts/eval/loop.py tokens` and `scripts/eval/token_use.py`, case sets `eval08-reasoning-low`, `issue78-autoplay-low`, and `issue78-autoplay-low-story`). Each budget is the largest completion measured (reasoning plus answer) plus 25 %, rounded up to a multiple of 1,024:
  - `DEFAULT_MAX_TOKENS` stays `2_048` (Narrator, Impersonate, and Trigger narration; largest completion 876 tokens across 528 answers, all stopping cleanly).
  - `DEFAULT_AGENT_MAX_TOKENS` is `6_144` for Quantifier and Options presets with no response length (`PresetType::default_max_tokens`; largest completion 4,395 tokens, 4,270 of them reasoning).
  - `MEMORY_WRITER_MAX_TOKENS` is `15_360` for the story memory writer (largest completion 11,759 tokens, 10,736 of them reasoning), clamped to the free space of the Connection's context window via `TokenBudget::response_tokens`.
- **Verification (known):**
  - A fresh 60-Cycle Autoplay run at `low` completed two story memory writer calls cleanly (9,961 and 5,924 completion tokens).
  - Spec scenarios `21.48` (`docs/specs/prompt_presets.md`) and `46.27` (`docs/specs/story_memory.md`) pin the Quantifier preset-type default and the writer's response length through the real pipeline, with red-before-fix proofs.
  - Full gate `python build.py` passed 19/19 on top of `f39730ef` (`1,063` Python tests, `269` guardrail tests, `965` integration tests with 3 skipped, `49` browser tests).
- **Known limits:**
  - The Options and story memory writer measurements came from Novel third-person Games; Interactive Fiction and Novel second person were covered on Narrator, Quantifier, and Impersonate calls.
  - A hand-edited Connection with a small `max_tokens` ceiling or a small context window still caps the story memory writer silently without a warning banner, as today.
