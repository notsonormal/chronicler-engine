# Grilling: rethink how a story is steered

Type: grilling
Status: open
Blocked by: [58](58-build-the-pk-girl-night-ends-when-laurie-has-left.md), [59](59-task-show-the-narrator-the-next-objective.md), [60](60-task-can-a-model-tell-when-a-scene-may-end.md)

## Question

Should one scene become the unit that steers a story? Today a scene is spread over Objectives, lore entries, Nudges, events and counts, and a Trigger cannot ask where the story stands.

## Context

- **The record.** [Rethink: how a story is steered](../assets/rethink-how-a-story-is-steered.md) holds the evidence, what the owner decided, the recommended direction, and the ideas we left. Read it first.
- **Origin (owner, 2026-12-21).** He asked whether the parts we keep adding around The PK Girl need a different design: better, more flexible and less flaky.
- **What it reopens.** [Ticket 40](40-build-simplify-the-pk-girl-flow.md) made day 2 one free Objective (Option B). [Ticket 21](21-grilling-how-a-story-moves-on.md) (decision 42) deferred expiring Objectives and Triggers that ask about an ended Objective or an absent Character.

## What already exists

- Several Objectives can be current at once, and `needs` orders them ([the Objectives spec](../../../../docs/specs/objectives.md)).
- A Trigger that names an Objective waits until that Objective is current. So "after scene X" already works when the next scene needs X.
- When a later Objective ends, the Objectives that it needs and that have not ended become `skipped`.

## Questions to settle, in this order

1. **The unit.** Does an Objective become one scene, with several open at once? Recommended: yes, tried on day 2 in World data first.
2. **Optional scenes.** What closes a scene that the player never played? Recommended: the scene that comes after it, for example dinner closes Cassie's request.
3. **What a Trigger can ask.** Recommended: "has this Objective ended?" and "is this Character here?", and nothing more until a World needs it.
4. **Background text, Nudge and event.** Does each keep its own job? Recommended: yes. Background text is for what is there on arrival, a Nudge is for the wish to go, and an event is for the world interrupting the player. No fourth tool is needed.
5. **What the narrator sees of the open scenes.** Recommended: the open scenes and the next one, never the whole plot.
6. **The player who lingers.** What ends his day without a clock? Recommended: one late count, until Time Skip exists.
7. **Who owns a scene.** Does the engine need to know whose scene it is? Recommended: no, the text is enough for now.

## Engine changes that this ticket may ask for

None of these is in [ticket 56](56-build-the-pk-girl-day-2-as-small-scenes.md), which changes World data only. Its trial shows which are needed.

- A Trigger can ask "has this Objective ended?".
- A Trigger can ask "is this Character absent?".
- When a day ends, its open scenes close, so that one late event is enough for a whole day.

No new kind of Trigger is planned. Background text, Nudges and events all exist today.

## Failure modes

- **Too many pulls.** Several open scenes may pull the narrator in several directions at once. The trial must count how many are open at each Narration.
- **The counts come back.** If a scene's pushes still wait for counts, only the container has changed.
- **More checks, more wrong answers.** Each open scene adds a question to the Objective check.

## Not in scope

- An engine clock, relationship scores and endings ([game rules](../../game-rules/map.md)).
- Room choices of the Quantifier ([ticket 54](54-grilling-the-quantifier-adds-a-room-close-to-a-map-room.md)) and leaks in Options ([ticket 43](43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md)).

Use `/grilling` and `/lplan`. Words are from `CONTEXT.md`.

## Output

The chosen direction under `## Answer`. The day 2 trial of [ticket 56](56-build-the-pk-girl-day-2-as-small-scenes.md) is its evidence. Then build tickets for the engine changes that the trial shows are needed.

## Comments

**2026-12-21, from the talk with the owner:**

- **Question 4 has its answer from the owner's own reasoning.** If the narrator knows what is in a place before the player arrives, no special event is needed there.
- **A new rule for day 2 (owner).** The dinner event waits until the player has left the house and come back.
- **He asked for the plan as a ticket first.** [Ticket 56](56-build-the-pk-girl-day-2-as-small-scenes.md) tries questions 1, 2 and 6 in World data. He approved it later that day.
- **Question 2 may need no engine change (inferred).** An optional scene can belong to the Objective around it. Cassie's trip belongs to the time before dinner, so it is over when dinner starts.
- **Question 6 costs three late events in World data, not one.** A late event can only name one Objective, and it must fire while that Objective is current. One late event for a whole day would need an engine change: when the day ends, its open scenes close.

**2026-12-22, from the day 2 trial** ([results](56-build-the-pk-girl-day-2-as-small-scenes.md#trial-results-2026-12-22)):

- **Question 1.** Small scenes kept the World's own story in play, and no Game stayed stuck after one wording fix. The trial does not show that the story is more coherent.
- **"Is this Character absent?" is not needed yet.** An earlier version of this line said that it was. In two Games, Laurie was at {{user}}'s side when the event said that she was gone. The cause was that the night could end before she had left. [Ticket 58](58-build-the-pk-girl-night-ends-when-laurie-has-left.md) fixes that in World data.
- **Question 6 is still open.** The late events count Narrations, so they cut a good scene as easily as they end an empty one. One late event for each day would cut less often. It would still cut.
- **"Has this Objective ended?" was not needed.** `needs` did that job in every Game.

**2026-12-22, from the talk with the owner:**

- **He agrees that the counts are a hack.** The story needs a way to judge its own state. [Ticket 60](60-task-can-a-model-tell-when-a-scene-may-end.md) tests one.
- **The balance (question 6).** A scene that never ends is a problem, and a scene must not end too early. In general, assume that what the player does is fine. Push only when there is a reason.
- **What must be true when a scene starts (owner).** There is a logical expectation for each scene. At the start of day 3 Laurie is not in the house. So the scene before it may only end when that is true.
- **Question 5.** He asked whether the story should know its next Objectives. [Ticket 59](59-task-show-the-narrator-the-next-objective.md) tries it. He has not decided.
- **Player styles.** [Ticket 61](61-task-play-day-2-with-a-player-who-stays-and-one-who-drifts.md) plays day 2 with a player who stays and one who drifts.
- **A first result for question 6 (known).** The narrator can pick the moment to end a scene, if a Nudge asks it to wait for a natural pause. [Ticket 60](60-task-can-a-model-tell-when-a-scene-may-end.md) holds the numbers and a proposal for one engine rule.
