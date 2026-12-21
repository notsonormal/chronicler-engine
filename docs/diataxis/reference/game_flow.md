---
diataxis: reference
title: Game Flow
---

## Overview

A request that generates text starts a **Job**. The engine answers the request at once, and the Job runs in the background. Each write of a Job is a transaction that lands whole or not at all. While a Job runs, its Game is busy.

The TLA+ model of the gate, `.agents/skills/verify-gate/model/`, holds the order of steps between the parts that run at the same time. TLC, the model checker, checks it, and the model generates the diagrams of the gate.

## The Job

A free-text Action, `/guide`, `/impersonate`, `/options`, Retry, Retrigger, a Rewrite and the use of a Draft start a Job. An Autoplay run starts plain Jobs one after the other, and it owns the budget and the cycles.

- A Job runs on the Game that its request named, and every write of the Job names that Game.
- A Job keeps the Game settings it read at its accept. A later Save of the Game settings changes nothing in it.
- A Job runs at most two generations: the Narration, and the event Narration of a fired Trigger. When Options or **write ahead** follow cleanly after the Quantifier and any fired event, a plain Narration Job frees Send for that tail work. Story-mutating requests and Autoplay runs wait until all active and tail work ends.
- Late Options (or an Options failure) of an earlier Job never overwrite the dock after a newer Narration saves a newer Swipe or a newer `/options` starts (the Options dock tail fence).
- Last, a Job that saved a text with no failure line runs the **write ahead**. An in-flight write-ahead entry still lands on its saved Swipe even when Send has been freed and a newer Job starts.
- A part that fails ends the Job. A failed state writer is the exception: the Job keeps that part of the previous state and continues. Every transaction that landed before the failure stays.
- A failed Job saves a **failure line**, also from its tail after a newer Job was accepted. The end of a newer Job does not clear it. Only these events clear it:
  - the accept of any Job except the use of a Draft on a typed Input
  - the start of an Autoplay run
  - a Stop or a Reset
  - a swipe switch
  - a delete of the last Message.
- A **Draft Job** writes a Draft of the last Message, and no Message, Swipe or Swipe state. It reads the story as a Retry of that Message does.
- The use of a Draft runs as a Retry whose text is given: the text save, then the parts after it.

`JobPlan::for_request` makes the plan of a request, as a pure function of the request and the end of the story. A `GenerationOrder` holds the ids and the texts of one generation. `GenerationOrder::write` is the one place that decides the new Swipe of a generation.

## The Gate

`GameWriter` in `application/generation/gate/` owns the busy-state registry. The registry maps each busy Game to its **holder**: a plain Job holder (an optional active **job entry** plus any superseded tail Jobs) or an Autoplay run. A Game has at most one holder. The holder lives in memory only, so every Game is idle after a start.

The **writer rule** makes `GameWriter` the only code that opens a transaction. `GameWriter::save_game_settings` validates preset selections under the hold alongside Narrator Mode. It refuses while an Autoplay run, a Draft Job, or a Job before Send frees holds the Game. `JobWriter` enforces the **id check** against active-only slots for pre-Quantifier writes, and active-or-tail slots for failure lines, memory entries and fenced Options. A stop, reset, or delete removes the whole holder, so later saves of both active and tail Jobs fail. `LlmCallRecorder` also drops late LLM message rows for stopped, reset, or deleted Jobs, while live tail Jobs keep recording Role health. Each hold covers one check and its transactions, and ends before an LLM call starts.

`GameWriter::status` and `GameWriter::screen_snapshot` read the registry holder and the Game row inside one hold of the registry. The status shows the failure line of whichever Job wrote last. When an active Job ended with a failure line while an earlier tail Job remains, status surfaces the failure line immediately.

## The Active Game

The server process has one active Game. `ActiveGame` (`application/games/active.rs`) holds the pointer, and `GameCatalogue` is its only reader and its only writer. `Storage` holds no active Game.

- The pointer always names a Game that exists. A switch, a delete, a create and a reset hold the mutex of `ActiveGame` from their check to their last write.
- A reset checks, under that mutex, that its Game is still the active Game. When it is not, the reset returns `NotAccepted::GameChanged` and writes nothing.
- The lock order is the `ActiveGame` mutex, then the guard of `GameWriter`, then the connection mutex.
- The Game header check and `CurrentGame` use one read of the active Game for each request.

## The Parts of a Generation

Every kind of generation runs the same parts. The kind changes the inputs and skips some parts.

```mermaid
flowchart TD
    Start([Request accepted]) --> Room[room check]
    Room --> Narrate[narration: the story memory writer calls, then the narrator call]
    Narrate -->|Draft| DraftSave[Draft save] --> End
    Narrate --> TextSave[text save: the new text, with the typed Action if any]
    TextSave --> AfterNarration[after-narration: Quantifier, and Objective check on a narration]
    AfterNarration --> Rules[game rules]
    Rules --> Update[state update]
    Update -->|Trigger found| Event[event generation: the same parts]
    Update -->|No Trigger| Options[Options run]
    Event --> Options
    Options -->|text saved, no failure line| WriteAhead[write ahead]
    Options -->|otherwise| End([Job ends])
    WriteAhead --> End
```

