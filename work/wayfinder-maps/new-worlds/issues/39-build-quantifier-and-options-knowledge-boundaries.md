# Build: Quantifier and Options/Impersonate knowledge boundaries

Type: build (AFK)
Status: resolved
Blocked by: [37](37-task-the-playtest-round-of-the-new-design.md)

## Question

Stop the Quantifier from guessing Character IDs for unnamed strangers. Replace the growing tag list in the Options and Impersonate presets with a shorter, tag-agnostic knowledge boundary, while keeping full prompt context. This fixes Faults 5 and 6 of [the Ticket 37 playtest report](../assets/new-design-playtest-report.md).

## Context

- **Evidence — Quantifier mislabeling (known, from Ticket 37 and `src/application/agents/quantifier/prompt.rs:37-43`).** `<AvailableCharacterIds>` gives the Quantifier only bare IDs and names (`<Character id="saffy" name="Saffy"/>`) with zero appearance or description text for Characters not already in `<PreviousCharactersPresent>`. When mall prose described unnamed women before their names were spoken, the Quantifier guessed `katryn`, `saffy`, and `josie` (`Achiever #6`–`#12`, `Explorer #6`–`#17`, `Socialiser #8`–`#14`, `Killer #10`–`#12`). Tagging unnamed Cassie as `saffy` at `Explorer #6` loaded Saffy's full card into the story and raised `saffy` to `1`, silently disabling `saffy_in_the_side_room` (`saffy == 0`) at `#75`.
- **Evidence — Options and Impersonate leaks (known, from Ticket 37 and owner play).** In Socialiser (50 Cycles, Options on), PK-power leaks dropped to `0 / 147`, proving framing works. Remaining leaks were unintroduced place and Character names in Cycles 2 and 8–14 (`Heavenly 21`, `the dingy bar`, `the grey office building`, `Samson`) pulled from `<GameState>` exits, Room descriptions, `<LoadedLore>`, and `<Nudge>`, plus Options suggesting Monika's house before Laurie mentioned her.
- **Hard constraint — keep full context and keep Options as a canary (owner, 2026-12-20 and 2026-12-21, Decision 53).** Never hide or strip World, Character, Lore, Room, Objective, or Nudge context from any prompt, including Options. Every Options and Impersonate leak so far came from how data is framed, not from having context. Because Options output three short lines, they expose framing problems much faster than long Narration prose.
- **Bitter-Lesson constraint (owner, 2026-12-21).** Do not add laundry lists of XML tags or story-specific banned examples to presets. Replace the existing tag-list paragraph with a shorter, tag-agnostic general principle, and leave World-specific data leaks (`Samson` in `map.json`, Monika's house timing) to [Ticket 40](40-build-simplify-the-pk-girl-flow.md).
- **The branch.** Build on a branch from `new-worlds/integration`, and merge back into it.

## What already exists (known, `new-worlds/integration` at `c6983e3f`)

- **Quantifier preset:** `data/prompt_presets/quantifier/default.json` currently asks for Characters who would logically be in the room using exact IDs from `<AvailableCharacterIds>`. It has no rule against guessing unnamed strangers.
- **Quantifier prompt builder:** `src/application/agents/quantifier/prompt.rs` renders `<AvailableCharacterIds>` and `<AvailableRooms>` in the system prompt, and `<PreviousCharactersPresent>` plus recent history in the user prompt.
- **Options presets:** `data/prompt_presets/options/if_default.json` and `data/prompt_presets/options/default.json` each hold a 67-word paragraph that lists specific XML tags (`<WorldLore>`, `<LoadedLore>`, `<GameState>`, `<Objective>`) as narrator reference material. Because it enumerates tags, newer blocks like `<Nudge>` and `<ObjectiveStarted>` fall outside the list.
- **Impersonate presets:** `data/prompt_presets/impersonate/if_default.json` and `data/prompt_presets/impersonate/default.json` carry the same 67-word tag-list paragraph.
- **Options fallback prompt:** `OPTIONS_FALLBACK_SYSTEM_PROMPT` (`src/application/prompting/assembler.rs:80-89`) mirrors the same tag-list sentence when no Options preset is supplied.
- **Preset validation & tests:** `python scripts/validate_data.py`, `src/application/agents/quantifier/prompt_tests.rs`, `src/application/prompting/assembler_tests.rs`, and `src/domain/model/prompt_preset.rs` seed/preset tests.

## The build

1. **Quantifier rule against guessing unnamed strangers (`data/prompt_presets/quantifier/default.json`).**
   - Add one clear contract rule: include a Character ID from `<AvailableCharacterIds>` only when the Character is already in `<PreviousCharactersPresent>` and remains in the scene, or the prose explicitly names them (or uses an unambiguous title matching them).
   - Never guess a Character ID for an unnamed stranger or minor figure. Omit unnamed strangers from `characters_present` until the prose names them.
   - Add one concise negative example showing an unnamed woman described in `<LatestMessage>` returning `"characters_present": []`.
2. **Replace the Options and Impersonate tag list with a shorter general boundary.**
   - Update `data/prompt_presets/options/if_default.json`, `data/prompt_presets/options/default.json`, `data/prompt_presets/impersonate/if_default.json`, and `data/prompt_presets/impersonate/default.json`.
   - Replace the existing 67-word `<WorldLore>`/`<LoadedLore>`/`<GameState>`/`<Objective>` paragraph with this shorter, tag-agnostic principle (exact phrasing may tighten further without adding examples or tag names):
     > Everything outside the story prose, `{{user}}`'s Persona card, and established relationships with `{{user}}` is narrator reference only — including lore, map data, Character cards, Objectives, and nudges. Write only from what `{{user}}` has directly seen, heard, or already knows in the story: refer to unintroduced people and unseen places only by what the prose shows, never by reference names or unrevealed facts.
   - Do not add World-specific examples, extra bullet lists, or XML tag enumerations. Keep the rest of each preset intact.
3. **Sync fallback & tests.** Align `OPTIONS_FALLBACK_SYSTEM_PROMPT` (`src/application/prompting/assembler.rs:80-89`) with the same shorter boundary sentence. Update any prompt-preset tests or doc references that assert preset text. Confirm no Rust prompt-hiding code was added and that Options still receive `<Objective>` and `<Nudge>` unchanged.

## Checks

- `python scripts/validate_data.py` and `python build.py --no-browser` pass.
- Verify the knowledge-boundary paragraph in all four presets is no longer than the previous 67-word version and enumerates zero XML tags.
- **Outside check — Quantifier repeatability (paid model, under `$0.03`, inferred):** Run the updated Quantifier prompt 10 times against the stored `Explorer #6` mall Narration in `~/.local/share/chronicler-evidence/new-worlds/design-round-1/` (where three unnamed women appear before names are spoken) on `opencode-go-deepseek-v4.1-flash`. Report the `characters_present` array of all 10 calls. Target is `0 / 10` false guesses before names appear. Run a second check on a Narration from that same pack that names Laurie and Cassie and confirm `["cassie", "laurie"]` returns reliably (`>= 9 / 10`).
- **Outside check — Options & Impersonate framing probe (paid model, under `$0.04`, inferred):** Replay the stored Socialiser Cycles 2 and 8–14 from `~/.local/share/chronicler-evidence/new-worlds/design-round-1/` (plus one Impersonate call before names are spoken) on `opencode-go-deepseek-v4.1-flash` with the updated presets. Record the leak rate before and after, noting any leaks that trace to World data rather than prompt framing so [Ticket 40](40-build-simplify-the-pk-girl-flow.md) and [Ticket 41](41-task-targeted-verification-across-chapters-1-to-7.md) verify the combined fix.

## Not in scope

- Passing Character appearance summaries into `<AvailableCharacterIds>` (revisit only if the outside check shows missed introductions after names appear).
- Stripping or hiding `<Objective>`, `<Nudge>`, or any other context block from Options or any other prompt (out of scope per Decision 53 and the owner's 2026-12-21 call).
- Adding World-specific negative examples or XML tag checklists to default presets.
- `data/prompt_presets/options/roadway_domains.json` (a specialized preset outside the default Novel/IF pair).
- Editing *The PK Girl* World files ([Ticket 40](40-build-simplify-the-pk-girl-flow.md)).

## Failure modes

- **Over-cautious Quantifier missing named Characters.** If the negative rule is phrased too harshly, the Quantifier could fail to add `laurie` or `cassie` after they introduce themselves. The two-part outside check tests both unnamed strangers (must stay empty) and named introductions (must add them).
- **Expecting wording alone to cure World-data leaks.** A small flash model can still slip when a Room description names an unintroduced Character (`Samson` in `map.json`) or when an Objective pushes a place before a companion suggests it. This ticket cleans the general boundary. [Ticket 40](40-build-simplify-the-pk-girl-flow.md) fixes the World-data causes.

## Answer

Merged to `new-worlds/integration` as `3590c543` (commit `df56a98f`, plus eval parity pin `77ccd38a` on `test_eval_preset_versions.py`, verified with `python build.py --no-browser`).

- **Quantifier rule:** `data/prompt_presets/quantifier/default.json` now includes a Character ID only if already in `<PreviousCharactersPresent>` or explicitly named in `<LatestMessage>`, with one negative example for unnamed strangers.
- **Options & Impersonate boundary:** Replaced the 67-word XML tag list in all four default Options/Impersonate presets and `OPTIONS_FALLBACK_SYSTEM_PROMPT` (`src/application/prompting/assembler.rs`) with a 62-word tag-agnostic paragraph (`0` XML tags). Options keep `<Objective>` and `<Nudge>` unchanged (zero prompt-hiding code).
- **Outside checks (`deepseek-v4.1-flash`, `design-round-1` replays, `$0.037` total):**
  - **Quantifier repeatability (`max_tokens=2048`):** `0 / 10` false guesses on unnamed `Explorer #6` (`[]` on all 10 calls), and `10 / 10` exact `["cassie", "laurie"]` with `0` false strangers on named `Explorer #21`.
  - **Options & Impersonate probe:** Mall Cycles 1 and 2 eliminated both `Heavenly 21` leaks (`0 / 6` Options leaked), and Impersonate before names spoken used zero unintroduced names. Stored Cycles 8–14 still surfaced bar/building/Samson names from Room descriptions in `map.json`, confirming the World-data fixes in [Ticket 40](40-build-simplify-the-pk-girl-flow.md).
