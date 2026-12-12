# Give the stored Swipe state its own shape

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Store the Swipe state in a versioned shape that storage owns, with Character ids in place of full Character cards (U20).

Today `message_swipes.state` is the serde shape of the domain `SwipeState`. `SceneState` holds `Vec<CharacterCard>` (`domain/model/state/scene_state.rs:11`), so each Swipe row holds a full copy of each present Character. Old key names live as serde renames in the domain. Two earlier migrations deleted every Game.

## Context

- Findings in full: [the storage report](../assets/areas/storage.md) F3, [the domain report](../assets/areas/domain-config.md) F7.
- Overlap: [Card change](../../../_closed/long-term-memory-and-state/issues/07-card-change.md) (long-term-memory-and-state, open) decides what a card change holds. fable-audit's decisions hold the note "Store the ids first". Read both before the first change.
- This task changes stored data, so it stops and asks before the migration (map Notes).
- Fence: a guardrail row: no `CharacterCard` under `domain/model/state/`.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.

## Answer

Moved on 2026-12-05 (owner) to [Characters and Personas in the dashboard](../../character-and-persona-editor/map.md). An editor of Characters makes the stored copies go stale, so that map decides the stored shape before the editor is built: [Decide the stored shape of the Swipe state](../../character-and-persona-editor/issues/01-grilling-stored-shape-of-the-swipe-state.md), then [the build task](../../character-and-persona-editor/issues/03-task-build-the-stored-shape-and-trigger-ids.md). The owner already chose Character ids in place of cards there. The finding and the fence above still hold.
