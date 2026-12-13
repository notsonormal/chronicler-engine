# Fix keyless first-run UX, README defaults, and Test Realm seed

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

How do we make a fresh install without an API key fail clearly? It should guide a first-time user instead of showing internal errors and test data.

## Context

Observed in a clean keyless run outside the repo (December 2026, see [2026-12-audit.md](../assets/2026-12-audit.md)):

- Submitting an action with no API key shows the generic banner `"The engine failed with an internal error."`. The real message (`OpenCode Go connection 'opencode-go-deepseek-v4.1-flash' has no API key`) is hidden inside a collapsed Details disclosure.
- The Settings tab shows `"No calls yet"` for Narrator and Quantifier without warning that the selected Connection has no API key. The active Connection sits sixth in an eight-connection list.
- `README.md` names zero API-key environment variables and states that defaults are OpenRouter and Ollama, while `data/settings.json` points both Narrator and Quantifier at `opencode-go-deepseek-v4.1-flash`.
- Every fresh database seeds `"Test Realm (0 games) — A small testing kingdom for UI tests"` into the Worlds tab.

## Scope

1. Surface missing-API-key configuration errors directly in the player-facing error banner instead of hiding them under `"The engine failed with an internal error."`.
2. Show a clear warning on the Settings tab when the active Narration or Quantifier Connection has no configured API key (and make it obvious which Connection is active).
3. Update `README.md` (and `PRODUCT.md`'s stale Evidence line if still outdated) so the documented API-key environment variables and default provider match `data/settings.json`.
4. Stop seeding `Test Realm` (`data/worlds/test/`) into normal user runs, keeping it available only to test fixtures or explicit test flags.
5. Update any affected specs in `docs/specs/` and tests in `tests/http/` or `tests/browser/`.

## Done when

- Running the binary from a clean directory with no `.env` or API keys shows an actionable missing-key message on Send. Settings also warns clearly.
- `README.md` accurately lists the API-key environment variables and matches `data/settings.json`.
- A fresh normal run does not show `Test Realm` on the Worlds tab.
- `python build.py --no-browser` and `python build.py browser` pass cleanly.

## Answer

Resolved 2026-12-13 in `f81d8980`. Added `EngineError::MissingApiKey` for actionable Send banners, Settings warnings and badges for keyless active slots, updated `README.md` and `PRODUCT.md`, and moved Test Realm to `tests/data/` behind `--seed-dir`. Full `python build.py` passed.
