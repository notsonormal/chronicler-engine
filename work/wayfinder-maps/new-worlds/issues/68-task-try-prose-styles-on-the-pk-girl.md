# Task: try prose styles on The PK Girl

Type: task (AFK)
Status: claimed
Blocked by: —

## Question

Which prose styles can DeepSeek V4.1 Flash keep, do they read clearly differently, and does one of them drag less than today's text?

## Context

- **What a prose style is here.** How a Narration is built: the order and job of its paragraphs, the balance of speech, action and description, and the kind of sentences. The World's Writing style field is something else: it says how this one World sounds, for example "light and quick". (Owner, 2026-12-24: the box is "a bit different" from what he means.) The final name waits for [ticket 69](69-grilling-how-a-world-and-a-game-pick-a-prose-style.md).
- **The goal (owner, 2026-12-24).** Probably, a player can pick a style for a Game. First we must know that the styles are real.
- **Models.** The base is `deepseek-v4.1-flash`. Run the best versions also on GLM 5.3 Flash, to see what the model itself changes.

- **Our own prompt asks for long text (known, `ticket-63/parlor-4`).** The Response Length is "Flexible": under 150 words in a conversation, and "above 150 words" for "scene transitions, travel, or plot developments". The Interactive Fiction preset also tells the narrator to "elaborate" the command. "Order a cone and say hello" gives about 200 words.
- **The check of [ticket 67](67-task-a-check-for-prose-that-drags.md) cannot be the main judge.** It found few faults in today's text, and it cannot see most causes. So this trial compares answers in pairs, and first shows that the pair judge works.

## Stage 1: single turns

1. **Pick 15 stored Narration calls of The PK Girl:** talks, arrivals, action scenes and the mall opening. Take at most 2 from one Game. All use Interactive Fiction, or note where one does not.
2. **Make three versions next to today's prompt.** Each changes one main thing, in positive words:
   - **Short:** only the Response Length changes. Under 100 words, in one to three short paragraphs.
   - **The owner's structure:** the scene and any action, then the dialogue, then a last paragraph only when the scene still needs to move on. With no dialogue, the last paragraph moves the story. The text says which part to leave out when, because one shape in every turn is itself a fault ([ticket 65](65-research-prose-styles-and-turn-structures.md)). The length stays as today.
   - **Sample:** a passage of the source game, at most 500 words, that shows the manner and not the content. The length line stays as today. No scene of the sample may be one of the 15.
   - List each line of today's preset that fights with a version, and what you did with it. [Ticket 69](69-grilling-how-a-world-and-a-game-pick-a-prose-style.md) needs that list.
3. **Show that the pair judge works, before it reads the versions.** The question is which of two answers to the same Input makes the better next turn: the story moves, and no words are wasted. Ask each pair in both orders. A judge who changes its mind with the order gives a tie.
   - **Padded text:** a good passage against the same passage with filler. It must pick the good one in 8 of 10.
   - **Gutted text:** a good passage against a shorter one that lost something that matters. It must pick the full one in 8 of 10. Without this test, a judge that only likes short text looks right.
   - If it fails one of them, change the question once and test on new pairs. If it fails again, stop and report.
4. **Send the calls,** 3 answers for each version and for today's prompt, with DeepSeek V4.1 Flash at low reasoning effort.
5. **Compare each version with today's prompt** in pairs, without labels. Also compare today's prompt with a second set of its own answers, which shows the noise.
6. **A version wins** if it is picked in at least 65 % of the pairs that are not ties, and is ahead in at least 10 of the 15 calls. Fix this before the run.
7. **Nothing else may get worse.** Score the answers with the prompt evals' criteria for person, tense, writing the player's part, skipping ahead and AI prose. Count sentences copied from the sample.
8. **Are the styles real?** Give a judge the description of each version and an answer without a label, and ask which one it follows.

Stop after stage 1 and report.

## Stage 2: long Games (only for a version that wins)

Play the best version and today's prompt for about 30 Messages each, from the opening, with the same blind player. See whether the style is still there at the end, and count the third demand in a row (ticket 67). Then run the best version's single calls on GLM 5.3 Flash too.

Cap for both stages: `$1.00` of paid calls, and at most `$0.60` in stage 1. Keep the evidence in `~/.local/share/chronicler-evidence/new-worlds/prose-styles/`. Text of the source game stays there and out of the repo.

## Done when

The answer says which styles held, which one wins and by how much, and which one The PK Girl should use. If none wins, say so. Then the cause lies elsewhere, for example in the scenes themselves ([ticket 55](55-grilling-rethink-how-a-story-is-steered.md)).

## Not in scope

- A change to the shipped preset or the engine.
- Which Objectives and events the story has.

## Answer
