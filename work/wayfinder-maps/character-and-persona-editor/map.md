# Map: Characters and Personas in the dashboard

Labels: wayfinder:map
Status: open

## Destination

A person creates, edits and deletes the Characters of a World and the Personas in the dashboard, with their Triggers and an uploaded portrait. An edit reaches every running Game at its next call. The build passes `python build.py`, and the three outside checks in the Notes pass.

## Notes

- **Charted 2026-12-05** (owner, two grilling rounds). It came from an architecture review: a Swipe state stores whole Character cards (U20 of [the uncomplect audit](../uncomplect-audit/assets/REPORT.md)), and the owner pointed out that an editor makes those copies go stale. Tickets 01 to 07, and 08 from the plan review. New tickets number from 09.
- **Execution is in the map** (owner, charting Q1). The build tickets are part of this map, as in [Long-term memory and state](../long-term-memory-and-state/map.md). A build ticket ends with `python build.py`, a `/code-review` with its findings fixed, and one commit after the owner approves it. Run `/verify-gate` when a function in `.agents/skills/verify-gate/coverage.toml` changes.
- **Decisions from charting** (owner, 2026-12-05, each as recommended unless marked):
  - **Scope.** Create, edit and delete for Characters (in a World) and Personas (in no World). Triggers are part of the first build (round 2, Q1). A person can upload a portrait, and can also pick an image that exists (round 2, Q2: the owner chose upload over the recommended pick-only).
  - **One truth for a card.** An author's edit of a Character reaches every Game at its next call. The World card is the one truth, and the card changes of one Game ([Build the card changes](../long-term-memory-and-state/issues/27-build-card-changes.md)) lay over it. So a Swipe state stores Character ids, not cards (round 1, Q3). A Persona edit follows the same rule, and its name too (round 2, Q4).
  - **The data files are seeds.** They fill a new database only. The database is the truth, and the dashboard is the one way to change a Character or a Persona in an existing database, as for Worlds today (round 1, Q4).
  - **A delete stays deleted** (owner, plan review Q1). The database keeps the key of each seeded record that a person deleted, and the boot seed skips those keys. New seed files still arrive. This also fixes the World delete: [08](issues/08-task-a-deleted-seeded-record-stays-deleted.md).
  - **The editor does not wait for the hold on long-term memory ticket 26** (owner, plan review Q2). It builds on today's card fields. Ticket 26 then adds `secrets` and removes `summary` in the editor too.
  - **An edit during a Job** (owner, plan review Q3). A card edit follows the rule of a World edit today: no Busy check. [Decide which configuration one generation uses](../uncomplect-audit/issues/02-grilling-configuration-inside-one-generation.md) (uncomplect, U17) decides later whether one generation keeps the inputs it started with, for Worlds and cards together.
  - **Placement.** A prototype in this map decides where the editor lives, with `/impeccable`. It does not wait for [Decide the navigation and what a released player sees](../dashboard-design/issues/09-navigation.md) (round 2, Q3).
- **The outside checks** (owner, round 2, Q5). All three must pass at the end:
  1. Browser checks of create, edit and delete for a Character and a Persona.
  2. An HTTP test (tier 1, `ScriptedModel`): an edit of a Character through the editor reaches the next narrator prompt of a running Game, on a Retry too. It belongs to the editor's build, because it edits through the editor's route.
  3. A copy of `db/saved/lt15-main-before-new-trial-20261102.db` (schema version 34, 8 Games) opens after the migrations, keeps every Game, and plays one Action. The copies at version 25 or 27 lose their Games to migrations v28 and v30 today, so they cannot serve. `db/saved/` is ignored by git, so this is a one-off check on the dev server, recorded in the Answer of [03](issues/03-task-build-the-stored-shape-and-trigger-ids.md). The Action is a paid call, so it needs the owner's yes. The gate holds the committed form of this check: a storage test (`tests/storage/`) that reads rows in the old shapes.
- **Facts found while charting** (known, tree `06375654`):
  - The seed runs at every boot. It adds each World, Character and Persona file whose key the database does not hold, and it never overwrites a record that exists (`src/bootstrap/load.rs:114-124`, `:148`, `:176`). So an edit of a data file never reaches an existing database, and a dashboard edit survives a restart. A seeded record that a person deleted comes back at the next boot, which already happens for a deleted World.
  - No route creates or edits a Character or a Persona. The World editor edits the World only (`docs/specs/worlds.md`).
  - A Swipe state holds `Vec<CharacterCard>` (`src/domain/model/state/scene_state.rs:10`). The narrator prompt, the Quantifier and the Options read those copies (`src/application/pipeline/job.rs:354`, `src/adapters/driven/storage/worlds.rs:50`).
  - A saved Game names a fired Trigger by its position in the Character's Trigger list (`src/domain/model/trigger.rs:43`, `trigger_idx` in `event_record.rs`).
  - A Game row holds `persona_key` and a copy of `persona_name` (`src/domain/model/game.rs:26-27`). Each call reads the Persona by key (`worlds.rs:99`).
  - Migrations v28 and v30 deleted every Game when the stored Swipe state changed (`src/adapters/driven/storage/utils/plumbing.rs`).
