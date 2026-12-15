# Research: what makes a story or World work for LLM play

Type: research (AFK)
Status: resolved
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

## Answer

Eighteen community guides and docs were read on 2026-12-15; chub.ai itself could not be fetched, because its pages need JavaScript. The repo was read at `62bd9625`.

- **What makes play work (known, the guides agree).** A clear situation, a direction, a live pressure and something to discover. An opening that recaps backstory is weak. Each Character needs wants of its own, not only service to the Persona.
- **Cast size (known).** Models lose track of who is who beyond about two companions in one scene.
- **Adapting fiction (known).** Name the source, write only the gaps and the changes from canon, and never paste wiki text. The model's knowledge helps, but it can pull toward canon or fan versions. Test what the model knows first.
- **Places (known).** The community keeps places as short facts tied to keywords, not as maps with exits. No guide sets a Room count. So how fine Rooms should be is Chronicler's own question.
- **Where guides disagree (known).** Context size, how much fixed plot is good, and what belongs in a scenario field.
- **Draft checklist (recommendation).** Thirteen criteria, from "the premise fits in two sentences" to "the source can be distilled".
- **The two Worlds (inferred).** Death Flag passes on its premise and fails on its opening, its Rooms and its Triggers (it has none). Redmist Estate passes on Character writing and fails on pressure: no goal, no opponent, no clock, and one Trigger, a greeting.
- **Ten open questions for the owner**, among them where pressure lives (prose or Triggers), the cast size the engine can carry, whether short voice examples from a source count as lifting, and what a Region is for.

The coordinator checked three key quotes against their pages (pixi, LLMAdventurersGuide, Sukino-Findings) and the Trigger counts against `data/`.

[the pack](../assets/research-what-makes-a-world-work.md)
