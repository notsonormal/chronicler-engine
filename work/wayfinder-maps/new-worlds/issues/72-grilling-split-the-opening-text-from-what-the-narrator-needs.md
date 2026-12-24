# Grilling: split the opening text from what the narrator needs to know

Type: grilling
Status: open
Blocked by: —

## Question

Should a Scenario have two texts: the opening that the player reads, and a start premise that only the models read?

## Context

- **Origin (owner, 2026-12-24).** "You came alone, and you know nobody here" is there for the model. For the player it is superfluous. He asks for a player text, and "a start premise that the AI needs to know to frame the immediate story". It must belong to the Scenario, because it differs by the chapter where the player starts.
- **Today a Scenario has one text (known, `src/domain/model/scenario.rs`).** It becomes the opening Narration. The player reads it, and the models get it as the first Message. After a history cut it stays in the `<Opening>` of the story memory.
- **All three openings of The PK Girl hold such lines (known, `world.json`):**

  | Scenario | Written for the model |
  |---|---|
  | An Evening of Incident (Chapter 1) | "You came alone, and you know nobody here." |
  | Friends and Clues (Chapter 3) | "You know Laurie, Cassie and Monika by name now." Also what Laurie thinks, and that she knows nothing about the organization. |
  | Missing (Chapter 6) | "You know Laurie, Cassie, Monika and Ethan, and you have met Katryn, who gave you her name in the cafe, and Octal, who gave you his at the warehouse." |

- **Chapter 1 hardly needs its line (inferred).** The first Objective already tells the narrator that the three women answer "a stranger who greets them". Chapters 3 and 6 need theirs, because the facts come from chapters that this player has not played.
- **The Objective is not the place for all of it (inferred).** Its direction leaves the prompt when the Objective ends. "Octal gave you his name at the warehouse" stays true for the whole Game.
- **The family (known, [research](../assets/research-scenarios-and-objectives-in-the-family.md)).** A SillyTavern card has a Scenario field, which the player does not see in the chat, and a First Message, which he does. So the split is familiar. But one Scenario field serves all greetings of a card. Users have asked for one for each greeting, and authors work around it.

## Proposal (not decided)

1. A Scenario gets a second, optional text. An empty one adds nothing.
2. **It goes into the prompt next to the opening Narration, as a note about the start, and not at the top as a rule.** "You know nobody here" is false as soon as the player meets Cassie. As a note about the start it stays true. It also stays in the story memory with the opening after a history cut.
3. The opening text then holds only what the player sees, hears and must know.
4. The player can see the note in the editor and in the debug view. It is not a secret, but the story does not show it.

## Questions to settle

1. **The name.** "Scenario" is our word for the whole starting state, and SillyTavern uses it for this text. "Start premise" is the owner's.
2. ~~Does a player who starts at a later chapter get a recap?~~ **Decided (owner, 2026-12-24): yes.** The opening text of a later chapter has two or three sentences on who these people are and what happened.
3. **Which calls read it?** Recommended: every call that reads the opening Narration today.
4. **Swipes.** The opening Narration has one Swipe for each Scenario. The premise must follow the active Swipe.
5. **An edited opening.** When the player rewrites the opening Narration, does the premise stay?
6. **The Go port.** Is this built in Rust first, in Go only, or in both?

## What to check first

Start each of the three Scenarios with the lines moved, a few answers each. Does the narrator still treat the three women as strangers in Chapter 1, and still know Katryn and Octal in Chapter 6? Compare with today's text. Stored calls with an edited prompt are enough, so no engine change is needed. Cap `$0.10`.

## Answer