Each part loads by id the records it uses and returns its result. Between parts only ids, texts and part results move.

The engine stores a typed Action only at the text save. Until then, the narration part reads the Action as the last history row and scans it for keyed Lorebook entries in memory. At the text save, `JobWriter` anchors the saved Input and saved reply to their stored Messages. It anchors any Guided Generation or Impersonate direction at the start Message. So the narrator prompt matches the prompt of that Action once saved without persisting temporary ids.

## The State of a Game

Each Swipe holds one **Swipe state**. The **current state** is the Swipe state of the active Swipe of the last Message, and no separate record holds it.

- The **start state** of a Message is the Swipe state of the active Swipe of the Message before it. `Tail` derives the start state and the current state.
- The World writes the first Swipes of the **opening Narration**: one for each Scenario, or one empty Swipe when the World has none. Each holds its opening text and starting Swipe state. Each Scenario seeds its fired Triggers and pre-loads any keyed Character in its starting cast. It also scans its opening text for keyed Lorebook matches. The opening Narration has no Message before it, so its start state comes from a Swipe the World wrote.
- A Swipe state stores the ids of the Characters present, the encounters and the fired Trigger keys. It also stores the Game's Narration count and the first-shown Narration count of each repeating nudge Trigger (`nudge_first_shown`). It also stores the loaded keyed entries (with their anchor Message id), the entries held by matching repeating Triggers, and the Objective progress. The engine resolves those ids against the World in id order and skips any missing id with a warning. The Objective progress maps each Objective key to its state (`waiting`, `current` with its count of Narrations and starting Message id, `done` with its optional `quote`, or `skipped`). A state without Objective progress belongs to a World with no Objectives. Loading a legacy Swipe state with the old single-objective format fails with an error telling the player to start a new database. An Objective key that the World lacks is skipped with a warning. The debug state (`GET /debug/state`) shows `objectives`, listing each Objective in World order with its state, its Narration count when current, and its `quote` when `done` with a quote.
- A Job or a Game create writes each Swipe's state. While the Game is idle, the player can also change the Room on the active Swipe of the last Message. A player-chosen Room carries onto the start state of a Retry or Rewrite of that Message. A new Message starts in that Room and clears the player-chosen mark. A Quantifier move sets the new Room and clears that mark. A Job writes the **pre-analysis state** at the text save, then the **analysed state** at the state update.
- A Retry adds a Swipe to the last Message, from the start state of that Message. Only a Message that the model wrote has a Retry. Retry, Swipe switch, or Message delete rolls back loaded entries with the Swipe state.
- The **memory entries** and **card changes** that a Job writes belong to the Swipe that the Job saves, beside its Swipe state. Only the memory writer writes card changes today. A call reads the memory entries and card changes of the active Swipes before its place. A swipe switch or delete changes them with the Swipe.

The story log shows the **story window**, the newest Messages of the Game. The entries of the window and the end-of-story facts always come from the same moment of the story.

One transaction creates a Game with its dock record and its opening Narration. A reset runs the same transaction.

## Scenarios

A Scenario is the starting state of a new Game. A World holds any number of Scenarios, and each one becomes one Swipe of the opening Narration. The default Scenario is the active Swipe, and a Swipe switch picks another. `data/schemas/world.schema.json` names the fields, and `src/domain/model/scenario.rs` holds the model.

A Scenario sets, for its Swipe:

- the starting Room.
- the opening text, which is the text of the Swipe.
- the Characters present. Each one starts with one meeting and counts as meeting. A keyed Character in the list loads at the opening. A keyed Character or lore entry that the opening text names loads too.
- the fired Triggers. A non-repeating Trigger in the list never fires in that Game, so its loads never apply.
- the starting Objectives list, else every World Objective without `needs`. Every Objective that the starting ones need (directly or through others) starts `done`, and the keyed entries that the starting directions name load at the opening.

Some parts reach a prompt or the screen:

- The opening text shows in the story log. It reaches the narrator as the first Message of the history, and as `<Opening>` of the story memory after a history cut.
- The Characters present and the loaded entries reach the prompts through the Swipe state, like any other Swipe state.
- The `name` and `description` of a Scenario reach no prompt and no part of the Game screen. Only the World editor shows them, in its Scenarios JSON. The `id` picks the default Scenario and names the Scenario in warnings.

A Scenario cannot set a meeting count other than one, and it cannot stage a Trigger in any way but as fired. At the start of a Game, an unknown Character id or Trigger id in a Scenario logs a warning and is skipped. `validate-data` fails on both.

