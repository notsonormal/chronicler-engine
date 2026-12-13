# Clean up Prompt Preset Options API and server-drive JS mode-tagged slots

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Apply the Prompt Preset API cleanups (A2, A3, A4, and the `data-mode-tagged` attribute from B4) from [unit-tests-and-presets-audit.md](../assets/unit-tests-and-presets-audit.md).

## Context

- Options prompts are mode-agnostic, yet `AppSettings::active_preset_id` and `set_active_preset` take a `NarratorMode` that callers fill with a dummy `NarratorMode::Novel` (`prompt_preset_service.rs`, `builders/presets.rs`).
- `set_active_preset` carries an unreachable `None` arm, `settings_defaults.rs` carries a must-stay-in-step dual default fallback, and `allows_novel` / `allows_interactive_fiction` are one-caller wrappers.
- `assets/dashboard-game-settings.js` hard-codes `MODE_PRESET_FIELDS` separately from Rust.

## Scope

1. **A2:** Split Options out of `AppSettings::active_preset_id` and `set_active_preset` so mode-tagged slots take a mode and Options uses its own accessor and setter. Remove the dummy `NarratorMode::Novel` arguments, the misleading doc comment in `builders/presets.rs`, the unreachable `None` branch, and the `?mode=` default fallback for Options in `activate_preset_handler`.
2. **A3:** Collapse the two default-preset fallback paths between `ModePresetRegistry::bundle_for` and `AppSettings::active_preset_id` into one source of truth and remove the sync comment in `settings_defaults.rs`.
3. **A4:** Inline `PromptPreset::allows_novel` and `PromptPreset::allows_interactive_fiction` into `allows(NarratorMode::...)`.
4. **B4 (attribute only):** Render a `data-mode-tagged` attribute on each Mode-tagged `<select>` in `game_settings.rs` and read it in `assets/dashboard-game-settings.js` instead of `MODE_PRESET_FIELDS`. Keep the instant client-side `option.hidden` rule (no server round trip).

## Done when

- No caller passes a dummy `NarratorMode::Novel` for Options.
- `MODE_PRESET_FIELDS` is gone from `assets/dashboard-game-settings.js`.
- `python build.py --no-browser` and the `prompt_presets` / `game_settings` browser tests pass cleanly.

## Answer

Merged into `main` as `89fbb9f7` (16 files, +165 / −113). Added `ModeTaggedPresetType`, split Options out of `active_preset_id` and `set_active_preset`, unified default-preset fallback through `bundle_for`, inlined `allows_novel` and `allows_interactive_fiction`, and replaced `MODE_PRESET_FIELDS` with `data-mode-tagged`.
