# Grilling: Jerrick and Josie: keep, shrink or cut their side plot

Type: grilling
Status: open
Blocked by: none

## Question

Do Jerrick Stein and his sister Josie stay in The PK Girl World, and in what form? Decide whether Jerrick's mocking at the mall entrance becomes a scene, and whether his card stays. Decide whether Josie and her route stay. Decide the same for the damaged motorcycle and the apology at dinner, which come from him. Decide how far the World may leave the source to stay focused.

## Context

- **On hold (owner, 2026-12-21).** He wants to keep delaying this and has not decided what he wants. Do not raise it again unless he does.
- **Origin (owner, 2026-12-18).** While [Objectives that steer a story](12-grilling-objectives-that-steer-a-story.md) was grilled, the owner said that Jerrick's scene is "a bit of a distraction" and a side plot, but that one of the women depends on him. The owner does not want to change the story, and thinks in terms of the original.
- **What the source gives them (known, [the dossier](../assets/pk-girl-dossier.md)).**
  - Jerrick, "the rich boy", bumps into the player at the mall entrance in chapter 1 and mocks him, with his friends Vin and Gill (T329). When the player knocks at the gate of the Stein estate on day 2 or day 3, he answers and pushes the player out (the source does not fix the chapter). On day 3 he fetches Josie in from the porch (T1774). In chapter 4, he and his friends go down the subway in the plaza (E124). He has no turning point and no score.
  - Josie is one of the eight scored women, with her own ending. She says that she "doesn't play into the main story at all". Her route is the porch, the baseball and the stalker in the plaza and the park on day 3.
- **What the World holds (known, `data/` at `chronicler-engine@2f2479f5`).** Both are keyed cards. Jerrick loads on the key words "Jerrick", "Vin" and "Gill". Neither has a Trigger, and nothing names them early in the story, so neither appeared in the trials.
- **What ticket 12 makes possible.** A keyed Character that the current Objective's direction names gets loaded. So an Objective's direction can bring Jerrick in at the mall without a Trigger. Ticket 12's sketch leaves both of them out until this ticket decides.
- **The motorcycle belongs to this question (owner, 2026-12-21).** In the source, Jerrick and his friends bother the player at the mall and damage his motorcycle, and Laurie repairs it with PK. Two later moments rest on that (known, `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`):
  - Laurie's repair is one of the clues that give away her PK (l.47741).
  - On day 2, Vin and Gill knock during dinner to say sorry, and invite the player to Jerrick's place (l.128573).
- **Our World kept the effects without the cause (known, `data/worlds/the_pk_girl/triggers.json` at `ed71e9b6`).** `cassie_taken` says that the motorcycle "has been sabotaged" and "starts for Laurie's sake", but nothing says who did it. `dinner_knock` never says who knocks, and in a Round-2 Game the narrator invented a siege from it. [Ticket 56](56-build-the-pk-girl-day-2-as-small-scenes.md) deletes `dinner_knock` until this ticket decides.
- **These parts go together (inferred).** If Jerrick stays, the World needs his scene at the mall, the damage, the repair and the apology. If he goes, `cassie_taken` must lose the sabotage too. Laurie's clue can stay without him: an engine that does not catch, and then starts when she touches it.
- **The sabotage is gone (owner, 2026-12-23).** [Ticket 63](63-build-the-pk-girl-kidnapping-comes-sooner.md) removed it from `cassie_taken`. He said that Jerrick will likely not be added, because he would slow the opening down again. The rest of this ticket stays open.
- Use `/grilling`. Words are from `CONTEXT.md`.

## Output

The decision under `## Answer`, and the changes it asks of [Write The PK Girl's Objectives](15-build-write-the-pk-girl-objectives.md) or of the World's cards.
