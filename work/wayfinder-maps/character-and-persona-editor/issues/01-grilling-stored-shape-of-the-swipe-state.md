# Decide the stored shape of the Swipe state

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

How does storage hold the Swipe state, now that it holds Character ids and not Character cards? Who owns the stored shape, and how does the migration read the rows that exist?

## Context

- **Moved here** from [Give the stored Swipe state its own shape](../../uncomplect-audit/issues/13-task-a-storage-shape-for-the-swipe-state.md) (uncomplect audit, U20), by the owner on 2026-12-05. That ticket holds the finding and its fence: a guardrail row that allows no `CharacterCard` under `domain/model/state/`.
- **Already decided** (owner, charting of this map):
  - A Swipe state stores the ids of the Characters present. Each call reads the cards from the World, and the card changes of one Game lay over them.
  - Saved Games survive. Outside check 3 opens a copy of a `db/saved/` database after the migration, and every Game must still be there. So the migration reads the old rows, and no migration deletes every Game.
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
