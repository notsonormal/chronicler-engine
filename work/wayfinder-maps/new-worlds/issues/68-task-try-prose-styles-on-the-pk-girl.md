# Task: try prose styles on The PK Girl

Type: task (AFK)
Status: open
Blocked by: [67](67-task-a-check-for-prose-that-drags.md)

## Question

Which prose styles can DeepSeek V4.1 Flash keep, do they read clearly differently, and does one of them drag less than today's text?

## Context

- **What a prose style is here.** How a Narration is built: the order and job of its paragraphs, the balance of speech, action and description, and the kind of sentences. The World's Writing style field is something else: it says how this one World sounds, for example "light and quick". (Owner, 2026-12-24: the box is "a bit different" from what he means.) The final name waits for [ticket 69](69-grilling-how-a-world-and-a-game-pick-a-prose-style.md).
- **The goal (owner, 2026-12-24).** Probably, a player can pick a style for a Game. First we must know that the styles are real.
- **Models.** The base is `deepseek-v4.1-flash`. Run the best versions also on GLM 5.3 Flash, to see what the model itself changes.

## What to do

1. **Write three or four styles** from tickets 65 and 66. One is the owner's structure: the scene and any action, then dialogue, then a last paragraph only when it is needed. One is shorter and has more speech. One uses a sample passage of the source game, of 500 words at most, and says that it shows the manner and not the content. Count the sentences that an answer copies from it. Replace one if the research has a better candidate. Write each as one text, in positive words. No style fixes one shape for every turn, because [ticket 65](65-research-prose-styles-and-turn-structures.md) names that as a cause of dragging: a style says which shape fits a talk, an arrival or a fight.
   - **Test the length alone first:** today's preset with at most two short paragraphs. If that brings most of the gain, the styles matter less than we think.
2. **Remove the lines of the narrator preset that fight with a style,** in the trial version only, and list them. Ticket 69 needs that list.
3. **Single turns.** Send about 15 stored Narration calls of The PK Girl again with each style and with today's preset, 3 answers each. Take talks, arrivals, action scenes and the mall opening. Score them with the check of ticket 67 and with the criteria of the prompt evals, so that nothing else gets worse.
4. **Do they differ?** Give a judge pairs of answers without labels, and ask which style each one follows. If it cannot tell, the styles are not real.
5. **A long Game.** Play the best two styles and today's preset for about 30 Messages each, from the opening, with the same player. See whether the style is still there at the end.

Cap `$1.00` of paid calls. Keep the evidence in `~/.local/share/chronicler-evidence/new-worlds/prose-styles/`.

## Done when

The answer says which styles held, which drag less and by how much, and which one The PK Girl should use. If none beats today's text by more than the spread between repeats, say so. Then the cause lies elsewhere, for example in the scenes themselves ([ticket 55](55-grilling-rethink-how-a-story-is-steered.md)).

## Not in scope

- A change to the shipped preset or the engine.
- Which Objectives and events the story has.

## Answer
