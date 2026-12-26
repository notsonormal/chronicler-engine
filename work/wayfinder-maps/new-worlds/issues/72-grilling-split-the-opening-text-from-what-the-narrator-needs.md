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

## The first check (known, 2026-12-24)

Each Scenario got two Inputs, with 3 answers for each of three forms, on DeepSeek V4.1 Flash. It cost $0.02. The new player texts of Chapters 3 and 6 have a recap.

| What the narrator should know | Today | New player text and premise | New player text alone |
|---|---|---|---|
| Chapter 6: names Octal as someone from R.O.S.A. | 3/3 | 3/3 | 0/3 |
| Chapter 6: names Katryn | 3/3 | 3/3 | 2/3 |
| Chapter 3: tells the rescue with the helicopter | 1/3 | 3/3 | 3/3 |
| Chapter 1: the women treat the player as a stranger | 6/6 | 6/6 | 6/6 |

- **Chapter 6 needs the premise.** Without it, nobody remembers Octal.
- **Chapter 1 does not.** The first Objective is enough, so its line can go.
- **The recap also helps the narrator.** Today's Chapter 3 text never says how Cassie was taken. One answer invented a van, and another left Laurie out of the rescue.
- **Limits:** few answers, one reader who knew the forms, and only the first turn. No stored call starts at Chapter 6, so its request was put together from a Chapter 3 call and the World files.
- **Evidence:** `~/.local/share/chronicler-evidence/new-worlds/start-premise/` (`run.py` holds the new texts, and `answers.json`).

**A trap for the build (known, `src/domain/model/utils/opening.rs`).** The engine loads the card of each Character whom the opening text names. When the names move to the premise, the engine must look for names there too. If it does not, Octal and Katryn lose their cards at the start of Chapter 6. The check gave all forms the same cards.

## Answer

### 2026-12-24 — build it in Go, after the catch-up

The owner prefers the Go version, and asked whether to wait. The Go port still copies Rust: slice 49 is in work, and 50 to 53 are open. Its `main` cannot take the branch before 52 is done. [Go-port ticket 28](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md) also says that no Rust code or spec changes first. So the build waits for the end of the catch-up, and only the design goes on now.
