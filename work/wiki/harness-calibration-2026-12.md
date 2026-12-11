# Harness calibration after "Unhobbling agent harnesses", 2026-12

On 2026-12-10 the owner asked what the Anthropic post [Unhobbling agent harnesses](https://claude.dev/blog/unhobbling-agent-harnesses/) adds to the [agent-text audit](audits.md#agent-text-audit). This page records the answer and the two studies it started.

## What the agent-text audit had already covered

On 2026-12-10, at `a4b4dc5c`, the root `AGENTS.md`, `.pi/APPEND_SYSTEM.md` and the repo skills held no boosters and no reasoning scaffolds. The only hits were in the third-party `impeccable` skill. The audit's trial could not see delegation, skills or review steps (its `RESULTS.md`).

## Points the owner did not take up (2026-12-10)

- The roles in `.pi/agents/` pick a model and tools, with no persona prompt. The owner reads them as model routing, not the fixed specialist teams that the post warns about. The delegation point was withdrawn.
- The retro cadence of `chief-of-staff` (one in five subagent sessions) and `simple-after-plan` (every session of a build) differ by context. That is not a conflict.
- The after-build skills list what must be done, not a strict order. The owner agrees that newer models may not need every step, and he has not cut any yet.
- A subagent reports to a supervisor, so it is only partly an "unattended run" in the post's sense. A test line went into two briefs on 2026-12-10: "list any environment problem you hit, even one you worked around".

## The two studies

- [Issue 72](../issues/closed/72-task-measure-what-each-after-build-review-finds.md), what each after-build check step finds that no other step finds. Report of 2026-12-10: [REPORT.md](../issues/assets/72-review-yield/REPORT.md).
- [Issue 73](../issues/closed/73-task-inventory-the-rules-in-the-engine-prompts.md), the rules in the engine's own prompts. Inventory at `a4b4dc5c`: [inventory.md](../issues/assets/73-prompt-rule-inventory/inventory.md). The engine's models (DeepSeek V4.1 Flash, Gemma 4, GLM 5.3 Flash in trials) are not the models the post measured, and the DeepSeek Connections set `reasoning_effort: none`. So the inventory feeds a trial, not a cut.

## Decisions, 2026-12-10

- From issue 72: `/code-review` (mostly its Spec reviewer) and the document review found almost all the findings that no other step found, over 19 runs read in full. The owner removed the `/antipattern-checker` step from `chronicler-after-plan-workflow-plus-review`. The skill stays as a lens that `/code-review` and `thermo-nuclear-code-quality-review` load. He kept the plan check (step 1), the comment fixer, the mutation run of the plus-review skill, and `chronicler-after-plan-workflow`.
- The study's weights did not fit the comment fixer: it does a cleanup, not a search for defects. Its damage (reason comments deleted in 4 of 18 runs, marker lines in 1) was caught each time by the lead or the gate. Retro ticket 146 tracks it.
- From issue 73: the Narrator style block is Marinara's Universal Preset of May 2026, and Marinara has rewritten it twice since (the comment of 2026-12-10 in issue 73 has the commits). The owner asked for two trials on a separate branch: a measured Quantifier trial of groups G2 and G3, and a reading pack that compares whole rewrites of the Narrator style block. The length rule waits for his decision.
- 2026-12-10, later: the follow-ups of issues 73 and 74, issue 65 and retro ticket 157 moved to the map [Prompt evals](../wayfinder-maps/prompt-evals/map.md). It builds a kept eval loop that sends stored calls again with a prompt version, and tries the prompt questions of this session with it.
- 2026-12-10, plan review of that map: the issue 73 trial report said the Quantifier's answer "has no way to say off the map". That was wrong. As of `39418d10`, `attempt_movement` in `src/domain/model/utils/game_rules.rs` makes a new Room for any destination that is not a map Room id. The Quantifier does not use it, probably because its prompt lists only map Rooms (inferred). Corrections went into issue 73 and its trial report.
- 2026-12-10, the owner on how prompt evals judge prose: the point of the evals is a set of criteria that a judge applies, so the owner does not read blocks of text to pick a version. AI readers find the failure modes, and the owner agrees the criteria list. The map was restructured that day into three tracks and 11 tickets (`08f6d67c`), with a graph in its Notes; the HITL tag marks where the owner is needed.
- 2026-12-10, providers (owner): no model goes through OpenRouter, except TypeSafe's Jev decision model, which runs on OpenCode Go first and on OpenRouter only as a fallback. As of `08f6d67c`, `.pi/agents/` has two new cheap judge roles: `judge-haiku` (Claude Haiku 5.5, thinking `xhigh`) and `judge-hy4-flash` (Hy4 Flash on OpenCode Go, thinking `max`).
