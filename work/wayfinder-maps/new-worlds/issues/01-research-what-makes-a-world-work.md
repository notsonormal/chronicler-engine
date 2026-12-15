# Research: what makes a story or World work for LLM play

Type: research (AFK)
Status: open
Blocked by: —

## Question

What do the people who make and play LLM roleplay and adventure content say makes a World or a scenario fun to play, and what makes one fail? How do they build content with many Characters and a setting, as opposed to a card for one Character, and how do they adapt existing fiction?

## Context

- Read [the map](../map.md) first, especially its Notes. Chronicler's words are in `CONTEXT.md`: World, Scenario, Room, Character, Persona, Trigger, Narrator Mode, Autoplay. A Region is a group of Rooms on a World's map (`src/domain/model/map.rs`); `CONTEXT.md` does not define it yet.
- **Start from the owner's links.** `https://rentry.co/LLMAdventurersGuide`, `https://chatbots.neocities.org/`, `https://rentry.org/Sukino-Guides#demystifying-the-context-or-common-botmaking-misconceptions`, `https://rentry.org/Sukino-Findings`, `https://rentry.org/lunarFrogs`, and `https://chub.ai/`. For chub.ai, look at how scenario, world and group cards and lorebooks are built, and how popular ones are described. Do not judge single-Character cards. Follow the links that these pages themselves recommend when they bear on the question. These guides are the primary source of community practice, so quote them, not summaries of them.
- **Topics to cover**, each as a section:
  1. What makes a scenario or World fun or dull to play: goal, conflict, pressure, secrets, the opening, the size of the cast.
  2. Group, world and scenario content against single-Character cards: what changes, and what breaks.
  3. Adapting existing fiction (fan fiction): what works, what fails, how much the model's knowledge of the source helps or pulls toward canon.
  4. Places: how much location structure people use, how fine it is, and whether they find it useful.
  5. Misconceptions the guides name about context and card writing that bear on how a World should be written.
- **Then map the findings onto Chronicler.** For each finding, say which part of a World it bears on (World description, Scenario, Room, Region, Character, Trigger). Write a draft checklist of criteria for judging a World or a source, labelled as a recommendation.
- **Judge the two current Worlds against that checklist.** Read `data/worlds/` and `data/characters/` (Death Flag and Redmist Estate). Record `git rev-parse HEAD`. Mark each verdict as inferred.
- **Epistemic status.** Mark each claim `known` with its URL and the date read, `inferred` or `guessed`. A claim with no source does not go in the pack. Say where guides disagree.
- **Scope limits.** No change to code or data. Do not write a World or a pitch. Do not generate story text.

## Output

`assets/research-what-makes-a-world-work.md`:

- A summary of five to ten lines.
- One section for each topic, with quotes and sources.
- The findings mapped onto the parts of a World.
- The draft checklist.
- The two current Worlds against the checklist.
- Open questions for the owner.
- Sources, each with its URL and the date read.
