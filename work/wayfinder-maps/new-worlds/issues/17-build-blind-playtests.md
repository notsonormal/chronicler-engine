# Build: blind playtests with play styles

Type: build (AFK)
Status: open
Blocked by:
Plan review: not yet.

## Question

Build a playtest that a model plays blind. The player sees only what a person sees on the Game tab, and types an Action as a person would. Each run follows one play style. Several runs go at the same time, and their records are kept for judges to read.

## Context

- **Origin (owner, 2026-12-18).** Autoplay is not a fair player. Its Impersonate call runs inside the engine and reads the same prompt material as the narrator, so it can know what a person cannot. A blind player reads the story, reacts to it, and types what it thinks is a reasonable move in a game. The owner wants this with several play styles, run on a cheap model such as DeepSeek, several at once, with the results stored and judged.
- **Play styles, not Personas.** The Persona is the man in the story, and the narrator writes him too. A play style belongs to the player, so it is a brief for the blind player and never a card. The owner named three:
  - **Active:** follows the hooks, wants the story to move, and is happy to try things.
  - **Passive:** reacts to what happens and follows when pulled, but does not go looking.
  - **Chaotic:** does the opposite of what the story wants and tests how far it bends.
- **The pull is the World's choice (owner, 2026-12-18).** A story-led World such as The PK Girl should pull the player back to its story. A free World, closer to Skyrim, only sets up a place and its Characters. The engine supports both, and the World data tunes the pull. So a playtest measures a World against its own aim. It does not measure the engine against one fixed balance.
- **What exists (known, `chronicler-engine@a312fe4a`).**
  - `scripts/trial.py` makes a Game from a setup and drives it with `POST /autoplay`. It reads the probe database directly and writes a reading pack (`story.json`, `pack.md`, `calls.jsonl`, `summary.json`).
  - A person plays through `POST /action` (`docs/diataxis/reference/frontend/http_routes.md`, section Action), and the Game tab gets its parts from `GET /screen`.
  - `scripts/eval/` holds a provider client (`provider.py`), LLM judges (`checkers/_llm_judge.py`, `rubrics/`) and scoring. A judge here reads a stored story.
- **What the blind player must not see.** The World files, the cards, the lore, the Objectives, the Quantifier and the debug view. It sees the Messages and the Options as the screen shows them, and the Room and the portraits that the sidebar shows.

## To settle in the build (with the owner where it is a choice)

- How the player reads the screen: the `GET /screen` parts as text, or the story Messages through another read path that holds no more than the screen shows.
- The brief of each style, and how much of the story so far the player keeps (its own memory, not the engine's).
- Whether the player may pick an Option, as a person can.
- What a run records beyond the trial pack: a short playtester note every few turns ("lost here", "forced here", "fun here"), the stretches with no progress, the times the story overrode the Action, and each Objective's done Message when the World has Objectives (ticket 15).
- How many runs go at once. Each run needs its own probe server and database, as `trial.py` does.
- How judges read the stored runs, reusing `scripts/eval/` where it fits.
- The cost of a run against an Autoplay run of the same length.

## Not in scope

A browser playtest. An agent in a browser costs much more and adds only a check of the screen itself. Run one by hand now and then with `/chronicler-ui-investigator`.

## Done when

- One command runs a blind playtest of one World, one Scenario and one play style on its own probe server, and writes a reading pack beside the trial packs.
- The three styles exist as briefs.
- Two or more runs can go at the same time.
- A test shows that the player's model call holds nothing from the World files beyond the screen text.
- The owner approved the paid runs before they ran.
