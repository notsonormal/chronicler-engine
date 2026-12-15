# Name a Mode's starting presets "Mode default", and show the presets the active Game uses

Type: build
Status: resolved
Blocked by: 02

## Question

Can the Prompt Presets tab call a Mode's starting preset its "Novel default" or "Interactive Fiction default", call a built-in preset "Built-in", and mark the presets that the active Game uses?

## Context

The decision and its exact words are in the answer of [Decide what the Prompt Presets tab calls the presets that a Narrator Mode starts with](02-grilling-what-the-presets-tab-calls-a-modes-starting-presets.md). Source finding: the [review report](../assets/review-2026-12-14/report.md), "The Prompt Presets tab says 'Active' for a preset that the Game does not use", and [the tab](../assets/review-2026-12-14/40-presets.png).

- **The card (known).** `PresetCardTemplate` and `mode_slot_actions` in `src/adapters/driving/http/builders/presets.rs` build the badges "Default" and "Active · <Mode>" and the button "Set Active (<Mode>)". The button posts `/prompt-presets/:id/activate?mode=<mode>` (`activate_preset_handler`, `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs`), which calls `AppSettings::set_active_preset` (`src/domain/model/settings.rs`). The route is also listed in `src/adapters/driving/http/builders/router.rs` and `src/adapters/driving/http/utils/answer_words.rs`.
- **The active Game's presets (known).** Each Game holds its own presets in `GameSettings.presets`. The tab's view needs them to place "Used by this Game". Check that the tab reloads when the Game settings change, or when the active Game changes.
- **Code names.** The route, the handler and the function names take the words "mode default" (for example `set_mode_default`). The stored settings keys keep their names, with no migration. The generated `http_routes.md` changes with the route.
- **Specs and tests to change (known, 2026-12-15).** `docs/specs/prompt_presets.md`: the "Default" badge lines near line 42, the "Set Active" line near line 151, and scenarios 21.23, 21.25, 21.26 and 21.27. `docs/specs/browser_prompt_presets.md`: scenario 28.1 checks "Set Active (Novel)". Add a scenario for "Used by this Game": a Game that uses a copy marks the copy, and not the Mode default. Their tests are in `tests/http/` and `tests/browser/`.
- **The glossary.** Add the **Mode default** entry from the answer of ticket 02 to `CONTEXT.md`, in the same commit as the copy.

Done when the tab shows the new words and badges, the specs and tests match, and `python build.py` passes, including `browser`.

## Answer

Resolved on `ui-review-fixes/08-mode-default`.

- **Copy and badges.** Built-in cards carry the badge `"Built-in"` (while built-in preset names remain `"Default"`). Mode default cards carry `"Novel default"` or `"Interactive Fiction default"` with the tooltip `"New Novel Games, and Games switched to Novel, start with this preset."` (and the `"Interactive Fiction"` equivalent), and non-default-slot allowed cards show `"Make Novel default"` / `"Make Interactive Fiction default"`. Cards whose preset the active Game uses carry `"Used by this Game"` (none when no Game is active).
- **Route and symbols.** Renamed `/prompt-presets/:id/activate` to `/prompt-presets/:id/mode-default`, `activate_preset_handler` to `set_mode_default_handler`, `ActivateQuery` to `ModeDefaultQuery`, and `AppSettings::active_preset_id`/`set_active_preset` to `mode_default_preset_id`/`set_mode_default`. Updated `ANSWER_WORDS` (`"was not made Mode default"`) and regenerated `docs/diataxis/reference/frontend/http_routes.md`. Stored database columns and JSON bundle keys keep their names with no migration.
- **Tab reload.** `render_prompt_presets_part` passes `view.active_game` into `render_prompt_presets_panel`. Opening the Prompt Presets tab clears the screen stamp and fetches `/screen`, and Game settings saves and active Game switches bump the engine revision so an open Prompt Presets tab reloads via `/changes` -> `/screen`.
- **Glossary, specs, and tests.** Added **Mode default** (with `_Avoid_: Active preset`) to `CONTEXT.md`. Updated `docs/specs/prompt_presets.md`, `docs/specs/browser_prompt_presets.md`, `docs/specs/changes.md`, `docs/specs/screen.md`, `docs/specs/games.md`, `docs/specs/reset.md`, `docs/diataxis/reference/narrative/prompt_system.md`, and added HTTP Scenario 21.50 and browser Scenario 28.7.
