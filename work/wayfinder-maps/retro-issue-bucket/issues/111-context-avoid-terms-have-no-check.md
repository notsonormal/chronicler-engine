# The *Avoid* terms of `CONTEXT.md` have no check, so only a reviewer finds them

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`CONTEXT.md` lists an *Avoid* line for each term, but no check reads it. Must a Vale rule, generated from those lines, flag an avoided term in the docs and in the generated diagram pages?

## Context

Source: `/retro` 2026-11-09, the session of statechart-models ticket 14 and its `/simple-after-plan` pass, with its subagent sessions (comment fixer `f4d7c890`, document review `20490787`, Standards review `383723c2`, Spec review `e2e6cad4`).

- **known** The document review found about 10 term breaches in the diagram views of ticket 14: "run" alone for an Autoplay run (`CONTEXT.md`: *Avoid* "Run (alone)"), the lane "You" for the player, and "analysis call" for the Quantifier call. I fixed them by hand in five `.view.mjs` files and wrote the 13 pages again (about 90 s each time).
- **known** `styles/Chronicler/` holds ForumLinks, FutureTense, ParagraphLength, PastDeletion, Semicolon and SentenceLength. None reads `CONTEXT.md`.
- **known** `scripts/vale_lint.py` (`GENERATED_DIRS`) skips `docs/diataxis/reference/diagrams/` entirely, because a label built by a view can break the sentence rules. A term rule would still apply there.
- **inferred** Some *Avoid* entries are context words ("character" in lower case, "run" alone), so a plain substitution rule gives false hits. A rule for the capitalised or exact forms only is safer.

## Options to decide

- **A.** A script turns the *Avoid* lines into `styles/Chronicler/Terms.yml` (a Vale `substitution` rule at warning level). `vale_lint.py` runs only that rule on the generated pages.
- **B.** A line in `/document-review`: check each term against `CONTEXT.md` *Avoid*. No tool.
- **C.** Nothing: the document review found them.

## More evidence (2026-11-23)

Source: `/retro` 2026-11-23 of [Share the retry of the Agent calls and keep the cause of a refused answer](../../../_closed/long-term-memory-and-state/issues/20-retry-frame-and-refusal-cause.md). Build `9865e974`, Standards review `421d5716`, document review `e0035f74`.

- **known** The build named a method `LlmCallRecorder::complete_read_with_retry`. **Retry** is a glossary term with another meaning (`CONTEXT.md:73`, a new Swipe of the last Message). The word came from the ticket text: its title, "One retry frame" and "retry rules". The Standards review caught it as Mysterious Name.
- **known** The ticket's other words, "frame", "reader" and "call record", reached `agent_system.md`. The document review caught them ("call record" is not a glossary term; `CONTEXT.md` says "LLM message").
- **inferred** This is a glossary term used for another concept, not an *Avoid* synonym, so options A and B would not catch it. The term entered through a `work/` ticket, which no term check reads. Both reviews caught their case.

## More evidence (2026-11-28)

Source: `/retro` 2026-11-28, chief-of-staff session of the unclebob-quality-tools map. Task 09 added `AgentScene` and `scene_prompt.rs`. "Scene" is an *Avoid* term of **Characters present** in `CONTEXT.md`. Two per-ticket reviews passed it; only the final standards reviewer (session `816d8eda-…`) found it, and a rename round (`AgentRoomContext`, `room_context.rs`) followed.

## More evidence (2026-12-09)

Source: `/retro` 2026-12-09 of the follow-ups branch (issues 67, 69, 70, 71), document review on `followups`.

- **known** The coordinator wrote the Narrator Mode sentences into the plan of issue 70: "The narrator plays the World and every other Character" and "You give short commands". The build copied them into `NarratorMode::description`, a spec, two tests and `CONTEXT.md`. The document review caught both: a Persona is never a Character (`CONTEXT.md`, Persona, *Avoid*), and "Command (alone)" is an *Avoid* term of Action.
- **inferred** Option A would have flagged "commands" in the spec and in `CONTEXT.md` itself at the first `--no-browser` run. "every other Character" is a meaning error, not a term, and only a review finds it.

## More evidence (2026-12-12)

Source: `/retro` 2026-12-12 of prompt-evals ticket 08, coordinator session `01a25c6f`.

- **known** The coordinator wrote a checker contract into prompt-evals ticket 08 with the fields `mode`, `person` and `agent`. `CONTEXT.md` names the concepts Narrator Mode and Role, and lists "Agent (for the Narrator)" under Role's *Avoid*. Two agents then built against the contract. The Standards review of ticket 08 found the words; the rename waits for the merge of tickets 07 and 08, because a parallel agent depends on the names.
- **inferred** A check that runs on a ticket file when it is written would have caught `agent` before two agents copied it. `mode` and `person` are not *Avoid* terms, so only a review finds them.

## More evidence (2026-12-13, `turn-flow` ticket 06, session `01a26c72`)

Source: `/retro` 2026-12-13 of `turn-flow` ticket `06`, build `01a26f7c-6548`, document review `01a26fbb-799d`, Standards review `01a27076-92f1`.

- **known** The deprecated term **Turn** (`CONTEXT.md:214`, *"Don't use"*) entered via the build ticket (`PendingTurn`, `"turn"`) and spread to 66 hits across Rust (`PendingTurn`, `PendingTurnView`, `NarratedTurn`), DOM/CSS (`#pending-turn`, `.pending-turn*`), JS (`storyLogShowsPendingTurn`), the browser test filename (`turn_lifecycle.rs`), the TLA+ invariant (`TurnSavedWhole`), and spec headings, even though `CONTEXT.md:155` named the concept **Pending row**.
- **known** `PendingRowView.placeholder` and `.pending-row-placeholder` also reused the *Avoid* word `"placeholder message"` of `Pending row`.
- **known** Only `/document-review` and Standards review caught both, forcing a full cross-layer rename and another `/verify-gate` + diagram run.
- **inferred** Any automated term check under option A should cover **Deprecated Terms** as well as `_Avoid_` lines, and ideally run on `work/` tickets when written.

## More evidence (2026-12-14, `turn-flow` batch build, session `df86d919`)

Source: `/retro` 2026-12-14 of `turn-flow/integration` (`df86d919`, tickets 05+07 `b79d50ad`, final document review `9487806d`, fix commit `b27d30e4`).

- **known** `CONTEXT.md:164,190` lists `_Avoid_: Phase`. `"active-phase"`, `"active phase"`, `"post-Quantifier phase"`, and `"lock phases"` entered `docs/specs/{actions,autoplay,browser_autoplay,browser_dashboard}.md`, `docs/diataxis/{explanation/storage_design,reference/game_flow,reference/frontend/dashboard}.md`, `docs/diataxis/reference/diagrams/config_selection.md`, and `.agents/skills/verify-gate/{SKILL.md,diagrams/scenarios.mjs}`.
- **known** All of them passed slice reviews and `build.py vale` until final `/document-review` (`9487806d`) caught them, requiring a cross-tree sweep and full diagram regeneration (`b27d30e4`).
