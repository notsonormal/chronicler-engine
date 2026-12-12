# Research: what works as a mode today, in Chronicler and in the family

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Which settings and features of Chronicler Engine change who writes what, or how the narrator behaves, and which of them does each app of the family call a "mode"?

## Context

- The owner's idea 7 and his questions about it in [the idea list](../assets/ideas.md): does a dialogue-only mode make sense, or is it Interactive Fiction? Which other modes would be useful? What is a mode at all, since the narrator is a mode too? He is not interested in new modes as a topic. He worries about over-engineering, and about how far a model can be controlled in each mode (owner, 2026-12-12).
- In this repo, list each thing that behaves like a mode, with file paths and the commit you read: the Narrator Mode (Novel and Interactive Fiction) and how its prompts differ, Perspective, Tense, the Options setting, Impersonate, Guided Generation, Autoplay, and anything else you find. For each, say who writes the Persona's words, who writes the Persona's acts, who writes the rest, and what changes in the prompt.
- Say where a dialogue-only Input (the player writes only what the Persona says, and the narrator writes what the Persona does) would sit among them.
- In the family (SillyTavern, Marinara Engine, AI Dungeon and others): what each calls a mode, with URLs and dates. AI Dungeon's Do, Say and Story input modes are a known example.
- Where the engine has eval data on how well a model keeps to a Narrator Mode (the prompt-evals map), cite it.
- Do not recommend new modes; ticket 07 decides.

## Output

`work/wayfinder-maps/future-states/assets/research-what-works-as-a-mode.md`. Mark each claim known, inferred or guessed.

## Answer

Report: [research-what-works-as-a-mode.md](../assets/research-what-works-as-a-mode.md). Code read at
`dd8de2b6`; every web page read on 2026-12-12.

- A Mode reaches the model only as the stored System preset plus the Perspective and Tense macros:
  `PromptContext` has no mode field.
- Eleven things behave like a mode here: seven change who writes the Persona's Message, four change
  only what the prompt says.
- A dialogue-only Input sits between Novel and Interactive Fiction. AI Dungeon's Say action already
  splits the Persona's words from the Persona's acts.
- The family puts four things under "mode": an input shape, a kind of chat, a prompt format; only
  Chronicler means a narrator stance.
- Prompt evals never tested Interactive Fiction as a Mode (I10), and the 8 Mode x person x tense
  combinations are a planned trial.
