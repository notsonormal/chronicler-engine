# Effort: agent workflow review

Goal: compare the way agents plan and build in this repo with Kun Chen's Infinitary and Matt Pocock's software factory, and change the skills only where a change survives the bitter lesson.

## Where the work lives

- One-off issue [90](../../issues/pending/90-chore-move-live-rules-out-of-the-wiki.md): move live rules out of this wiki (2026-12-14).
- Commits on `main`, 2026-12-14: `8e26201f` (`understanding-ladder` joins the repo skills) and `9aa2eb1e` (the `build` ticket type and the wayfinder changes).
- The comparisons are in the owner's personal research wiki, outside this repo: `~/wiki/comparisons/chronicler-engine-vs-infinitary.md`, `~/wiki/comparisons/chronicler-engine-vs-pocock-software-factory.md`, `~/wiki/concepts/agent-engineering-vocabulary.md` and `~/wiki/concepts/software-factory.md`.

## Turning points

- **2026-12-13 (comparison with Infinitary, at `3f32c5be`).** The repo had the same structures as Infinitary: wayfinder maps as a task graph, `grilling` and `lplan` with Decisions so far, a cheap model to build and a strong one to review. It was stricter, because its records are typed, stored in files and checked by the gate. It lacked the run-time side: nothing computed the frontier across maps, drew the graph or ran loops on a schedule. Against Pocock's software factory, it had all the brakes (the gate, automated review, owner sign-off) and none of the accelerators (triggers, an orchestrator, disposable runners).
- **2026-12-14 (claims checked against the repo, at `1774b1ff`).** Several claims of that comparison did not hold:
  - "17 of 40 maps grill after a build by accident" did not hold. A regex matched prose: [ticket 19 of narrator-modes-and-options](../../_closed/narrator-modes-and-options/issues/19-grill-browser-spec-and-test-organization.md) reads "Blocked by: (none)". Most discovery tickets blocked by a task wait on audits or measurements, as intended. [Ticket 11 of test-suite-lean](../../wayfinder-maps/test-suite-lean/issues/11-grilling-browser-suite-pruning.md) waits on build ticket 08 on purpose.
  - The four tickets at `Status: claimed` since November 2026 were paused HITL prototype or grilling sessions, not crashed workers.
  - `Type:` values had drifted (`task (AFK, decide and do)`, `task (implementation)`), because `scripts/validate_work_records.py` checks only the first word.
  - Three proposals were judged unfit: a TLA+ model of ticket states (a static enum, not a race), a cross-map `frontier.py` (only two open maps were build-included, and they shared test files, not blockers), and A/B tests of skill wording through `scripts/eval/` (it tests the engine's prompts, not coding-agent sessions).
- **2026-12-14 (`understanding-ladder`, `8e26201f`).** The owner raised that `grilling` and `lplan` gave complex choices too little context. He chose to reuse `understanding-ladder` over the first proposal, which pointed the skills at `show-me`. The skill moved from `~/.agents/skills/` into `.agents/skills/`. It lost Rung 4 (explainer videos, which had never triggered) and took in the formats of `show-me`, which was deleted. A document review proposed deep cuts. The owner asked for care with existing skills, so only the new text changed. Rule 1 (follow an explicit format request), the writing rules of Rung 1 and the `show-me` examples stayed.
- **2026-12-14 (wayfinder, `9aa2eb1e`).** The changes were reviewed with the bitter lesson in mind:
  - `## Plan, don't do` was deleted with no replacement. The owner judged a replacement that described the map format too prescriptive.
  - A `build` ticket type joined a narrow `task`. "Build" was already the repo's word ("build tickets" in `chief-of-staff` and `implement-batch`). The owner kept "delivery" as the general idea, not a ticket type.
  - The one-ticket-per-session rule, the 100K-token ticket size and charting step 5 were deleted as context-window workarounds: compaction and fresh subagents do that job. A ticket is now sized so one person can review its result in one pass.
  - A replacement rule ("write each answer before the next ticket") was reverted after review. It repeated step 4 of the skill and conflicted with `implement-batch`, whose coordinator updates `map.md` once per batch.

## Open on 2026-12-14

- Whether one map should hold both discovery and build tickets, or build work should split off where a software factory would cut it.
- Owner rulings with a scope. Rulings tagged "(owner, <date>)", counted on 2026-12-14 at `9aa2eb1e`: 145 in open maps, 156 in closed maps, 34 in one-off issues, 2 in `docs/`, 2 in this wiki, and none in `AGENTS.md`, `CODING_STANDARDS.md` or `VISION.md`.
- Light automation, such as scheduled retros or a run that starts when a build ticket becomes ready. Not discussed further.