## The Game Rules

`game_rules::apply` holds the game rules: movement, the Characters present, the Objectives and the Triggers. After a Narration, an event Narration, or a Retrigger, the Quantifier runs concurrently with the Objective check when the active frontier has an askable Objective. Both results go into a single `game_rules::apply` call. After an Impersonate, only the Quantifier runs. `game_rules::apply` returns the new Swipe state and the event record of a fired Trigger. A destination names a Room by its id, else by a loose spelling of a Room's name or id (`name_key` in `added_rooms.rs`). Map Rooms come before added Rooms. A destination that names no Room becomes an added Room. The Quantifier gives the added Room its name, and its description when the answer gives one. A later destination that names an added Room moves the player there again.

`add_room` in `added_rooms.rs` makes every added Room, for the Quantifier and for the player. Each new added Room inherits the Region id of the Room the Persona moved from. The id is `added_` and the words of the name joined by `_`, with `_2`, `_3` and so on on a clash. The player's Room form always makes a new Room, even when the name matches one. The player chose "new" and wrote a description for it. Stored Games keep the ids they have, such as `dynamic_1700000000`, and the Swipe state keeps its rooms under the stored key `dynamic_rooms`.

### Trigger Evaluation

World Triggers carry an optional encounter condition on one Character, and an optional place condition on one Room or Region (never both). They also carry a list of keyed Characters and lore entries to load. A Trigger carries either an optional event Narration direction or a `nudge` with an optional `every` repeat interval, never both.

The game rules check every Trigger in World order. They skip, with a warning, any Trigger that names a missing Character, Room, Region or Objective, or whose conditions pair invalidly. A Trigger can also name an Objective and a count of Narrations (`after`). It then matches only while that Objective is current with at least that count.

Before a Narration (and on a Retry, which uses the same starting Swipe state), `game_rules::due_nudges` checks each nudge Trigger against the starting `SwipeState` using the same condition check as `evaluate_triggers`. Without `every`, a nudge Trigger is due when it has not fired and its condition holds. With `every` N, it is due when its condition holds and either `nudge_first_shown` lacks a count or the elapsed Narrations match N. The elapsed count is the Narration count of its Objective (or of the Game when none is named) minus its first-shown count.

Every matching Trigger loads its keyed entries into the Swipe state at the current Message. Any anchor still inside the kept history stays unchanged. When an existing anchor lies outside the kept history, a firing one-shot Trigger re-anchors it at the current Message. A repeating Trigger entering a hold does the same. Matching repeating Triggers hold their entries until a later evaluation no longer matches them. Entries already held across a history cut keep their existing anchor.

Non-repeating load-only Triggers mark themselves fired at once. Only the first matching Trigger with an event direction produces an event record for one event generation. That Trigger marks itself fired when its event Narration commits. The event generation runs with no movement and no Trigger check. The game rules apply the Quantifier result in this order:

1. On a Narration, any nudge Trigger that was due on the starting `SwipeState` applies its `loads` and records itself on the new `SwipeState` before movement or counts advance. One-shot nudges record their key in `fired_triggers`, and repeating nudges record their starting Narration count in `nudge_first_shown` if absent.
2. Movement resolves.
3. The game rules set the Characters present from the Quantifier result.
4. The Objective steps run. A Narration adds 1 to the count of each `current` Objective (and to the Game's Narration count). Any unended Objective named as done by the Objective check (or by a `done_by` Trigger when an event saves) transitions to `done`, storing any `quote` from the Objective check. Any unended Objective that a newly `done` Objective needs (directly or through others) transitions to `skipped`. Unknown or already-ended keys are ignored with a warning. Then each `waiting` Objective whose `needs` have all ended becomes `current` at this Message with a count of 0, and its direction loads any keyed entries that it names. The `done_by` Trigger of an Objective that just became `current` waits for the next apply.
5. Trigger requirements read the encounters, the fired Trigger keys and the Objectives on the Swipe state, before the next part of the generation changes them. A Trigger that names an Objective reads the state after step 4.
6. A fired `done_by` Trigger with no event Narration ends its `current` Objective and promotes ready `waiting` Objectives, as step 4 does. A `done_by` Trigger with an event Narration ends its Objective in the event Narration's Swipe state after that event saves, so a failed event call ends nothing. A load-only Trigger fires when it matches. An event Trigger fires when it is the first matching one with an event direction. The game rules log a warning when the World has no Trigger with a current Objective's `done_by` key.
7. Character enter and leave events update `currently_meeting` and `times_met`. `times_met` counts the visits of a Character. A visit starts when the Character joins the Characters present. The Characters present at the Scenario start make the first visit.

## Document References

- [`./diagrams/busy_state.md`](./diagrams/busy_state.md) — the busy state of one Game. The other diagrams of the gate are in the same folder.
