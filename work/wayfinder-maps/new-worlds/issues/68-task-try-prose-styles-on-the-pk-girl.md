# Task: try prose styles on The PK Girl

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Which prose styles can DeepSeek V4.1 Flash keep, do they read clearly differently, and does one of them drag less than today's text?

## Context

- **What a prose style is here.** How a Narration is built: the order and job of its paragraphs, the balance of speech, action and description, and the kind of sentences. The World's Writing style field is something else: it says how this one World sounds, for example "light and quick". (Owner, 2026-12-24: the box is "a bit different" from what he means.) The final name waits for [ticket 69](69-grilling-how-a-world-and-a-game-pick-a-prose-style.md).
- **The goal (owner, 2026-12-24).** Probably, a player can pick a style for a Game. First we must know that the styles are real.
- **Models.** The base is `deepseek-v4.1-flash`. Run the best versions also on GLM 5.3 Flash, to see what the model itself changes.

- **Our own prompt asks for long text (known, `ticket-63/parlor-4`).** The Response Length is "Flexible": under 150 words in a conversation, and "above 150 words" for "scene transitions, travel, or plot developments". "Order a cone and say hello" gives about 200 words.
- **The narrator must go on elaborating the Input (owner, 2026-12-24).** A short command or an Option needs it. No version removes that line.
- **Where the player got bored (owner, 2026-12-24):** "basically the start", in the version before the faster kidnapping. Nobody has played the new start since. So the slow start may already be fixed, and the trial is about the reading itself.
- **People do not read each message in full (owner, 2026-12-24).** He wants text that is easy to scan. With the description first, a player can skim it and read the rest when it is needed. He asks whether this treats the symptom and not the cause.
- **Marinara's "Flexible" is much shorter in a talk (known, `default-preset.json` at `c917bd8`).** Its choice says: "default to one dialogue line; optionally, you may add a tag, thought, or brief voiced narration, then stop to allow back-and-forth dialogue (10-50 words)". Ours says "under 150 words". For scenes that move on, both say "above 150 words".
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

## Stage 1b: two more versions, with the same judge and the same win limits

Stage 1 had sent its calls before the owner's answers came. So these run after it, against the stored answers of today's prompt. Write both texts before you read the scores of stage 1.

1. **Marinara's Flexible:** only the Response Length changes, to the meaning of Marinara's text. In a talk, one line of speech and a short beat, 10 to 50 words, and longer only when something happens. The line that tells the narrator to elaborate the Input stays, so a talk also needs room for the player's own words.
2. **Easy to scan:** things are told in the order in which they happen. A short description comes first, when the scene needs one. An event starts a paragraph of its own, at the moment when it happens, and never stands in the middle of a description. Each speaker has a paragraph of his or her own that starts with the speech. The text does not announce at the start what is about to happen: that is a rule for reports, and it spoils a story (owner, 2026-12-24).
3. **The skim test, for all versions and for today's prompt.** Cut each answer to what a skimming player sees: the first sentence of each paragraph, and all speech. Ask a judge what happened and what the player can answer to, once from the cut text and once from the whole text. A version is easy to scan when the two agree. First show that the test works: move the key fact of 10 passages into the middle of a paragraph, and it must notice at least 8.

One conflict to report on: a fixed layout helps a reader who skims, and [ticket 65](65-research-prose-styles-and-turn-structures.md) says that one shape in every turn drags. The long Games of stage 2 can show which one matters more.

## Stage 2: long Games (only for a version that wins)

Play the best version and today's prompt for about 30 Messages each, from the opening, with the same blind player. See whether the style is still there at the end, and count the third demand in a row (ticket 67). Then run the best version's single calls on GLM 5.3 Flash too.

Cap for both stages: `$1.00` of paid calls, and at most `$0.60` in stage 1. Keep the evidence in `~/.local/share/chronicler-evidence/new-worlds/prose-styles/`. Text of the source game stays there and out of the repo.

## Done when

The answer says which styles held, which one wins and by how much, and which one The PK Girl should use. If none wins, say so. Then the cause lies elsewhere, for example in the scenes themselves ([ticket 55](55-grilling-rethink-how-a-story-is-steered.md)).

## Not in scope

- A change to the shipped preset or the engine.
- Which Objectives and events the story has.

## Answer

[The report](../assets/prose-styles-trial.md) (2026-12-24). It cost $0.68. Stage 2 was not run, because no version won.

- **DeepSeek V4.1 Flash does not keep a prose style from an instruction (known for these versions).** The sample passage left no trace. The owner's structure shows a little: 60 % of the pairs, and today's prompt against itself has 48 %. The layout for easy scanning was not followed. A judge named the right style in 41 % of the answers, and chance is 25 %.
- **The length is what an instruction can change (known).** "Under 100 words, in one to three short paragraphs" takes the median from 185 words to 83. The score for AI prose goes from 0.78 to 0.55, and no other fault count went up.
- **We do not know if short is better to play.** The pair judge leans to the longer text, also between two answers to the same prompt. A second reader had 6 to 6. Only a person who plays can say.
- **Recommended:** the owner plays the new opening with short Narrations. No style picker is built until a style is real ([ticket 69](69-grilling-how-a-world-and-a-game-pick-a-prose-style.md)).
