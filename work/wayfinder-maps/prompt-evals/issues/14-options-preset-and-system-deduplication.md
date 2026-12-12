# Fix Options presets and deduplicate system presets

Type: task (AFK)
Status: open
Blocked by: —

## Question

How should the shipped Options presets be fixed and tested, and should `system/default.json` and `system/if_default.json` stop duplicating 52 of 56 lines?

## Context

- `data/prompt_presets/options/default.json` is outside [ticket 10](10-write-each-preset-from-the-results.md)'s rewrite list, which only covers system, Impersonate, and Quantifier presets.
- `options/default.json` contradicts itself. It asks for `{{option_count}}` suggestions while hardcoding a numbered five-item behavior list (`1.` through `5.`).
- It also asks for suggestions `"on {{user}} perspective"`, which reads oddly in third-person Games (noted in `map.md` under `Not yet specified`, from issue 65).
- `data/prompt_presets/system/default.json` (6,639 chars) and `data/prompt_presets/system/if_default.json` (6,777 chars) share 52 of 56 identical lines. Only the mode and parser framing lines differ.

## Scope

1. Fix `data/prompt_presets/options/default.json` (and review `data/prompt_presets/options/roadway_domains.json`) so the prompt matches `{{option_count}}` cleanly and uses consistent perspective phrasing across modes.
2. Check how `options/default.json` performs across Novel (third and second person) and Interactive Fiction cases through `scripts/eval/`.
3. Decide how to remove the 52-line duplication between `system/default.json` and `system/if_default.json`. Compare keeping one shared core plus mode framing in code versus keeping separate editable presets after [ticket 10](10-write-each-preset-from-the-results.md) rewrites them.
4. Record the deduplication choice before changing stored preset structure or migrations.

## Done when

- `options/default.json` has no `{{option_count}}` versus five-item mismatch and reads cleanly in second and third person.
- A clear decision (and follow-up implementation if it touches engine assembly) settles how `system/default.json` and `system/if_default.json` avoid copy-paste drift.
