# Grilling: rethink how a story is steered

Type: grilling
Status: open
Blocked by: —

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

## Failure modes

- **Too many pulls.** Several open scenes may pull the narrator in several directions at once. The trial must count how many are open at each Narration.
- **The counts come back.** If a scene's pushes still wait for counts, only the container has changed.
- **More checks, more wrong answers.** Each open scene adds a question to the Objective check.

## Not in scope

- An engine clock, relationship scores and endings ([game rules](../../game-rules/map.md)).
- Room choices of the Quantifier ([ticket 54](54-grilling-the-quantifier-adds-a-room-close-to-a-map-room.md)) and leaks in Options ([ticket 43](43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md)).

Use `/grilling` and `/lplan`. Words are from `CONTEXT.md`.

## Output

The chosen direction under `## Answer`, and a build ticket for a day 2 trial in World data. The trial compares with the stored Round-2 day 2 Games. It lists the World scenes that were played and their order. It also counts the places and people that the narrator invented in their place.
