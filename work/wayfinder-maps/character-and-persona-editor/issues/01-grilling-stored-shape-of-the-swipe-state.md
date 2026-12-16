# Decide the stored shape of the Swipe state

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

How does storage hold the Swipe state, now that it holds Character ids and not Character cards? Who owns the stored shape, and how does the migration read the rows that exist?

## Context

- **Moved here** from [Give the stored Swipe state its own shape](../../uncomplect-audit/issues/13-task-a-storage-shape-for-the-swipe-state.md) (uncomplect audit, U20), by the owner on 2026-12-05. That ticket holds the finding and its fence: a guardrail row that allows no `CharacterCard` under `domain/model/state/`.
- **Already decided** (owner, charting of this map):
  - A Swipe state stores the ids of the Characters present. Each call reads the cards from the World, and the card changes of one Game lay over them.
  - Saved Games survive (superseded on 2026-12-16, see the Answer). Outside check 3 opens a copy of a `db/saved/` database after the migration, and every Game must still be there. So the migration reads the old rows, and no migration deletes every Game.
- **Facts** (known, tree `06375654`):
  - `SceneState` holds `Vec<CharacterCard>` under the stored key `npcs_in_area` (`src/domain/model/state/scene_state.rs`). An old row holds whole card objects, each with an `id` field.
  - The stored shape is the serde shape of the domain types. The domain carries the old stored key names as renames: `npcs_in_area` (`scene_state.rs:9`), `npc_encounter_log` and `trigger_context` (`swipe_state.rs`), `npcs` (`trigger.rs:51`), and `npc_id` and `name` (`event_record.rs`). A new field with no serde default on `Trigger` or a card type would break every old row that holds a Character copy (inferred from serde's rules).
  - Readers of the copies: the narrator prompt (`src/application/pipeline/job.rs:354`, `src/application/prompting/assembler.rs` `render_characters_present_layer`), the Quantifier and the Options through `WorldBundle::view` (`src/adapters/driven/storage/worlds.rs:50`), and the sidebar (`src/application/games/view_query.rs`). The Game rules already look each id up in the World (`src/domain/model/utils/game_rules.rs`).
  - [The storage report](../../uncomplect-audit/assets/areas/storage.md) F3 and [the domain report](../../uncomplect-audit/assets/areas/domain-config.md) F7 hold the full finding. F7 lists the behaviour to keep: the prompt lists the Characters present in id order with their card text, and a Character missing from the World is not present.
  - The fable audit holds the owner's note "Store the ids first" ([decisions](../../fable-audit/decisions.md), D11).
  - A Game row holds a copy of `persona_name` (`src/domain/model/game.rs:27`). The owner decided that a renamed Persona renames itself in every Game.

## Open questions for the grilling

- Who owns the stored shape: a versioned shape in storage with a mapping to the domain type, or the domain serde shape with only the Character field changed? The architecture review recommended the versioned shape in storage, because a domain change has broken saved Games twice.
- Where the ids turn into cards for one call. `WorldBundle` is a candidate, because it already holds the World's Characters.
- What a reader does with an id that the World no longer holds. It depends on [the delete rule](04-grilling-delete-a-card-that-saved-games-use.md) only if that rule allows a delete with saved Games, so settle the default here.
- What happens to the `persona_name` copy: it goes, or every rename writes it.

## Output

The answer, and the parts of [the build task](03-task-build-the-stored-shape-and-trigger-ids.md) that it settles.

## Answer

Owner, 2026-12-16, an lplan of six proposals, all accepted.

**Why the survival rule changed** (known, `2cab7b30`). The [squash of the migrations](../../../_closed/simplify/map.md) (2026-12-13) set `BASE_VERSION` to 38, and the engine refuses an older database. So outside check 3, a version 34 database, could no longer pass. `docs/diataxis/explanation/storage_design.md` says an engine update can discard saved Games, and the owner's ruling OR-01 ([turn-state-model rulings](../../../_closed/turn-state-model/assets/clean-spec-rulings.md), 2026-10-12) says the same. On 2026-12-16 the owner also chose a database reset for World Personas. The lplan of [where a Trigger lives](15-grilling-where-a-trigger-lives.md) wrongly said a reset was not an option because of check 3.

1. **This stage discards saved Games.** A migration step deletes every Game and its Messages, and moves each Character's Triggers to her World. Worlds, Characters, Personas, prompt presets and settings stay. Outside check 3 is replaced: a storage test migrates a database at the version before the step, and the owner's dev database opens after the build.
2. **The stored shape stays the domain serde shape.** The Characters present become Character ids. The old stored key names (`npcs_in_area`, `npc_encounter_log`, `trigger_context`, `npcs`, `npc_id`, `name`) become the glossary names, since no old row remains. The guardrail row allows no `CharacterCard` under `src/domain/model/state/`. A versioned storage shape earns its place only if keeping saved Games becomes a goal.
3. **Ids become cards in the World view that `WorldBundle::view` builds** (`src/adapters/driven/storage/worlds.rs`). It holds the ids and gives the present cards in id order. The card changes of one Game ([11](11-task-build-card-changes.md)) lay over the same Characters, so one place decides the card each call sees.
4. **A reader skips an id the World no longer holds, and logs a warning.** That Character is not present. This is the default whatever [the delete rule](04-grilling-delete-a-card-that-saved-games-use.md) decides.
5. **The Game row drops its `persona_name` copy.** The Games list reads the name from `personas`.
6. **Changes to the map:** outside check 3 is replaced (map Notes, [03](03-task-build-the-stored-shape-and-trigger-ids.md) Done when); [the stable Trigger id](02-grilling-a-stable-id-for-a-trigger.md) loses its question about old positions; [03](03-task-build-the-stored-shape-and-trigger-ids.md) gains the step that deletes Games and moves Triggers.
