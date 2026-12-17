# Validate the Allowed Modes of a preset and the presets of the mode preset registry

Source: [Decide the product behaviour, and review the dispositions that cost work](../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md), machines D3 (question 9 of ticket 04) and D4 (question 3 of ticket 04), owner, 2026-12-12. Evidence: the D3 and D4 sections and work tickets B and C of [the ticket 04 dispositions](../../_closed/state-machines-next/assets/04-dispositions.md).

## Problem

**D4, Allowed Modes.** A preset can hold an empty `allowed_modes` list: a preset that no Narrator Mode can select. The seed accepts `"allowed_modes": []` (`process_preset_file`, `src/bootstrap/run.rs`), and `PromptPreset::validate` does not check the list. The two form routes read "both boxes clear" in two ways: create reads "both modes", edit reads "no change" (`src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs`).

**D3, mode preset registry.** A bundle of `mode_preset_registry` can name a preset that does not allow the mode of the bundle, or a preset that does not exist:

- `edit_preset` (`src/application/prompt_preset_service.rs`) sets `allowed_modes` with no read of the registry, but `delete_preset` reads it. Activate preset P for Novel, then edit P with only Interactive Fiction checked: the Novel bundle names a preset that does not allow Novel.
- `seed_settings` (`src/bootstrap/load.rs`) checks the Connection slots only, not the preset ids.

Disposition: **explicit in the code** for both.

## Owner decisions (2026-12-12)

- **D4, Q3:** when both Allowed Modes boxes are clear, the Create and the Edit routes both answer a validation error ("choose at least one mode").
- **D3, Q9:** refuse a preset edit that removes a mode that `mode_preset_registry` uses that preset for, as `delete_preset` refuses a delete. Refuse a seed whose `mode_preset_registry` names a missing preset, as the seed refuses a dangling Connection.

## Goal

- **D4.** A checked type `AllowedModes` that holds one or two distinct modes, with `TryFrom<Vec<NarratorMode>>`. The stored JSON stays a list. The seed falls back to both modes with a `tracing::warn!` on `[]`, as it does for a value that is not valid. Both handlers answer the validation error on both-clear. Readers of `allowed_modes` (`allows`, `allows_novel`, `allows_interactive_fiction`, the storage mapper, `builders/presets.rs`) use the type.
- **D3.** `AppSettings::check_preset_slots(&[PromptPreset])` (the same shape as `check_connection_slots`): each bundle names a stored preset, and each preset allows the mode of its bundle. Call it at seed (after `ensure_presets`) and from `PromptPresetService::edit_preset` for the preset it saves. A refusal uses `ApplicationError::validation`, as `delete_preset` does.
- Spec scenarios in `docs/specs/prompt_presets.md`: the both-clear error on Create and on Edit (scenario 21.14 changes), and the refused edit. Check `docs/diataxis/reference/narrative/narrator_mode.md` ("Allowed modes gate selection surfaces only"): it must still read true, or name the new rule.

Read each call site again first: the line numbers in the evidence date from 2026-11-09.

## Done when

1. No code path builds a preset with an empty Allowed Modes list. A seed file with `"allowed_modes": []` loads with both modes and logs a warning.
2. Create and Edit with both boxes clear answer a validation error, and the stored preset does not change.
3. An edit that removes Novel from the preset of the Novel bundle answers 400 with a text that names the mode.
4. A `data/settings.json` whose `mode_preset_registry` names a missing preset stops the boot with a message that names the field and the id.
5. The new spec scenarios have tests. `python build.py clippy`, `python build.py test-pattern` for the new tests, `python build.py validate-docs` and `python build.py browser` (the preset form) pass.

## Comments

- 2026-12-17 (owner, in chat, via [the uncomplect audit](../../wayfinder-maps/uncomplect-audit/map.md)): uncomplect finding U11 (the edit rules in the HTTP handlers) is handed to this issue and to fable-audit ticket 02; the uncomplect map keeps no ticket for it.
