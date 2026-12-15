# Name a Mode's starting presets "Mode default", and show the presets the active Game uses

Type: build
Status: claimed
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
