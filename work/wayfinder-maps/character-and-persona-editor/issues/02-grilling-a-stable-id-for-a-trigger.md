# Decide a stable id for a Trigger

Type: grilling (HITL)
Status: resolved
Blocked by: 15

## Question

What names a Trigger in a saved Game, so that an editor can add, remove, reorder and change Triggers without breaking a Game that already runs?

## Context

- **Why now** (owner, charting round 2, Q1). Triggers are part of the editor's first build. The stable id and the stored shape of [01](01-grilling-stored-shape-of-the-swipe-state.md) both change what a saved Game holds of a Character. So they build in one migration stage ([03](03-task-build-the-stored-shape-and-trigger-ids.md)).
- **Facts** (known, tree `06375654`):
  - The encounters of a Swipe state record a fired Trigger as `trigger_fired: HashMap<usize, bool>` for each Character: the key is the Trigger's position in that Character's list (`src/domain/model/trigger.rs:43`, `mark_trigger_fired`, `is_trigger_fired`).
  - The event record names its Trigger as `TriggerRef { character_id, trigger_idx, trigger_name, trigger_repeat }` (`src/domain/model/state/event_record.rs`).
  - The Triggers sit on the Character card (`CharacterCard::triggers`, `src/domain/model/character.rs`), in the data files and in the `characters.triggers` column.
  - `game_rules::apply` fires the Triggers (`docs/diataxis/reference/game_flow.md`). A one-time Trigger does not fire again (`docs/specs/actions.md`, Scenario 1.8).
- **Scenarios to test the answer on:**
  - An author removes the first Trigger of a Character in a World where a Game already fired the second one.
  - An author changes the condition of a Trigger that a Game already fired. Does it fire again?
  - An author turns a one-time Trigger into a repeating one.
  - A Swipe whose event record names a Trigger that the author since removed. What does a Retry of that event Narration do?

## Open questions for the grilling

- What the id is: a key that the author writes, an id that the engine makes, or the Trigger name.
- How the migration gives the Triggers it moves from the Characters their ids. Saved Games are discarded ([the stored shape](01-grilling-stored-shape-of-the-swipe-state.md), Answer 1), so no old position needs to become an id.
- What a fired mark or an event record does when its Trigger no longer exists.
- A copy of a Character to another World copies its Triggers (2026-12-16, [what a copy carries](14-grilling-what-a-copy-carries.md)). An id that is unique per Character survives the copy. An id that is unique across the database needs a new id on each copy.

- **Settled by [Decide where a Trigger lives](15-grilling-where-a-trigger-lives.md)** (owner, 2026-12-16, Answer 1 and 6). Triggers belong to the World, and each names one Character. A Trigger id is unique within its World. The fired marks become one set of fired Trigger ids on the Swipe state, and the event record names the Trigger by its id. A Character copy carries no Triggers. Still open here: what the id is, how the migration gives the moved Triggers their ids, and what a fired mark or an event record does when its Trigger is gone. The Facts above describe the shape before the move.

## Output

The answer, and the parts of [the build task](03-task-build-the-stored-shape-and-trigger-ids.md) that it settles.

## Answer

Owner, 2026-12-16, an lplan of six proposals, all accepted. Facts it rests on (known, `2cab7b30`): a one-time Trigger is marked fired when its event Narration is written, and a repeating one is never marked (`src/domain/model/generation.rs`). The event record holds the header name and the direction with the Persona name rendered in, and a Retry or a Retrigger reuses that record without reading the Trigger again (`Generation::redo`, `JobRequest::Retrigger`). The record's Character id and position serve only the fired mark; `trigger_name` is never read.

1. **The id is a key the author writes** (`gabriella_introduction`), unique within its World, like Room, Scenario, World and Character keys. The editor fills it in from the name when the Trigger is created. It cannot change after creation, because a new key would make every running Game fire the Trigger again.
2. **An edit never resets a fired mark.** A fired one-time Trigger whose condition, direction or name changes does not fire again in that Game. One-time turned repeating can fire again. Repeating turned one-time can fire once more in each running Game, because repeating Triggers are never marked; accepted.
3. **A removed Trigger breaks nothing.** A mark whose Trigger is gone stays in the state and is ignored. A Retry or a Retrigger of its event Narration runs from the stored record. Accepted edge: a new Trigger that reuses a removed key counts as fired in the Games that fired the old one.
4. **The first match in the World's Trigger list fires.** One Trigger fires per Action, as today, and the editor lets the author reorder the list.
5. **The migration keys each moved Trigger from its name,** with `_2` on a clash within the World, and lists them in today's order: Characters by id, then each Character's list order. Gabriella's Trigger becomes `gabriella_introduction`, in the seed file too.
6. **The stored fields** (a build choice with the same result): the Swipe state holds a sorted set of fired Trigger keys; the event record names the Trigger key and its repeat flag, and drops the Character id, the position and `trigger_name`. The header name and the direction stay.
