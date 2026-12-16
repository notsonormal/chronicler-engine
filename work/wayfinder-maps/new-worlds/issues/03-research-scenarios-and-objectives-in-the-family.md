# Research: how the family handles several starting scenarios and objectives

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

How do SillyTavern, Marinara Engine and popular cards give one card or World several starting scenarios, and how do they give a story or its Characters objectives that push it along? Which of their mechanisms would fit Chronicler's Scenario, Trigger and Character, and which need something Chronicler does not have?

## Context

- Read [the map](../map.md) first, especially the Notes on several Scenarios per World, objectives, cast size and what a Scenario holds today. Words are from `CONTEXT.md`. Chronicler is in the same family as SillyTavern and Marinara Engine (`VISION.md`), and a change may move toward the family.
- **Several starting scenarios.** The owner sees popular cards with many greetings: a first meeting, a later point in a relationship, a good or a bad standing with a Character, or different Characters in each. Cover:
  1. The card format: `alternate_greetings`, and `group_only_greetings` and the other per-greeting fields of Character Card V3, if they exist. Read the spec itself (`https://github.com/kwaroran/character-card-spec-v3` and the V2 spec it extends).
  2. How SillyTavern and Marinara Engine let the player pick a greeting, and whether a greeting can change anything besides the first message: lorebook entries, variables, which Characters join, the scenario field.
  3. How card authors handle the weak point that the whole past of a greeting lives in its text, while the Character definition stays the same. Look for guides on multi-greeting and route cards. chub.ai pages need JavaScript; try its public API (for example `https://api.chub.ai/`) to read the greetings of a few popular scenario or group cards, and say so if it fails.
- **Objectives.** Cover SillyTavern's Objective extension (`https://docs.sillytavern.app/extensions/objective/`, `https://github.com/SillyTavern/Extension-Objective`), and extensions like it: ST-SuperObjective, Story Arc, Smart-Memory's story arcs, and any objective or quest feature in Marinara Engine. For each: where the objective lives, how it reaches the prompt, how often, what decides that a task is done, and whether it has objectives per Character.
- **Then map them onto Chronicler.** Read `data/schemas/world.schema.json`, `data/schemas/character.schema.json` and the Trigger parts of `CONTEXT.md`. Record `git rev-parse HEAD`. For each mechanism, say whether Chronicler can do it today with Scenarios, Triggers and Character files, or what it lacks. Mark each such claim inferred. Do not design the change.
- **Epistemic status.** Mark each claim `known` with its URL and the date read, `inferred` or `guessed`. Quote primary sources: the spec, the docs, the extension code or README.
- **Scope limits.** No change to code or data. No installs. Do not write a Scenario or story text.

## Output

`assets/research-scenarios-and-objectives-in-the-family.md`:

- A summary of five to ten lines.
- Several starting scenarios: the card format, the apps, author practice.
- Objectives: one section for each extension or feature.
- A table: each mechanism, what Chronicler has for it today, and what it lacks.
- Open questions for the owner.
- Sources, each with its URL and the date read.

## Answer

The researcher read the card specs, the SillyTavern and Marinara Engine docs and code, six extensions, GitHub issues and sample chub.ai cards on 2026-12-15. Its context was compacted 21 times, so a recovery pass re-read its whole session in parts and corrected the pack. The repo was read at `bea1830c`, and the recovery pass re-checked it at `39782a3d`.

- **Several openings (known).** A card's extra openings are `alternate_greetings`: extra swipes of the first message. The Character definition and the scenario field stay shared. Character Card V3 adds a lorebook decorator tied to one greeting (`@@is_greeting`), but SillyTavern does not implement it.
- **State set up by a greeting (known).** Authors put the whole situation into the greeting text, add inline instructions, set variables or tag the route (`[Route: X]`). Variables in greetings are fragile: an open SillyTavern bug runs every greeting's `{{setvar}}`. SillyTavern's maintainer turned down a scenario per greeting and doubts the scenario field is needed at all. Real cards have up to 80 greetings.
- **Objectives (known).** Most tools keep one objective tree, arc list or quest list for the whole chat, written and judged by a model: SillyTavern Objective and SuperObjective, Story Arc, Smart-Memory, Marinara's Quest Tracker and Secret Plot.
- **Goals per Character (known; the first pack said none exist).** Marinara Engine's Game mode gives each party member an arc with a goal and a completed flag. Its Secret Plot has an arc for one chosen Character. Smart-Memory's State Ledger keeps a goal per Character. A model writes all of them.
- **How completion is decided (known).** Usually a model judges it: on a schedule, after each reply, or at the end of a session. The rare exception is Marinara's story scripts (unreleased): an objective is done when a flag is true or a number reaches its goal. That is how Chronicler's Triggers already fire.
- **Chronicler today (inferred).** It already has several Scenarios per World, and its Swipe state already holds fired Triggers and meeting counts. A Scenario cannot set that state at the start of a Game, and Chronicler has no objective, arc or goal per Character.
- **Ten open questions for the owner**, among them whether a Scenario may set Characters' starting state, where objectives live, who decides completion, and whether objectives are hidden.

The coordinator read the corrected pack's summary, the corrections list, the Marinara sections and the Chronicler table.

- [the pack](../assets/research-scenarios-and-objectives-in-the-family.md)
- [the recovered findings](../assets/research-scenarios-and-objectives-recovered.md): 54 items, 15 unverified claims, 11 lost leads. The recovery notes for each part are evidence at `~/.local/share/chronicler-evidence/new-worlds/a2-session/recovery/`.
