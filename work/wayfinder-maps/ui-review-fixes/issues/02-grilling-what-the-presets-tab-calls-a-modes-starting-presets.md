# Decide what the Prompt Presets tab calls the presets that a Narrator Mode starts with

Type: grilling
Status: open
Blocked by: —

## Question

What words does the Prompt Presets tab use for the badge and the button that set the presets a Narrator Mode starts with? Does the tab also show which presets the active Game uses?

Run this with `/grilling` and `/domain-modeling`.

## Context

Source: the [review report](../assets/review-2026-12-14/report.md), finding "The Prompt Presets tab says 'Active' for a preset that the Game does not use".

- **What the badge and button do (known, code verified 2026-12-14).** `activate_preset_handler` (`src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:261`) writes `settings.set_active_preset` (`src/domain/model/settings.rs:577`). That sets the engine-wide preset of each Narrator Mode. The card builds the badge "Active · Novel" and the button "Set Active (Novel)" in `src/adapters/driving/http/builders/presets.rs:187` and `:190`.
- **Where a Game takes its presets (known).** A new Game takes the bundle of its Mode: `GameSettingsDefaults::of_world` calls `registry.bundle_for(mode)` (`src/domain/model/game.rs:157` and `:174`). A change of the Mode in the Game settings dialog applies the presets of that Mode: `ModeDefaultFields::of` (`src/adapters/driving/http/games/forms.rs:97`) serialises them, and `assets/dashboard-game-settings.js` applies them. After that, each Game holds its own presets (`GameSettings.presets`).
- **The word "Default" is taken (known).** The badge "Default" on a card means a built-in preset (`preset.is_default`, `builders/presets.rs:148`).
- **Observed (known).** The Game used the preset "Default (Copy)". The tab still marked "Default" as "Active · Novel", and offered "Set Active (Novel)" on the copy ([the tab](../assets/review-2026-12-14/40-presets.png)).
- **Questions.** The words for the badge and for the button. Whether the tab shows which presets the active Game uses. Whether the `CONTEXT.md` entry **Narrator Mode** or **Game settings** must name the engine-wide presets.
- **Specs.** `docs/specs/prompt_presets.md` (scenario 21.23 and the ones near it: 21.24 to 21.27) and `docs/specs/browser_prompt_presets.md`.

Done when the owner has picked the words, a `CONTEXT.md` entry is decided if a word reaches product copy, and the build ticket is named.
