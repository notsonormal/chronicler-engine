# Write The PK Girl World

Type: build (AFK)
Status: resolved
Blocked by: 10

## Question

Write the World files of The PK Girl, with the shape decided in [ticket 07](07-grilling-the-shape-of-the-pk-girl-world.md) (its Answer and Grilling notes), on the lorebook of [ticket 10](10-build-the-lorebook.md).

## Context

- **Sources.** [The dossier](../assets/pk-girl-dossier.md), [areas, cast and turning points](../assets/pk-girl-areas-cast-and-turning-points.md), the extracts in `~/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/` (full Room descriptions, conversations, the author's hints per woman in `relationship-scores.md`) and the decoded game text beside them. In `events.md`, add 1 to each room number (the dossier's correction note).
- **The portraits.** The web player in `/workspace/pk-girl` reads them from `public/game/the_pk_girl.taf` (`src/engine/scareEngine.ts`, `src/ui/PortraitPane.tsx`). The dossier's section 8 names the 12 files.
- **Where the files go.** As the two seeded Worlds do: `data/worlds/<key>/` (`world.json`, `map.json`, `triggers.json`), `data/characters/<key>/`, and the World Persona in `data/personas/<key>/` ([Build World Personas](../../character-and-persona-editor/issues/13-build-world-personas.md), resolved). Lore entries and Character modes go where ticket 10 puts them.
- **The owner's part.** He picks the Persona's name from three that the build proposes.
- **Known limits.** A Trigger condition counts meetings of one Character and names a Room or a Region; it cannot test time, a deed or another fired Trigger. A Scenario cannot mark Characters as already met, so a meeting count starts again in a later Scenario. Write down, per Trigger, where its order can break.
- **Ages.** Every Character is an adult (ticket 07, decision 6). Change the ages and any line that states or implies a younger age.
- **Checks.** `scripts/validate_data.py` and the seed tests. Read [notes for writing a World](../assets/notes-for-writing-a-world.md) first: it says how each field reaches each call.

## Output

The World on a branch, seeded and loadable, with a short note of the Trigger conditions and their weak points, ready for play.

## Answer

Built on the branch `new-worlds/11-pk-girl-world` and merged into `main` (2026-12-17). The design and the weak points of each Trigger are in [the World note](../assets/pk-girl-world-note.md).

- **The World.** `data/worlds/the_pk_girl/` holds 39 Rooms in 10 Regions, 6 lore entries, 3 Scenarios and 13 Triggers: the owner's ten turning points (ticket 07, Q14 Option A), two Saffy scenes and `into_the_valley`, which loads the complex at the valley road. There are 12 Character cards, all adults, with Laurie, Cassie and Monika always on. Their 12 portraits come from `the_pk_girl.taf`.
- **The Persona.** Jake Calloway, the owner's pick from three names.
- **Mode, perspective and tense (owner, 2026-12-17).** Interactive Fiction, second person, present tense, as in the source. The openings and the World description use the source's own words.
- **Room names (owner, 2026-12-17).** Each Room name starts with its place, for example "Grey Building: Cellar", so that the Quantifier chooses the right Room.
- **Spoilers (owner, 2026-12-17).** The always-on text tells chapters 1 to 4 and only the shape of the rest. The facts from chapter 5 on are in keyed entries and cards, which load when the story reaches them.
- **Checks.** `scripts/validate_data.py`, the seed tests and the full `python build.py` pass.
- **Trials (2026-12-17).** One Novel trial and three Interactive Fiction trials of 50 Autoplay cycles each, one from each Scenario. The opening chapters and the complex play well. A story that starts on the second morning skips to the base, and the women do little to lead the player. This made the owner open [Objectives that steer a story](12-grilling-objectives-that-steer-a-story.md), which takes The PK Girl as its first case.

