# Build: Quantifier and Options/Impersonate knowledge boundaries

Type: build (AFK)
Status: open
Blocked by: [37](37-task-the-playtest-round-of-the-new-design.md)

## Question

Stop the Quantifier from guessing Character IDs for unnamed strangers. Tighten the Options and Impersonate presets so neither leaks unintroduced names, unvisited places, or unvoiced `<Nudge>` and `<Objective>` plans, without stripping prompt context. This fixes Faults 5 and 6 of [the Ticket 37 playtest report](../assets/new-design-playtest-report.md).

## Context

- **Evidence — Quantifier mislabeling (known, from Ticket 37 and `src/application/agents/quantifier/prompt.rs:37-43`).** `<AvailableCharacterIds>` gives the Quantifier only bare IDs and names (`<Character id="saffy" name="Saffy"/>`) with zero appearance or description text for Characters not already in `<PreviousCharactersPresent>`. When mall prose described unnamed women before their names were spoken, the Quantifier guessed `katryn`, `saffy`, and `josie` (`Achiever #6`–`#12`, `Explorer #6`–`#17`, `Socialiser #8`–`#14`, `Killer #10`–`#12`). Tagging unnamed Cassie as `saffy` at `Explorer #6` loaded Saffy's full card into the story and raised `saffy` to `1`, silently disabling `saffy_in_the_side_room` (`saffy == 0`) at `#75`.
- **Evidence — Options and Impersonate leaks (known, from Ticket 37 and owner play).** In Socialiser (50 Cycles, Options on), PK-power leaks dropped to `0 / 147`, proving framing works. Remaining leaks were unintroduced place and Character names in Cycles 2 and 8–14 (`Heavenly 21`, `the dingy bar`, `the grey office building`, `Samson`) pulled from `<GameState>` exits, Room descriptions, `<LoadedLore>`, and `<Nudge>`, plus Options suggesting Monika's house before Laurie mentioned her. In Impersonate, speaking an unintroduced Character's name in dialogue breaks immersion even harder than an IF Action shorthand.
- **Hard constraint (owner, 2026-12-20, Decision 53).** Never hide or strip World, Character, Lore, Room, or Objective context from any prompt. Keep the full context and solve leaks through clear prompt instructions and boundaries.
- **The branch.** Build on a branch from `new-worlds/integration`, and merge back into it.

## What already exists (known, `new-worlds/integration` at `c6983e3f`)

- **Quantifier preset:** `data/prompt_presets/quantifier/default.json` (currently instructs: *"Only include Characters that would logically be in the room based on context"* and *"Use the exact Character IDs provided in the `<AvailableCharacterIds>` list"*, with no rule against guessing unnamed strangers).
- **Quantifier prompt builder:** `src/application/agents/quantifier/prompt.rs` renders `<AvailableCharacterIds>` and `<AvailableRooms>` in the system prompt, and `<PreviousCharactersPresent>` plus recent history in the user prompt.
- **Options presets:** `data/prompt_presets/options/if_default.json` and `data/prompt_presets/options/default.json` (both already have a paragraph treating `<WorldLore>`, `<LoadedLore>`, `<GameState>`, Character cards, and `<Objective>` as narrator reference material, but do not mention `<Nudge>`, `<ObjectiveStarted>`, or unvisited Room/Region names and exits).
- **Impersonate presets:** `data/prompt_presets/impersonate/if_default.json` and `data/prompt_presets/impersonate/default.json` share the same existing paragraph. Neither distinguishes spoken dialogue naming a stranger from visual descriptions, nor covers `<Nudge>`, `<ObjectiveStarted>`, or unvisited exits.
- **Options fallback prompt:** `OPTIONS_FALLBACK_SYSTEM_PROMPT` (`src/application/prompting/assembler.rs:80-89`) mirrors the knowledge-boundary sentence when no Options preset is supplied.
- **Preset validation & tests:** `python scripts/validate_data.py`, `src/application/agents/quantifier/prompt_tests.rs`, `src/application/prompting/assembler_tests.rs`, and `src/domain/model/prompt_preset.rs` seed/preset tests.

## The build

