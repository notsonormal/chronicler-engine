# Replace `{{user}}` with the Persona name on player input

Source: owner request on 2026-12-14.

## Problem

Typing `{{user}} does this` as a player leaves raw `{{user}}` in the text-check preview, the Pending row, the saved Message history, and the LLM prompt history. In `/impersonate <direction>`, Rewrite requests, and truncated `<PlayerInput>` blocks, `sanitize_for_prompt` also turns `{{user}}` into `[FILTERED]`.

Prompt-side `TemplateVars::render` exists only for authored templates (presets, World/Room/Character descriptions, Scenarios, Triggers) and Author's Note, not player-entered text.

## Goal

Replace `{{user}}` with the active Game's Persona name immediately at the engine's player-text entry boundaries, while keeping prompt-side `TemplateVars::render` for authored templates and Author's Note, and keeping `sanitize_for_prompt` for all other `{{...}}` placeholders.

## Scope

1. **Domain helper (`src/domain/model/template.rs`):**
   - Add `replace_user_placeholder(text: &str, persona_name: &str) -> String` beside `TemplateVars`.
   - Perform an exact, case-sensitive replacement of `{{user}}` -> `persona_name`, leaving all other `{{...}}` placeholders untouched.
   - If `persona_name.trim().is_empty()`, return `text.to_string()` unchanged so `{{user}}` is never silently erased.
2. **Text check (`src/adapters/driving/http/action/handlers/actions.rs` & `src/application/games/view_query.rs`):**
   - In `action_check_handler`, after trimming `form.command` and checking `!Action::parse(&command).is_engine_command()`, replace `{{user}}` with the active Game's `persona_name` before running `HarperTextChecker::check`, and pass the replaced text into both the preview and `dispatch_action` (returning `persona_name` alongside `game_names` with no extra DB query).
3. **Engine acceptance & edit boundaries (`src/application/generation/gate.rs` & `src/domain/model/generation.rs`):**
   - In `GameWriter::accept` / `plan_and_start`, replace `{{user}}` with `game.persona_name` on player-supplied text in `JobRequest::Action`, `JobRequest::Guide`, `JobRequest::Impersonate(Some(..))`, and `JobRequest::Rewrite { request: Some(..), .. }`, leaving `Options`, `Retry`, `UseDraft`, `Impersonate(None)`, etc. untouched.
   - In `GameWriter::edit` (`POST /history/{id}`), replace `{{user}}` with `game.persona_name` before `tx.set_swipe_text`.
   - Confirm `verify-gate` coverage for any changed listed functions in `gate.rs` against `model/VerifyGate.tla`.
4. **Specs, docs, and tests:**
   - Add spec scenarios in `docs/specs/actions.md`, `docs/specs/story_log.md`, and `docs/specs/rewrite.md` with HTTP E2E tests in `tests/http/`.
   - Update `docs/diataxis/reference/narrative/prompt_system.md` to document `{{user}}` entry replacement alongside `sanitize_for_prompt`.
   - Add unit tests in `src/domain/model/template_tests.rs`.

## Done when

- Typing `{{user}}` in a free Action replaces `{{user}}` with the Persona's name in the text-check preview (without flagging `{{user}}`), the Pending row, the saved Message/Swipe, and the LLM prompt history, while leaving other macros such as `{{persona_background}}` unexpanded.
- Editing a Message with `{{user}}` saves the Swipe text with the Persona's name.
- `/guide {{user}} ...`, `/impersonate {{user}} ...`, and `POST /rewrite` requests with `{{user}}` pass the Persona's name into storage and the LLM prompt while other `{{...}}` macros remain `[FILTERED]` in `<PlayerInput>` and `<Request>`.
- Empty or whitespace-only Persona names leave `{{user}}` untouched.
- `python build.py --no-browser` passes with zero errors and no `verify-gate` warning.