- **Order with other maps.**
  - [Build the card structure and the view of each call](../long-term-memory-and-state/issues/26-build-card-structure.md) (long-term memory) sets the fields that the editor edits (`secrets` added, `summary` removed). The owner put it on hold on 2026-12-05, and this map does not wait for it (plan review Q2). No serde attribute refuses unknown fields, so its field change reads old Swipe states either way. The prototype does not, because [Decide the structure of a Character card](../long-term-memory-and-state/issues/10-card-structure.md) already holds the fields.
  - [Build the card changes](../long-term-memory-and-state/issues/27-build-card-changes.md) waits for this map's stored shape ([01](issues/01-grilling-stored-shape-of-the-swipe-state.md) and [03](issues/03-task-build-the-stored-shape-and-trigger-ids.md)).
  - [Choose the Portrait approach](../character-art-from-code/issues/09-grill-choose-the-approach.md) may change what a portrait is. [The portrait upload ticket](issues/06-grilling-where-an-uploaded-portrait-lives.md) reads its state first.
- **What already exists** (known, tree `06375654`). The World editor is the pattern for each layer: `Storage::create_world`, `update_world` and `delete_world` (`src/adapters/driven/storage/worlds.rs`), `WorldCatalogue` (`src/application/world_catalogue.rs`), the handlers in `src/adapters/driving/http/worlds/handlers/worlds.rs`, and the edit dialog. `delete_world` refuses while the World has Games (`EngineError::WorldHasGames`). The seed writes are `seed_world`, `seed_character` and `seed_persona`. No World edit checks the Busy state.
- **Terms.** Use `CONTEXT.md`. It has no entry for "card", so this map defines it until a ticket adds it with `/domain-modeling`: "card" means the authored text of a Character or a Persona, as in `CharacterCard` and `PersonaCard`. "The World card" is the author's card, and "the card of one Game" is the World card with that Game's card changes over it.
- **Skills.** `/grilling` and `/domain-modeling` for the grilling tickets. `/codebase-design` for the stored shape. `/impeccable` for the prototype, with `docs/diataxis/explanation/dashboard_design.md` and `docs/diataxis/reference/frontend/dashboard.md`. `/chronicler-ui-investigator` for the visual check of a build. `/code-review` at the end of each build ticket.

## Decisions so far

## Not yet specified

- **The build tickets of the editor.** The routes, the spec scenarios, the forms and the browser checks of create, edit and delete. They graduate when [the prototype](issues/05-prototype-place-and-layout-of-the-editor.md), [the delete rule](issues/04-grilling-delete-a-card-that-saved-games-use.md) and [the portrait upload](issues/06-grilling-where-an-uploaded-portrait-lives.md) are answered. They build on today's card fields (plan review Q2).
- **The checks of an edited card.** A Trigger names at most one Room (`room_id`), and its condition counts the meetings with its own Character. A relationship names a Character id (`src/domain/model/trigger.rs`, `character.rs`). What the editor refuses, and what it only warns about. It depends on [the Trigger id](issues/02-grilling-a-stable-id-for-a-trigger.md) and on the prototype.
- **Import and export of cards.** Whether a person can import a card from SillyTavern or Marinara Engine, and export one to a file. It graduates from [the research on the card formats](issues/07-research-card-formats-of-the-family.md). Adding it would widen the destination, so the owner decides.
- **The outside checks as tickets.** Check 3 needs a copy of a `db/saved/` database that holds Games. It becomes a task when the migration of [03](issues/03-task-build-the-stored-shape-and-trigger-ids.md) exists.

## Out of scope

- **The card changes of one Game and their view.** A writer and a person change one Game's card in [Long-term memory and state](../long-term-memory-and-state/map.md). This map edits the World card and the Persona.
- **The fields of a card.** [Build the card structure](../long-term-memory-and-state/issues/26-build-card-structure.md) owns them.
- **Lore entries in the dashboard.** They stay out, as in [Long-term memory and state](../long-term-memory-and-state/map.md), Out of scope.
- **Art from code.** [The map "art from code for the Characters"](../character-art-from-code/map.md) owns it. This map uploads and picks an image file.
- **The rest of the World editor.** It exists, and this map does not change what it edits.
