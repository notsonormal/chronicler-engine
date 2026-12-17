# Map: optional game rules, and the ideas from issue 75

Labels: wayfinder:map
Status: open

## Destination

The owner has approved a design for optional game rules: facts, Triggers that ask a question, endings, and a setup chosen at Game start. Offline trials back the design, and it comes with build tickets. Every promising idea from issue 75 also has a recorded outcome: part of this design, its own research ticket on this map, or parked with the event that would bring it back.

## Notes

- **A test case: The PK Girl (owner, 2026-12-16).** [The PK Girl World](../new-worlds/issues/07-grilling-the-shape-of-the-pk-girl-world.md) has eight relationship routes. In the source, each woman has a score out of 60, and 40 or more at the end gives her ending ([the dossier](../new-worlds/assets/pk-girl-dossier.md), section 3). The World first carries the routes in text only. It is a case for this map's relationship meters and endings.
- **Origin (owner, 2026-12-10 to 2026-12-12).** [Explore new uses of the Quantifier and of fast decision calls](../../issues/closed/75-task-explore-new-uses-of-the-quantifier-and-fast-decisions.md) (issue 75) produced [the options report](../../issues/assets/75-quantifier-and-fast-decisions/options.md): 110 options in 11 groups, 8 building blocks and 12 questions. The report is this map's main source. Cite options by their ids (A4, B2, K2 and so on).
- **The owner's view of game rules (owner, 2026-12-12).** He did not see Redmist Estate as a murder mystery, and most stories will not be mysteries. Rules and endings to work towards could make a story more interesting, for example a dating system or good and bad endings. The rules could be written into the World, or made when a Game starts (for example, the engine picks the murderer). "An LLM is an LLM", so how far this can go is open. That is why the map tests the ideas before it designs them. Whether a decision may change the story depends on which Triggers and endings turn out to be possible and useful.
- **Rules are optional (owner, 2026-12-12).** A World without rules plays exactly as it does today. The engine must still work with no decision model set.
- **Parked is not dropped (owner, 2026-12-12).** Many ideas are worth keeping, and some are worth researching even if no build is planned. A parked idea keeps a line under Not yet specified or in a ticket's answer, with its reason and the event that would bring it back.
- **Text and state.** Today the story text always wins: the Quantifier follows the Narration. The owner has no view yet on whether the state should ever win, because the Game state is still small (2026-12-12).
- **Known facts at charting (`365f43c4`).**
  - A Trigger requirement compares a number of visits of one Character (`src/domain/model/trigger.rs`). Redmist has one Trigger. `death_flag` has none.
  - The Quantifier runs at reasoning "low" since `7e3de527` (2026-12-11).
  - Jev, a decision model on OpenCode Go, answers typed questions in a median of 0.24 s. Its request shape, its endpoint and three traps (user agent, session header, cost field) are in [jev.md](../../_closed/prompt-evals/assets/jev.md).
  - Stored Narrations to test questions on: the prompt-evals evidence under `~/.local/share/chronicler-evidence/prompt-evals/` (`ticket-01/`, `ticket-12/`).
- **Related work on other maps.** [Jev in the Quantifier](../jev-quantifier/map.md) owns the Jev Quantifier and the Connection for decision models (2026-12-14); [Prompt evals](../../_closed/prompt-evals/map.md) owns the judges. [Long-term memory and state](../../_closed/long-term-memory-and-state/map.md) owns the memory entries. Its rule that a new kind of state needs a trial fault first applies to that map only (owner, 2026-12-12).
- **Evidence rules.** Mark each claim known, inferred or guessed. A known claim cites a path at a recorded commit, or a measurement. Model calls go through scripts in the map's evidence folder `~/.local/share/chronicler-evidence/game-rules/`. Packs go to `assets/`.
- **Skills.** `grilling` and `domain-modeling` for the HITL tickets. New words go into `CONTEXT.md` only when a design ticket settles them.

## Decisions so far

<!-- one line per closed ticket: [title](link) — gist -->

## Not yet specified

- **The Connection for decision models** (building block 1). [Jev in the Quantifier](../jev-quantifier/map.md) designs and builds it (owner, 2026-12-14); this map uses it for its rules.
- **One format for "when" and "then"** (building block 5): Trigger requirements, endings, meters and locked Rooms over named facts and questions. It waits for the trials, which show which conditions authors need.
- **A setup chosen at Game start**, for example the engine picks the culprit, and how the rules and the narrator use a hidden fact.
- **What happens when a check is wrong.** About 4 % of Jev's answers change when the same question is asked again, and errors add up over a long Game. The repair path (Retry, a state panel with a hand edit, a second model's vote) waits for the error rates of the trials.
- **What the player sees of the state.** Meters, a casebook, or nothing. A setting of the Narrator Mode, the World or the player.
- **What the narrator sees of the state** (building block 6).
- **The other ideas of the report** that ticket 01 neither takes into the design nor parks.

## Out of scope

- **The Jev Quantifier.** It is on [Jev in the Quantifier](../jev-quantifier/map.md), which has been on hold since 2026-12-15. The first measurement is on the closed [Prompt evals](../../_closed/prompt-evals/map.md) map.
- **A corrector that rewrites a Narration after it is written.** It is about story quality, not rules: [An agent that corrects a Narration after it is written](../../issues/closed/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md).
- **Building.** This map plans. The build tickets it ends with run after it.
