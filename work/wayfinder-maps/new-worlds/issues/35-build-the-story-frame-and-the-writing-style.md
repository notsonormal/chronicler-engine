# Build: the story frame and the writing style

Type: build (AFK)
Status: resolved
Blocked by: none (decisions 48–50 resolved; [tickets 27](27-build-options-read-the-narrators-story.md) and [31](31-task-the-demo-check.md) merged)

## Question

Give each World two new fields, "Story frame" and "Writing style". Move the two lines that choose a kind of story out of the shared narrator preset and into these fields. This is build 4 of [the whole design](../assets/how-a-story-moves-on-design.md), section 5.

## Context

- **Decisions of [ticket 21](21-grilling-how-a-story-moves-on.md)** that this ticket builds: 3 (the preset is split), 4 (two World fields, placed by two placeholders, an empty field adds nothing), 38 (every call that reads the story gets what the narrator gets, unless a written reason removes a part), 41 (both fields go to every call that reads the story, except the Quantifier), 48 (`writing_style` expands inside the preset's `<WritingStyle>` block after perspective and tense), 49 (the story memory writer gets both), and 50 (no old-database preset-copy migration).
- **The owner's split of 2026-12-19.** The shared preset keeps how to narrate well: the player's input is an attempt, a contradiction with the state fails, the Characters know only what they saw or were told, time moves, the dialogue rules, no GPTisms, no generic sentence shapes. The voice ("the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor") moves to the writing style. The order to add twists and enemies moves to the story frame, and the preset keeps one line that points at the frame. The lines "challenging but fair", "no plot armor", "abandon positive bias" and "resist steering toward comfort" stay in the preset. The reason: both moved lines clash with some Worlds, and no trial measured them for fit.
- **The branch.** This ticket does not depend on tickets 32 to 34. Build it on a branch from `new-worlds/integration`, and merge back into it.

## What already exists (known, `main` at `30231fd3`)

- **The two lines.**
  - The twists: line 20 of the `instructions` field of `data/prompt_presets/system/default.json`, and line 21 of `system/if_default.json`: "- Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality."
  - The voice: line 4 of the `output_format` field of both files, in one sentence with the anti-slop rule: "No GPTisms/AI Slop. Write plain prose that prefers the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor. Avoid generic sentence structures…". Only the voice part moves.
  - No other preset (Quantifier, Options, Impersonate) holds a voice or twist line.
- **The preset's Writing Style field** (`writing_style`) holds the perspective and the tense, with the placeholders `{{narrative_perspective}}` and `{{narrative_tense}}`. `build_post_history_prompt` puts Writing Style and Output Format after the history (`src/application/prompting/builders/sections.rs`, near 96-105). `build_system_prompt` puts Role, Instructions and Global Rules first.
- **The placeholders.** `TemplateVars` (`src/domain/model/template.rs:7-71`). The narrator sets them at `src/application/prompting/assembler.rs:121-125`, and Options at `src/application/agents/options/prompt.rs:33-37` (moved by ticket 27).
- **The World.** `WorldCard` and `WorldManifest` (`src/domain/model/world.rs:21-91`), `data/schemas/world.schema.json`, the World's columns (`src/adapters/driven/storage/worlds.rs:281-308`, `schema.sql:60-78`, where the last migration step is 55), the Edit World form with Global Rules (`src/adapters/driving/http/worlds/templates/worlds.rs:1212, 1260, 1310`) and its handlers (`src/adapters/driving/http/worlds/handlers/worlds.rs:34-92, 196`). `WorldCard` derives `Default`, and about 128 places build one literally.
- **The presets in a database.** A database copies the built-in presets when it is made. Migration step 51 refreshed the untouched copies and left a player's edited copies alone (`plumbing_tests.rs:709-776`).

## The build

1. **The World fields (decision 48).** Add `story_frame` and `writing_style`, each a text that may be empty, in `world.json`, the schema, the types, a new migration step and `schema.sql`, and the New and Edit World forms beside Global Rules.
2. **The placeholders.** Two new placeholders. Each one becomes its text in a PascalCase tag, or nothing when the field is empty, so an empty field adds nothing (decision 4). The story frame's placeholder also carries the one line that points at it, so that line goes away with an empty frame.
3. **The narrator presets (decision 48).** In `system/default.json` and `system/if_default.json`, the twist line becomes the story frame's placeholder. The voice part of the `output_format` sentence goes, and the anti-slop rule stays. The `writing_style` placeholder goes inside the preset's Writing Style field after perspective and tense, adding nothing when empty.
4. **The other calls (decision 49).** Add both placeholders to the Impersonate presets, the Options presets, and the story memory writer (and to the Objective call's preset when [ticket 33](33-build-the-objective-call.md) exists). Only the Quantifier gets neither. Write the reason for the Quantifier in `docs/diataxis/explanation/prompt_system_design.md` (decision 38).
5. **The shipped Worlds keep their sound.** Redmist Estate and Death Flag get the moved lines in their new fields: the twist line as their story frame, the voice as their writing style. Then they play as before. The PK Girl's texts are [ticket 36](36-build-the-pk-girl-data-for-the-new-design.md).
6. **Old databases (decision 50).** No preset-copy migration. A database made before this ticket keeps its untouched preset copies, and the owner starts a new database after the build.
7. **The docs.** `docs/specs/worlds.md` (Scenario 5 lists the form's inputs), `docs/specs/browser_worlds.md`, `docs/specs/prompt_presets.md`, `docs/diataxis/reference/narrative/prompt_system.md` (the table of what each layer holds), `docs/diataxis/reference/storage.md`, `docs/diataxis/reference/startup.md`, `prompt_system_design.md`, and `CONTEXT.md` (World, and the two new words).

## Checks

- **Tests.** A World with both fields gives a narrator prompt with both texts in their places. A World with empty fields gives a narrator prompt with neither the texts nor the pointing line. An Impersonate and an Options prompt hold both. A Quantifier prompt holds neither. The form saves and shows both fields. Change the tests that compare a whole rendered shipped preset.
- `python build.py --no-browser`, then the full gate before the merge.
- **The outside check.** Start a probe server on its own port and a new database. Play 3 Cycles of Redmist Estate (under $0.02, inferred). Show the part of the first narrator prompt that holds the story frame and the writing style, next to the same part on `main` before this ticket: the words are the same, and only their place differs.

## Not in scope

- The PK Girl's story frame and writing style ([ticket 36](36-build-the-pk-girl-data-for-the-new-design.md)).
- Other lines of the preset. The lines that stay in the preset by the owner's split stay as they are.
- A refresh of a seeded World from its files.

## Failure modes

- **A player's edited preset copy.** It keeps its old lines, and a World's new fields then add to them. Say so in the docs of the two fields.

## Answer

Built and merged into `new-worlds/integration` (commits `31e22434`, `84049670`, and `cf77b180`).

- Added `story_frame` and `writing_style` to `WorldCard`, `WorldManifest`, JSON schema, SQLite storage, and the New and Edit World forms beside Global Rules.
- Split the shared narrator presets so twists and prose voice move out of the shared presets and expand through `<StoryFrame>` and `<WritingStyle>` placeholders (adding nothing when empty).
- Wired both fields into Narrator, Event, Impersonate, Options, Draft, Objective check, and Story memory writer (omitted only from the Quantifier), and moved the existing twist and voice lines into Redmist Estate and Death Flag.
- Updated `docs/specs/`, reference docs, and `CONTEXT.md`, with no preset-copy migration for old databases (decision 50).
