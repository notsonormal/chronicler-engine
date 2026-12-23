# Build: The PK Girl kidnapping names where the helicopter waits

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

In *The PK Girl*, the kidnapping Event must take Cassie away in the white helicopter, whatever Room the Persona is in. The chase that follows rests on that helicopter. Today the Narrator can put her in a van instead.

## Context

- **Origin (known, demo playthrough of `new-worlds/integration@42cdc565`, 2026-12-21).** The Persona was in `Majesty Mall: Center` when `cassie_taken` fired. The Event Narration ends with the men dragging Cassie out "across the pavement toward the parking lot" (shot `~/.local/share/chronicler-evidence/new-worlds/demo-2026-12-21/05-kidnapping-event.png`). The demo reviewer reported that the next Narration put Cassie in a van. Then `the_chase` and its `direction` sent the Persona after a white helicopter. The demo database is deleted, so the text of that later Narration is lost (known: only the shot remains).
- **An earlier run did the same (known, `~/.local/share/chronicler-evidence/new-worlds/demo-check/socialiser/trial-1/story.json`, Message 15, 2026-12-20).** The Persona was in `mall_center`. The Event Narration has the men run Cassie into the parking lot, "at a white van and then not", before the helicopter lifts her by a cable.
- **Cause (inferred).** The `narration_prompt` of `cassie_taken` in `data/worlds/the_pk_girl/triggers.json` says where the helicopter lands only in its last branch, when the Persona has already left the mall. For the parlor, the rest of the mall and the front, it says only that the men drag Cassie toward the entrance. Then it says "The helicopter takes the men and Cassie aboard" with no place. The Narrator fills the gap with a parking lot and a van.
- **The source (known, `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`).** Two men in dark raincoats burst into the parlor and haul Cassie out into the mall (line 52348). When the player leaves the mall to the south, "you can see a helicopter lifting off ahead" (line 53597). It turns west toward the city, and the motorcycle has been sabotaged (line 53726).
- **The map (known).** `Majesty Mall: Front` in `data/worlds/the_pk_girl/map.json` (line 12) is a strip of pavement "too narrow a place" for cars to stop. The map has no parking lot.
- **Related.** [Ticket 54](54-grilling-the-quantifier-adds-a-room-close-to-a-map-room.md): from the same Narration, the Quantifier added a Room "Majesty Mall Parking Lot".

## The build

1. In the `narration_prompt` of `cassie_taken`, state once, before the branches, where the helicopter waits: a white helicopter sets down on the open ground just south of the mall, past the front pavement, and the men run Cassie straight to it. Each branch then sends the men to that helicopter. The branch for a Persona who has left the mall keeps its own landing place, the nearest open ground.
2. Write it in positive words. Name the helicopter as the only vehicle. Do not add a sentence that names a van or a car to forbid it ([notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md), line 404: a negative instruction still puts the word in context).
3. Change nothing else. Keep the Trigger key, `after`, `objective`, the PK framing (the shirts and the "freak rush of wind") and the sabotaged motorcycle.

## Checks

- `python scripts/validate_data.py`.
- **Outside check (cap `$0.03`):** start a probe server on its own fresh database and port (`/chronicler-ui-investigator`). Play Scenario 1 of The PK Girl with `opencode-go-deepseek-v4.1-flash` until `cassie_taken` fires, then play 2 more Cycles. Do this 3 times: once with the Persona in the parlor, once in `Majesty Mall: Center`, once at `Majesty Mall: Front`. For each run, report the Event Narration and the next 2 Narrations in full, and say what vehicle takes Cassie. Done when all 3 runs show the helicopter and no other vehicle.

## Not in scope

- The Quantifier Room choice ([ticket 54](54-grilling-the-quantifier-adds-a-room-close-to-a-map-room.md)).
- The other Objectives and Triggers of Chapter 1.

## Answer (2026-12-23): moved

Not built here. [Ticket 63](63-build-the-pk-girl-kidnapping-comes-sooner.md) rewrites the same event text, so it takes over this fix and its check.
