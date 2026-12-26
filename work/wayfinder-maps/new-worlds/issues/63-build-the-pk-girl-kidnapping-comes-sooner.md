# Build: The PK Girl kidnapping comes sooner, and Monika goes home

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Make the start of *The PK Girl* quick: the player overhears the three women, gets two turns of a normal evening, and then sees the kidnapping. Monika does not come on the motorcycle.

## Context

- **What the owner said (2026-12-23).** The talk at the start goes on too long, and a random conversation about ice cream drags. A short conversation between the women should come before the kidnapping. Monika should have a reason not to ride along, but she does not matter much here.
- **What he accepted (2026-12-23).** Two turns, not one: one turn is rushed. The kidnapping comes to the player wherever he is. One short line for Monika.
- **Today (known, `main` at `c22d6f38`).** `cassie_taken` has `after` 6. The Nudge `cassie_wants_ice_cream` asks the narrator to bring up ice cream. The event text says that Laurie climbs on, and does not say what Monika does. Only her card says that she returns straight home.
- **The original game (known, `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`).** The women giggle at their table, and the player cannot tell what they say. The men come 6 to 8 short commands after the women go in. Monika stays and says "Be careful, Laurie!" (line 42622), with no reason given.
- **The count (known, `matches_objective` in `src/domain/model/utils/game_rules.rs`).** The opening text does not count. With `after` 2, the event comes in the same Cycle as the reply to the player's second Input.
- **The helicopter.** This ticket takes over [ticket 53](53-build-the-pk-girl-kidnapping-names-where-the-helicopter-waits.md), because both change the same text. Read its Context: the narrator used a van or a parking lot, because the text did not say where the helicopter waits.

## The build

World data only, in `data/worlds/the_pk_girl/`. The wording below is a draft: improve it if play shows a fault, and keep what it says.

1. **`world.json`, the `text` of `an_evening_at_the_mall`:** add this after "You came alone, and you know nobody here." Change nothing else.

   > Three young women pass you on their way to the doors. The youngest, a white bow in her hair, tows the shorter of the other two along by the sleeve.
   >
   > "Two scoops, Monika. You promised!"
   >
   > "I promised one, Cassie."
   >
   > The third, golden-haired in a silky blue dress, laughs and follows them in.

2. **`triggers.json`:** remove `cassie_wants_ice_cream`.
3. **`objectives.json`, the `direction` of `an_evening_at_the_mall`:** the three women have a table in the ice cream parlor and giggle among themselves. They keep to themselves, and give a stranger who greets them a short, friendly answer. Drop "Laurie keeps a quiet watch on the crowd": in `design-round-2/s1/socialiser` the player questioned her about it for two turns.
4. **`triggers.json`, `cassie_taken`:** set `after` to 2, and rewrite its `narration_prompt`:
   - First, once for all places: a white helicopter waits on the open ground just south of the mall, past the front pavement. The men run Cassie straight to it.
   - **In the parlor:** the men burst in and seize Cassie at her table.
   - **Elsewhere in the mall:** he hears screams, and the men drag her past him to the exit. Laurie and Monika run after them.
   - **Outside, at the front:** the men bring her out of the doors and past him.
   - **Riding away from the mall:** the men run her across the road ahead of him. Laurie runs out and stops his motorcycle.
   - **Already somewhere else:** as today. The women are near him, and the helicopter lands on the nearest open ground.
   - **The end:** Laurie begs him to follow the helicopter. The motorcycle seats two, so Monika goes home, and calls "Be careful, Laurie!" as they leave.
   - **Keep:** do not move {{user}}, the flying shirts and the "freak rush of wind", the sabotaged motorcycle, the pursuit toward Langston Bridge, and "brief and shocking".
   - Use positive words. Do not name a van, a car or a parking lot to forbid it.
   - Do not say where the helicopter lands after the flight. Finding that is a later Objective.

## Checks

- `python build.py validate-data` and `python build.py --no-browser`.
- **Outside check (cap `$0.10`):** play Scenario 1 by hand on a probe server, with `opencode-go-deepseek-v4.1-flash`. Use a new database for each Game and the port rules of `/chronicler-ui-investigator`. Play each Game to the second Narration after the event:
  1. **Parlor:** go in, then order and say hello to the women. After the event, ask Monika to come along.
  2. **Elsewhere:** go to the arcade and stay there.
  3. **Riding away:** look around at the front, then ride off.
- **Done when**, in all three Games:
  - the event comes in the Cycle of the second Input;
  - the helicopter is the only vehicle that takes Cassie;
  - Laurie is on the motorcycle, and Monika is not;
  - the event does not contradict the Narration just before it.
- Save each story in `~/.local/share/chronicler-evidence/new-worlds/ticket-63/<game>/`. The owner reads them to judge whether two turns feel right.

## What already exists

- The event text already has a branch for each place, except for riding away.
- Monika's card already says that she returns straight home after the kidnapping. Do not change it.

## Not in scope

- Any engine change, and a Trigger on the parlor. A player who never goes in would wait without a story.
- Any other Objective or Trigger, and the Room choice of the Quantifier ([ticket 54](54-grilling-the-quantifier-adds-a-room-close-to-a-map-room.md)).

## Failure modes

- **An old database keeps the old text.** The seed skips a World that the database has. The report must say that the owner needs a new database to play this.
- **Monika still gets on.** If the event text is not enough in Game 1, add one sentence to the `direction` of `the_chase`, and play that Game again.
- **The first replies do not show the women.** That is fine if the player goes elsewhere. In the parlor, they must be there.

## Answer (2026-12-23): built and played

The kidnapping now comes in the Cycle of the second Input. An old database keeps the old text, so playing this needs a new one.

**What is different from the draft.**
- **No sabotage (owner, 2026-12-23).** It only makes sense with Jerrick, who would slow the opening down again. The motorcycle now always starts.
- **Monika:** the event text alone did not keep her off the motorcycle. In `parlor-failed-1` she got on behind Laurie. So the `direction` of `the_chase` also says that she goes home and that only Laurie rides.
- **Indoors:** the text no longer says to keep the player where he is, because he must reach his motorcycle. He can follow the women out.
- **Far from the mall:** the text now separates a player who is still close to the mall from one who is farther away.
- **A peaceful evening:** in `far-3` the player left at once, and the narrator started the kidnapping by itself in the first reply, with a van. Then the event told it again. The `direction` of `an_evening_at_the_mall` now says that the three are safe over their ice cream for now.

**The Games** are in `~/.local/share/chronicler-evidence/new-worlds/ticket-63/`. All 16 cost $0.08.

| Games | Wording | Result |
|---|---|---|
| `parlor-failed-1`, `elsewhere-failed-1` | early drafts | Failed: Monika got on, or Laurie was not on the motorcycle in time. |
| `parlor`, `elsewhere`, `riding`, `riding-2`, `parlor-2` | drafts with the sabotage | The checks passed, but the sabotage did not fit a player who was riding. |
| `parlor-3`, `elsewhere-3`, `riding-3` | no sabotage | Passed. |
| `far-3` | no sabotage | Failed: the kidnapping came twice. |
| `parlor-4`, `riding-4`, `riding-5`, `far-4`, `far-5` | final | Passed. In `parlor-4` the player told Monika that there was room, and she went home. |

The arcade was not played again on the final wording. The only later change was the sentence about the peaceful evening.

**Known limits.**
- The narrator often ends the event early. The rest then comes in the next Narration, or is left out.
- In `far-5` and `riding-4` a man in a raincoat was seen before the event. In `far-5` he sat in a van, but the helicopter took Cassie.
- If the player rides far away, the women turn up where he is.
