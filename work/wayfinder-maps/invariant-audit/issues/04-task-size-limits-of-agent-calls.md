# Decide and set the size limits of the Agent calls

Type: task (AFK, decide and do)
Status: open
Blocked by: —

## Question

Give the verdict for each of these three findings under the enforcement order of the map Notes, and put each verdict in place.

- **Agent prompts with no size limit (llm-05).** Only the narrator has a `TokenBudget`. The Quantifier and Options prompts hold four uncut Messages and every Character and Room id of the World. When the prompt overflows the context window, the Quantifier falls back and the scene silently freezes.
- **The token estimate (llm-06).** The estimate is a fixed 4 characters per token. Non-Latin text then overruns the window. When a Connection has no `max_context_tokens`, the provider default is used, and nothing ties it to the model.
- **A `max_tokens` of 0 (llm-10).** The narrator clamps with `.max(1)`. The Quantifier and Options calls send a preset value of 0 unchanged.

The candidate fixes, from the report: a `TokenBudget` and the narrator's `HistoryCut` for the Agent calls; an estimate corrected from the `usage.prompt_tokens` that the provider reports; one place that keeps `max_tokens ≥ 1` (refuse 0 when a preset is saved, a `NonZeroU32`, or one clamp that every call uses).

## Context

- Findings in full: llm-05, llm-06, llm-10 in [the llm report](../assets/llm.md). The coordinator did not read these in the code.
- Do not decide again what other maps own. [Decide the parameters of each call](../../../_closed/prompt-flexibility/issues/07-call-parameters.md) put `max_tokens` on each preset. [Long-term memory and state](../../../_closed/long-term-memory-and-state/map.md) decides the size and the point of the history cut.
- An "accept" verdict (likely for llm-06, because the count is an estimate) stops the task and asks the owner (map Notes, decide-and-do rule).
- The six end conditions of the map Notes apply.

## Answer

## Comments

- 2026-11-29 (owner, through the ambition audit): **the engine refuses a typed Player Input above about 16,000 characters.** The refusal comes at the form, with a clear message. The limit is 4,000 tokens at the estimate of 4 characters per token, the same as the call limit of the story memory writer (`MEMORY_WRITER_CALL_TOKENS`, `src/application/prompting/token_budget.rs:95`).
  - Why: no maximum exists today (known). The only `maxlength` of the dashboard is the Game name (120). No Rust code checks the length of an Input. A Narration is bounded by the answer limit of its preset, so only typed text can grow without a bound. A long Input breaks two rules: the narrator prompt passes its limit (about 120,000 characters at the default window, [issue 06](../../../issues/closed/06-bug-overflow-guard-asks-for-a-one-token-answer.md)), and one Message passes the writer call limit ([ticket 19](19-task-one-long-message-passes-the-writer-call-limit.md), which waits for this limit).
  - The change shows the player a new refusal, so it needs a spec scenario in `docs/specs/actions.md`.
  - Not decided: an edit of a Message is typed text too (`GameWriter::edit`), and it can make the same long Message. Ask the owner before the limit goes on the edit form.
  - The limit does not replace the fix of issue 06. A small window still overflows with a short Input.
- 2026-11-29 (ambition audit, D2): **llm-10 has a counterexample from Kani.** `.max(1)` at `token_budget.rs:85` asks for one answer token when the prompt fills the free room exactly. With a preset `max_tokens` of 0, a window of 4096 gives a call of 4097 tokens, and a window of 768 gives 769. The HTTP preset form cannot set 0, so the path needs a preset seed file or a database edit. Tests that fail today: `test_audit2_d2_a_preset_max_tokens_of_zero_passes_the_window_by_one` and `test_audit2_d2_a_small_window_passes_by_one` in `04-invariants/checks2.patch` of [the audit](../../../issues/assets/ambition-audit-2026-11-28/README.md). Random search did not find this, because random values never fill the room exactly. The audit's fix: return `ContextOverflow` when the free room is 0.
- 2026-12-15 (owner decision, merged from [issue 06](../../../issues/closed/06-bug-overflow-guard-asks-for-a-one-token-answer.md), which is now closed): **a narrator prompt that still overflows after the cut must fail with `ContextOverflow`, not ask for a 1-token answer.**
  - The defect (known, refreshed at `cb364e75`). `LayerRenderer::reserve_cut` and `cut_with_reserve` (`src/application/prompting/assembler.rs`) cut the history with `cut.drop_until_fits`. The old one-shot `drop_to_free` is gone. A fixed part that is too big alone, such as a very long Input, still passes the cut.
  - `TokenBudget::response_tokens` (`src/application/prompting/token_budget.rs:60-90`) clamps with `.max(1)` (`:85`). It returns `ContextOverflow` only when the system prompt alone does not fit (`:67-72`). So the call goes out with an overflowing prompt and `max_tokens = 1`.
  - Impact (inferred). The provider refuses the call or answers with one token. The player sees a narrator failure that does not name the cause.
  - The 16,000-character Input limit above closes the long-Input path at the default window. It does not close this one, because a small window still overflows.
  - Done when: a prompt that does not fit after the cut fails with `ContextOverflow` (or a new failure kind that names the cause) before the model call. A test with a fixed part larger than the input limit gets that failure, and the LLM fake gets no call. The tests of [`probe_06_overflow_guard.rs`](../../../issues/assets/agent-text-audit-2026-12-04/probe_06_overflow_guard.rs) pass as a module of `tests/http/`. The test of [`token_budget_one_token_over.rs`](../../../issues/assets/agent-text-audit-2026-12-04/token_budget_one_token_over.rs) passes in `token_budget_tests.rs`. It covers a prompt one token over the input limit that still leaves room for a shorter answer. A fix that fails only when no answer room is left misses this case.
  - The audit tests D1, D1b and D2 (in the comment of 2026-11-29 above) name `plan_cut`. That function is now `reserve_cut`.
