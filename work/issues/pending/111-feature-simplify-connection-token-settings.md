# Simplify Connection token settings and clean up old defaults

Type: feature
Source: the owner, 2026-12-20, while reviewing `opencode-go-deepseek-v4.1-flash` settings on `main`.

## Problem

A Connection currently exposes three token fields (`Context window`, `History`, and `Max output`) whose interaction is hard to understand from the Settings form. Setting a large `Context window` (such as `1,000,000`) silently interacts with `History` and the default window via `min(...)`. That makes it unclear when a history cut happens and what reasonable defaults are.

In addition, `AppSettings::default()` in `src/domain/model/settings.rs:703-704` still references `"openrouter-euryale"` even though `openrouter-euryale`, `openrouter-hanami`, and `mistral-nemo` were removed from `data/settings.json` (`5ced122e`).

## What already exists (known, `new-worlds/integration@2f6517c9`)

- `LlmConnection` (`src/domain/model/settings.rs:464-466, 573-580`) holds optional `max_context_tokens` and `max_history_tokens` with provider defaults (`LlmBackend::default_max_context_tokens` in `src/domain/model/llm_backend.rs:69-75` returns `32,768` for `OpenRouter` and `OpenCodeGo`, `8,192` for `Ollama`, and `4,096` for `Mock`).
- `TokenBudget::of(&connection)` derives the prompt and history-cut limits from those fields and `max_output_tokens`.
- `data/settings.json` (`5ced122e`) cleared the `1,000,000` limit on `opencode-go-deepseek-v4.1-flash`, added `opencode-go-glm-5.3-flash`, and removed `openrouter-euryale`, `openrouter-hanami`, and `mistral-nemo`.
- `AppSettings::default()` (`src/domain/model/settings.rs:703-704`) still defaults to `"openrouter-euryale"`.

## Questions to settle before building

1. **Token fields in Settings:** Keep all three fields with plain-English help text showing the effective cut threshold, or simplify the form to fewer fields (for example, one context/cut budget plus max output)?
2. **Default context window:** Is `32,768` still the right default history-cut window for cloud providers (`16k–32k` writing budget), or should it be configurable per role or documented directly in the UI?
3. **Fallback cleanup:** Update `AppSettings::default()` in `src/domain/model/settings.rs` to match a current default connection ID instead of `"openrouter-euryale"`.

## Not in scope

- Provider-specific reasoning token caps for `story_memory` (tracked in [new-worlds ticket 42](../../wayfinder-maps/new-worlds/issues/42-build-cap-story-memory-reasoning-tokens.md)).
