# Simplify TextCheck wrapper and auto-ignore World names

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Keep `harper-core` for the active pre-send spell and grammar popup (needed for dyslexia), and cut its unneeded wrapper and duplicate toggle. Auto-ignore the active Game's World, Room, Character, and Persona names.

## Context

- `harper-core` stays because passive browser underlines do not replace an active pre-send correction popup.
- Today `TextChecker` (`src/application/ports/text_checker.rs`) has only one implementation (`HarperTextChecker`), with zero test fakes anywhere in `src/` or `tests/`.
- `TextCheckService` (`src/application/text_check_service.rs`, 27 lines) is a pass-through over `Arc<dyn TextChecker>`.
- `TextCheckSettings` carries both `mode` (`Disabled`, `Spell`, `Grammar`, `SpellGrammar`) and a separate `enable_auto_check` boolean, plus `effective_enable_auto_check` and `normalised_auto_check` to keep them in sync.
- Fiction proper nouns (Character names, Room names, Persona name, World name) are not ignored automatically, so Harper flags them unless added to `ignored_words` by hand.

## Scope

1. Remove the `TextChecker` trait and `TextCheckService` pass-through wrapper. Hold `Arc<HarperTextChecker>` (or `HarperTextChecker`) directly on `AppState` and call it from `action_check_handler`. Update `arch-lint.toml` to drop the obsolete `TextChecker` port rule (`driven-text-check` scope entries).
2. Remove `enable_auto_check` from `TextCheckSettings`, `data/settings.json`, `data/schemas/settings.schema.json`, the Settings UI form (`src/adapters/driving/http/settings/`), and `docs/specs/settings.md`. Checking runs whenever `mode` is not `Disabled`.
3. In `action_check_handler`, combine `settings.text_check.ignored_words` with the words from the active Game's World name, Persona name, Character names, and Room names before calling `HarperTextChecker`. Avoid mutating the stored `ignored_words` list, and cache or build the merged dictionary cleanly so repeated checks stay fast.
4. Update affected tests (`settings_tests.rs`, `tests/http/settings.rs`, `tests/http/actions.rs`, `tests/http/changes.rs`, `tests/http/answer_words.rs`, `tests/http/requires_migration/text_check.rs`, `tests/browser/dashboard.rs`, and `tests/infrastructure/guardrails/layers.rs` if it uses `enable_auto_check` as an example) and `docs/diataxis/reference/architecture_system.md`.

## Done when

- The active pre-send Text Check popup still triggers when `mode` is `Spell`, `Grammar`, or `SpellGrammar`, and skips when `mode` is `Disabled`.
- `TextChecker` trait, `TextCheckService`, and `enable_auto_check` are gone.
- Typing a Character, Room, or Persona name from the active Game does not trigger a false spelling popup.
- `python build.py --no-browser` and `python build.py browser` pass cleanly.

## Answer

Resolved 2026-12-13 in `1da60a6f`. Removed `TextChecker`, `TextCheckService`, and `enable_auto_check`, and added `GameViewQuery::game_names` so active Game names and possessives are ignored without mutating `ignored_words`. Full `python build.py` passed.
