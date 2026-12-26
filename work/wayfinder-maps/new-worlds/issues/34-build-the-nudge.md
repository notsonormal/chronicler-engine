# Build: the nudge

Type: build (AFK)
Status: resolved
Blocked by: [32](32-build-objectives-with-needs.md)

## Question

Give a Trigger a third effect, a nudge: a short note to the narrator that says where the story may go now. The Characters or the world bring it up, and the player may decline it. This is build 3 of [the whole design](../assets/how-a-story-moves-on-design.md), section 5.

## Context

- **Decisions of [ticket 21](21-grilling-how-a-story-moves-on.md)** that this ticket builds: 8 (a nudge), 9 (once, then every N Narrations of its Objective while its condition holds), 10 (a beat goes into a nudge, and a direction states the standing situation) and 35 (The PK Girl ends its first night with a nudge and an event as the backstop).
- **The three strengths of push** are in the design, section 3: a direction for a whole part, a nudge for one beat, an event for a scene that must happen.
- **The example.** The first night at Monika's house in The PK Girl: after a while the women grow tired and Laurie asks to go to bed, but the player may keep talking. [Ticket 36](36-build-the-pk-girl-data-for-the-new-design.md) writes it.
- **The branch.** Build on a branch from `new-worlds/integration`, and merge back into it.

## What already exists (known, `main` at `30231fd3`, to check again after ticket 32)

- **The Trigger.** `src/domain/model/trigger.rs:42-98`: key, Character, requirement, `narration` (the event), `repeat`, Room, Region, `loads`, `objective`, `after`. `data/schemas/triggers.schema.json` refuses extra keys. `scripts/validate_data.py` checks Triggers from `:180`.
- **Where Triggers are checked.** Only in `game_rules::apply`, after a generation, against the new state (`src/domain/model/utils/game_rules.rs:320-377`). `trigger_matches` is private to that file. The narrator's prompt is built from the state at the start of the Narration (`load_narration`, `src/application/pipeline/job.rs:679-725`), and a Retry uses that older state.
- **The count.** Ticket 32 keeps a count of Narrations for each current Objective, which only a Narration raises.
- **The place after the history.** `fixed_after_layers` (`src/application/prompting/assembler.rs:663-672`): game state, Characters present, Author's Note, `<Objective>`, the post-history prompt.
- **The Trigger editor** keeps what its form does not show: `update_trigger` copies `loads`, `objective` and `after` from the stored Trigger (`src/application/trigger_catalogue.rs`, near 158-175).
- **The word.** `CONTEXT.md:121` lists "nudge" under _Avoid_ for Guided Generation.

## The build

1. **The data.** A Trigger gets `nudge`: a text, and an optional `every` (a whole number N, at least 1). A Trigger has an event or a nudge, not both: the validator refuses both, because an event already plays its beat. A nudge Trigger can also have `loads`. Change the schema, the type, its checks and `scripts/validate_data.py`. The Trigger editor keeps the nudge as it keeps `loads`.
2. **When a nudge shows.** The rules (decision 9):
   - It shows in the prompt of a Narration whose starting state matches the Trigger's condition.
   - Without `every`, it shows on one Narration only, and its key then goes into the fired Triggers, as a one-time Trigger's does.
   - With `every` N, it shows on the first such Narration, then on every Nth Narration of its Objective after that, while the condition still holds. If the Trigger names no Objective, the count is the Narrations of the Game.
   - A Retry of a Narration shows the same nudges, because it uses the same starting state.

   The builder chooses how the engine knows the first Narration: from the count and the Trigger's `after`, or from a value in the Swipe state. Use one code path for the condition, shared with `game_rules::apply`, not a copy. Say in the report which way, and why.
3. **The prompt.** The nudges that are due go after the history, after the `<Objective>` block, in one `<Nudge>` block, under one fixed sentence: the narrator may let the Characters or the world bring this up, and the player may decline it. The calls that get the `<Objective>` block get the nudges: the Narration, the event Narration, Options and the Rewrite of a Narration. Impersonate and the Draft get none, for the reason that they get no direction (`docs/diataxis/explanation/prompt_system_design.md`).
4. **The word.** Add "Nudge" to `CONTEXT.md`, and remove "nudge" from the _Avoid_ list of Guided Generation.
5. **The docs.** `docs/specs/triggers.md`, `docs/specs/objectives.md`, `docs/diataxis/reference/narrative/prompt_system.md`, `game_flow.md`, `prompt_system_design.md`, and the notes for writing a World ([notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md)): a direction states the standing situation and its pressure, and a beat goes into a nudge (decision 10).

## Checks

- **Tests.** A nudge without `every` shows once and not again. A nudge with `every` 3 shows on Narrations 1, 4 and 7 of its condition, and stops when the condition fails. A Retry shows the same nudge. An Impersonate shows none. The validator refuses a Trigger with an event and a nudge. Editing a Trigger keeps its nudge.
- `python build.py --no-browser`, then the full gate before the merge.
- **The outside check.** The engine rules are proven by the tests. The PK Girl gets its first nudge in [ticket 36](36-build-the-pk-girl-data-for-the-new-design.md), and the playtest round shows nudges in play. Show one narrator prompt from an HTTP test with its `<Nudge>` block, cut to the part after the history.

## Not in scope

- A Trigger condition on a done Objective, on the Persona's action or on several Characters (decision 42).
- A nudge that the player sees on screen.
- The PK Girl's nudges ([ticket 36](36-build-the-pk-girl-data-for-the-new-design.md)).

## Failure modes

- **A nudge that the narrator pushes every time.** The playtest round reads whether the narrator forces a nudge on the player. If it does, the fixed sentence of step 3 is the place to change.
- **A condition that holds for a long time with no `every`.** It shows once. This is the rule, not a fault.

## Answer

Built and merged into `new-worlds/integration` (commits `8b3e09ab` and `2a33aaa0`).

- Added `nudge` and optional `every` fields to Triggers (mutually exclusive with `narration`), updated the JSON schema, `scripts/validate_data.py`, and Trigger editor preservation.
- Added shared Trigger condition matching and `<Nudge>` prompt rendering after `<Objective>` for Narration, event Narration, Options, and Narration Rewrite (omitted for Impersonate and Input Drafts), with one-shot firing or every-N repetition and Retry stability.
- Added `Nudge` to `CONTEXT.md` (removing it from Guided Generation's avoid list), updated specs and reference docs, and verified the gate model.
