# Build the stored shape of the Swipe state and the Trigger ids

Type: task (AFK)
Status: open
Blocked by: 01, 02

## Question

Build the answers of [Decide the stored shape of the Swipe state](01-grilling-stored-shape-of-the-swipe-state.md) and [Decide a stable id for a Trigger](02-grilling-a-stable-id-for-a-trigger.md), with one migration stage that reads every existing row.

## Context

- One stage, because both change what a saved Game holds of a Character (owner, charting round 2, Q1).
- Behaviour to keep: a database of today reads back with every Game; each Swipe keeps the Characters present of its own generation (no ghost state); the prompt lists the Characters present in id order with their card text.
- The fence from the uncomplect audit: a guardrail row that allows no `CharacterCard` under `src/domain/model/state/`.
- A migration is a new entry at the end of `MIGRATION_STEPS` (`src/adapters/driven/storage/utils/plumbing.rs`).
- [Build the card changes](11-task-build-card-changes.md) waits for this ticket.

- **The Trigger move builds here** (owner, 2026-12-16, [where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 6). The same migration stage moves each Character's stored Triggers to her World, with a link to her, and turns the per-Character fired marks and the event records into Trigger ids. The Character card loses `triggers`; the seed files move them to `data/worlds/<key>/triggers.json`.

## Done when

- A Swipe state stores Character ids, and the Triggers have stable ids, as the two answers say.
- A storage test (`tests/storage/`, the driven-adapter tier) reads rows in the old shapes (whole cards under `npcs_in_area`, fired marks and event records by position) and checks the new shape.
- A unit test shows that the narrator prompt takes the card text of each Character present from the World, not from the Swipe state.
- A copy of `db/saved/lt15-main-before-new-trial-20261102.db` opens on the dev server after the migration, keeps every Game and plays one Action (outside check 3). The Action is a paid call, so ask the owner first. Record the result in the Answer.
- The guardrail row is in place.
- `python build.py` passes, `/verify-gate` runs if a covered function changed, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
