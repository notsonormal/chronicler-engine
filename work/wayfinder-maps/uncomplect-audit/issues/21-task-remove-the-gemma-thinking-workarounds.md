# Remove the Gemma thinking workarounds and the shipped Gemma Connections

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Remove the handling of the model's inline thinking, which only the Gemma 4 models on Ollama needed, together with the shipped Gemma Connections.

## Context

- **Owner decision, 2026-12-18 (chat).** The thinking handling solves a case nobody sees now. The owner used Gemma 4 when he added it and no longer does. He does not aim to support every model and local model, and does not want handling built for cases that have not been tested. When a thinking model returns, its handling is added against real answers.
- **known** No saved database holds a model call whose raw answer has `<thought>` or `<|channel>` markers. The Narrator and the Quantifier run on DeepSeek through OpenCodeGo by default. No Ollama server runs on `minipc`.
- **known** [Ticket 16](16-task-model-workarounds-behind-one-connection-seam.md) put the handling in `ModelWorkarounds` (`src/adapters/driven/llm/model_workarounds.rs`).
- [Ticket 20](20-task-name-a-budget-spent-on-reasoning.md) was cut back to the wording of the line for the same reason; its wider build (inline-thinking detection) is on branch `uncomplect-audit/20-budget-spent-line-wide`, not merged.

## Remove

- From `ModelWorkarounds`: the removal of thought blocks (`<thought>…</thought>`), channel thought blocks (`<|channel>thought…<channel|>`), the leading `<channel|>` and the turn markers; and the Ollama + gemma-4 thinking-channel close in `shape_prompt`.
- The two shipped Gemma Connections in `data/settings.json` (`ollama-gemma-4-26B`, `ollama-gemma-4-e2b`), the Gemma Connection in the fallback `AppSettings` default (`src/domain/model/settings.rs`), and any schema or doc that names them. An Ollama Connection can still be added by hand; Ollama stays a provider.
- Scenario 25 of `docs/specs/story_log.md` ("A shown Narration carries none of the model's thought blocks, channel markers or turn markers") and its test in `tests/http/story_text.rs` (owner approved, 2026-12-18), and the tests that pin the removed handling.
- The marker guardrail (`tests/infrastructure/guardrails/model_markers.rs`) if nothing it names remains; otherwise narrow it.
- The copy of the cleaning in `scripts/eval/quantifier.py`, if it exists only to replay that handling; keep the replay of the issue 73 answers working.

## Keep

- The `<br>` removal ([issue 21](../../../issues/closed/21-narration-line-break-tags.md), a case the owner hit) and the single-user-message merge.
- The `ModelWorkarounds` seam and `ProviderWithWorkarounds`.
- The spent-budget line for an answer that arrives empty because reasoning in its own field used the budget (`transport/utils/response.rs`).

## Stop and ask before

- removing anything not listed above, or a change the player sees for a Connection other than the Gemma ones;
- a stored-data change. A Game that names a removed Connection must still load; say what it does.

## Answer

Resolved on 2026-12-18, merged into main as `9ad8dbc8` (owner approved in chat); the full gate passed.

- **Removed:** the thought-block, channel-thought, leading `<channel|>` and turn-marker stripping from `ModelWorkarounds::clean_answer`; the Ollama + gemma-4 channel close from `shape_prompt`; `ollama-gemma-4-26B` and `ollama-gemma-4-e2b` from `data/settings.json`; the Gemma Connection from `AppSettings::default()`; Scenario 25 of `docs/specs/story_log.md` and its test; the marker guardrail (`model_markers.rs`), since nothing it named remains (the `deny-scope-dep` application → driven-llm stays); the marker regexes in `scripts/eval/quantifier.py` (fixture row 135, synthetic, now tests the leading-space trim).
- **Kept:** `<br>` removal, the leading-space trim per line (Scenario 26), the single-user-message merge, the seam, the wire-empty `TokenBudgetSpent` path.
- **Stored data:** no change. A Game stores no Connection id. `seed_settings` writes with `INSERT OR IGNORE`, so an existing database keeps its own Connection list, Gemma entries included; those just get no thinking cleaning now. A fresh database seeds without them.
- **Proof:** a removal has no failing-first test. `rg -i "gemma|<\|channel|<channel\||<turn\|"` over `src scripts tests docs/specs docs/diataxis data` finds nothing.
- **Slice review (2026-12-18, after the merge):** five stale texts fixed in `f7c84370`: `README.md` still named the seeded Ollama Connections, `narration_system.md` still named the deleted guardrail and "chat-template markers", and two comments (`llm_recorder.rs`, `fixtures.rs`) still said "markers". A tier-1 test now pins the leading-space trim (it failed with the trim removed). The gap at Scenario 25 of `docs/specs/story_log.md` stays; no rule forbids it. Full gate passed.