1. **Quantifier rule against guessing unnamed strangers (`data/prompt_presets/quantifier/default.json`).**
   - Add an explicit rule: include a Character ID from `<AvailableCharacterIds>` only when (a) the Character is already in `<PreviousCharactersPresent>` and remains in the scene, or (b) the prose explicitly names that Character (or clearly uses an unambiguous nickname/title matching them).
   - Never guess a Character ID for an unnamed stranger, crowd member, or minor figure (such as a waiter, clerk, guard, or unnamed woman). Omit unnamed strangers from `characters_present` until the prose names them.
   - Add one concise negative example showing an unnamed woman described in `<LatestMessage>` returning `"characters_present": []` (or keeping only already-present Characters).
2. **Tighten Options knowledge boundaries (`data/prompt_presets/options/if_default.json` and `options/default.json`).**
   - Extend the existing reference-material boundary to explicitly include `<Nudge>`, `<ObjectiveStarted>`, `<GameState>` map exits, and unvisited Room or Region descriptions.
   - Require Options to refer to unintroduced people by visible description (for example, *"the blonde woman in blue"*) rather than by a card name, never name a shop, bar, building, or Character's home until the story text mentions it, and never offer an Action that voices another Character's unstated plan (such as suggesting Monika's house before Laurie or Cassie brings it up).
   - Keep Options physically grounded in the Persona's actual position and established barriers in `<LatestMessage>`.
3. **Tighten Impersonate knowledge boundaries (`data/prompt_presets/impersonate/if_default.json` and `impersonate/default.json`).**
   - Extend the same reference-material boundary (`<Nudge>`, `<ObjectiveStarted>`, unvisited exits/Rooms).
   - Explicitly forbid spoken dialogue from using any person's name or place name that has not appeared in the Scenario opening, Persona card, relationship lines, or earlier story Messages. Refer to strangers by appearance until introduced.
4. **Sync fallback & tests.** Align `OPTIONS_FALLBACK_SYSTEM_PROMPT` (`src/application/prompting/assembler.rs:80-89`) with the updated Options boundary sentence. Update any prompt-preset tests or doc references that assert preset text. Confirm no Rust prompt-hiding code was added.

## Checks

- `python scripts/validate_data.py` and `python build.py --no-browser` pass.
- **Outside check — Quantifier repeatability (paid model, under `$0.03`, inferred):** Run the updated Quantifier prompt 10 times against the exact stored `Explorer #6` mall Narration (where three unnamed women appear before names are spoken) on `opencode-go-deepseek-v4.1-flash`. Report the `characters_present` array of all 10 calls: target is `0 / 10` false guesses (`saffy`, `katryn`, `josie`, `laurie`, `cassie`, `monika` before named), while a second check on a Narration that *does* name Laurie and Cassie returns `["cassie", "laurie"]` reliably (`>= 9 / 10`).
- **Outside check — Options & Impersonate check (paid model, under `$0.04`, inferred):** Play 12 Cycles of Socialiser with Options on (or replay stored Socialiser Cycles 2 and 8–14 plus an Impersonate call before names are spoken) on a fresh DB. Report:
  1. Zero unintroduced place/name leaks (`Heavenly 21`, `the dingy bar`, `the grey office building`, `Samson`) before prose mentions them.
  2. Zero spoken unintroduced Character names in Impersonate dialogue.

## Not in scope

- Passing Character appearance summaries into `<AvailableCharacterIds>` (not needed if the Quantifier stops guessing unnamed strangers. Revisit only if the outside check shows missed introductions after names appear).
- Stripping or hiding context blocks from any prompt (out of scope per Decision 53).
- `data/prompt_presets/options/roadway_domains.json` (a specialized preset outside the default Novel/IF pair).
- Editing *The PK Girl* World files ([Ticket 40](40-build-simplify-the-pk-girl-flow.md)).

## Failure modes

- **Over-cautious Quantifier missing named Characters.** If the negative rule is phrased too harshly, the Quantifier could fail to add `laurie` or `cassie` even after they introduce themselves. The two-part outside check tests both unnamed strangers (must stay empty) and named introductions (must add them).
- **Over-cautious Options becoming bland.** Keep the three-direction variety instruction intact so Options remain distinct and lively while using visual descriptions instead of leaked names.
