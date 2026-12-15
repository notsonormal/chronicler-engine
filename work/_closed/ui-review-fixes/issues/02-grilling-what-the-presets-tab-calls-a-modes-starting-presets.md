# Decide what the Prompt Presets tab calls the presets that a Narrator Mode starts with

Type: grilling
Status: resolved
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

## Answer

The owner accepted all five proposals (2026-12-15).

1. **The Mode badge and button.** The badge reads "Novel default" or "Interactive Fiction default". The button reads "Make Novel default" or "Make Interactive Fiction default". The badge's tooltip (`title`) reads "New Novel Games, and Games switched to Novel, start with this preset.", and the same with "Interactive Fiction". Rejected: "New Novel Games" (it leaves out a Mode switch), "Starts Novel Games", and keeping "Active" with a tooltip.
2. **The built-in badge.** "Default" becomes "Built-in". It marks a preset that ships with the engine (`preset.is_default`), which the player can View and Duplicate but not Edit or Delete. The two built-in presets named "Default" keep their names: renaming them changes the preset data, and the owner did not ask for it.
3. **What the active Game uses.** Each card whose preset the active Game uses carries a badge "Used by this Game". With no active Game, no card carries it. Rejected: a "This Game uses:" line per section, and no change.
4. **The glossary.** `CONTEXT.md` gains, under "Shown in the product":

   > **Mode default**:
   > The preset of each kind that a Game takes when it starts in a Narrator Mode, or switches to it. After that, the Game keeps its own presets.
   > _Avoid_: Active preset

   "Built-in" and "Used by this Game" are plain words and get no entry.
5. **One build ticket:** [Name a Mode's starting presets "Mode default", and show the presets the active Game uses](08-build-mode-default-and-used-by-this-game.md). In the code, the route, the handler and the function names take the words "mode default". The stored settings keys (`active_system_prompt_preset_id` and the three like it) keep their names, so the saved settings need no migration (agent's decision: the owner never sees them).

