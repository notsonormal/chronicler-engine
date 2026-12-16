# Build the stored shape of the Swipe state and the Trigger ids

Type: task (AFK)
Status: claimed
Blocked by: 01, 02

## Question

Build the answers of [Decide the stored shape of the Swipe state](01-grilling-stored-shape-of-the-swipe-state.md) and [Decide a stable id for a Trigger](02-grilling-a-stable-id-for-a-trigger.md), with one migration stage that reads every existing row.

## Context

- One stage, because both change what a saved Game holds of a Character (owner, charting round 2, Q1).
- Behaviour to keep: a database of today reads back with every Game; each Swipe keeps the Characters present of its own generation (no ghost state); the prompt lists the Characters present in id order with their card text.
- The fence from the uncomplect audit: a guardrail row that allows no `CharacterCard` under `src/domain/model/state/`.
- A migration is a new entry at the end of `MIGRATION_STEPS` (`src/adapters/driven/storage/utils/plumbing.rs`).
- [Build the card changes](11-task-build-card-changes.md) waits for this ticket.

- **The Trigger move builds here** (owner, 2026-12-16, [where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 6). The same migration stage moves each Character's stored Triggers to her World, with a link to her. The fired marks become a set of Trigger ids and the event record names a Trigger id. The Character card loses `triggers`; the seed files move them to `data/worlds/<key>/triggers.json`.

- **Saved Games are discarded** (owner, 2026-12-16, [the stored shape](01-grilling-stored-shape-of-the-swipe-state.md), Answer 1 and 2). One migration step deletes every Game and its Messages and moves the Triggers; everything else stays. The stored shape is the domain serde shape with Character ids and the glossary key names. `WorldBundle::view` turns ids into cards and skips a missing id with a warning. The Game row drops `persona_name`.

- **The Trigger key** (owner, 2026-12-16, [the stable id](02-grilling-a-stable-id-for-a-trigger.md), Answer). An author-written key, unique per World, fixed after creation. The migration keys moved Triggers from their names (`_2` on a clash) in today's firing order; the first match in the World list fires. Fired marks are a sorted set of keys; orphan marks are ignored. The event record holds the key, the repeat flag, the header name and the direction.

- **A Trigger whose Character or Room is missing never fires** (owner, 2026-12-16, [the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answer 3). The game rules skip it and log why; today an `Eq 0` Trigger would fire for a Character the World lacks. `scripts/validate_data.py` warns about such a Trigger in a seed file. Add a unit test.

## Done when

- A Swipe state stores Character ids, and the Triggers have stable ids, as the two answers say.
- A storage test (`tests/storage/`, the driven-adapter tier) migrates a database at the version before the step, with a Game and a Character Trigger: the Game is gone, the Trigger is on its World with a link to its Character, and the Worlds, Characters and Personas stay.
- A unit test shows that the narrator prompt takes the card text of each Character present from the World, not from the Swipe state.
- The owner's dev database opens on the dev server after the migration, and a new Game plays one Action (outside check 3, as replaced on 2026-12-16). The Action is a paid call, so ask the owner first. Record the result in the Answer.
- The guardrail row is in place.
- `python build.py` passes, `/verify-gate` runs if a covered function changed, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
