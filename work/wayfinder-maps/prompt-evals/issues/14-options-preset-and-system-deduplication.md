# Fix Options presets and settle system-preset duplication

Type: task
Status: claimed
Blocked by: —

## Question

How should the shipped Options presets be fixed and evaluated for Novel and Interactive Fiction Modes, and should `system/default.json` and `system/if_default.json` be deduplicated?

## Settled decisions (owner, 2026-12-14)

- **System-preset deduplication closed as intentional standalone presets.** `data/prompt_presets/system/default.json` (59 lines) and `data/prompt_presets/system/if_default.json` (60 lines) stay two independent, player-editable JSON files with no runtime split and no drift-guard test. They are alike today because they happen to share phrasing, and future edits may diverge freely.
- **Mode-split Options presets.** Split built-in Options defaults by Mode:
  - `options_default` (`data/prompt_presets/options/default.json`, Novel-only): single-sentence in-voice story beats matching `{{narrative_perspective}}` and `{{narrative_tense}}` (Fallout 1 / Disco Elysium style) so clicking an Option drops clean prose straight into the story log without wrong-person drift.
  - `options_if_default` (`data/prompt_presets/options/if_default.json`, Interactive Fiction-only): short scannable Actions (Fallout 3 / CYOA style) that the Interactive Fiction Narrator expands into prose.
  - `options_roadway_domains` (`data/prompt_presets/options/roadway_domains.json`, both Modes): owned here (handed off from [fable-audit ticket 05](../../fable-audit/issues/05-task-text.md)); clean up its SillyTavern dialogue relics, fantasy examples, and perspective/tense guidance.
- **Mode-tagged Options slot.** Wire `options_prompt_preset_id` into `ModePresetBundle` and mode-tag the Options dropdown in Game Settings to match how [ticket 10](10-write-each-preset-from-the-results.md) handled `impersonate_if_default`.
- **Eval approach ("Read before you score", shared harness + blind reading).**
  1. **Stage 1 (Capture & read):** Capture ~10-Cycle `options_always_on: true` packs for Novel third person, Novel second person, and Interactive Fiction on `deepseek-v4.1-flash`, inspect real before-outputs with the owner, and confirm tone/style before drafting final wording.
  2. **Stage 2 (Shared harness + rewrite):** Extend `scripts/eval/case_builders.py` (`from-pack`) and `scripts/eval/scoring.py` (`CHECKER_KINDS`, `SCORING_OF_KIND`) for `options`, add deterministic script checkers (matching `parse_options` exact-count and format rules), rewrite the Options presets, and compare before vs after via `loop.py` plus one blind `judge-sonnet` pass for semantic quality (no calibrated cheap LLM judges).
  3. **Stage 3 (Engine wiring & migration):** Update `FALLBACK_SYSTEM_PROMPT` and align `build_user_prompt` in `src/application/agents/options/prompt.rs`, wire `ModePresetBundle` + Game Settings mode-tagging, add migration v43 (refreshing `options_default`, adding `options_if_default`, switching unmodified IF Games, preserving player-set `option_count` and parameters), record sentence reasons in [preset-rewrite.md](../assets/preset-rewrite.md), and pass the full gate.
- **Deferred out of scope.** An Options button in the action bar and guided `/options <direction>` are filed separately as [issue 89](../../../issues/pending/89-feature-options-button-and-guided-options.md).

## Done when

- Real before-outputs across Novel third person, Novel second person, and Interactive Fiction are captured and inspected.
- `scripts/eval/` supports `options` case sets and deterministic format/count script checkers, and before-vs-after trials plus a blind `judge-sonnet` reading verify `options_default`, `options_if_default`, and `options_roadway_domains`.
- `options_default` (Novel) and `options_if_default` (Interactive Fiction) are mode-tagged in `ModePresetBundle` and Game Settings, `FALLBACK_SYSTEM_PROMPT` and `build_user_prompt` are aligned, migration v43 updates existing databases cleanly, [preset-rewrite.md](../assets/preset-rewrite.md) records every sentence's reason, and the full gate passes (with owner approval before merging to `main`).
