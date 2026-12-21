# Build: the Objective call

Type: build (AFK)
Status: resolved
Blocked by: [27](27-build-options-read-the-narrators-story.md), [32](32-build-objectives-with-needs.md)

## Question

Add one engine call after each Narration that asks whether the outcome of each Objective has happened. It reads the narrator's story, runs at the same time as the Quantifier, and quotes the sentence that shows each outcome. This is build 2 of [the whole design](../assets/how-a-story-moves-on-design.md), section 5.

## Context

- **Decisions of [ticket 21](21-grilling-how-a-story-moves-on.md)** that this ticket builds: 29 (its own call, at the same time as the Quantifier, its own preset), 30 (the call's own instructions first, the question after the history), 32 (a "done when" is one plain sentence), 33 (a "yes" quotes the sentence, and the quote never drops the "yes"), 34 (only this call and Options read the narrator's text, the Quantifier keeps its 4 entries), 40 (an ended Objective stays ended) and 43 (ask about every Objective that has not ended).
- **The evidence (known).** In [ticket 24](24-task-check-split-parts-and-the-full-story-on-stored-runs.md), the question with the narrator's text was right on 245 of 245 clear cases of "Cassie is free.", with no wrong "yes" before the kidnapping. With the last 4 entries, it found 17 of 70 done labels (ticket 22).
- **[Ticket 27](27-build-options-read-the-narrators-story.md)** builds Options over the narrator's prompt path. This call uses the same path.
- **[Ticket 32](32-build-objectives-with-needs.md)** leaves a seam: an apply takes a list of Objective keys that are done. This call fills it.
- **The branch.** Build on a branch from `new-worlds/integration`, and merge back into it.

## What already exists (known, `main` at `30231fd3`, to check again after tickets 27 and 32)

- **The order of a Job.** `generate` (`src/application/pipeline/job.rs:373-424`) runs, one after the other: the Room check, the story memory write, the narration, the save of the text, `analyse` (the Quantifier, `job.rs:914-936`), and `update_state` (`job.rs:939-960`, which calls `game_rules::apply`). The calls are blocking, and the whole Job runs inside `tokio::task::spawn_blocking` (`job.rs:232`). `std::thread::scope` is one known way to run two blocking calls at once (inferred, not tried). `job_tests.rs:678` already uses it in a test.
- **The agents.** `AgentRunner` (`src/application/agents/runner.rs:12-50`) holds one `after_narration` agent (the Quantifier) and one `end_of_job` agent (Options). `Role` (`src/domain/model/agent.rs:20-52`), `CallKind` (`src/domain/model/llm_message.rs:14-29`), `Step` (`src/domain/model/state/generation_status.rs`), the connection slots (`src/domain/model/settings.rs:591-680`), `PresetType` (`src/domain/model/prompt_preset.rs:14-20`) and the role rows of the Settings page (`src/adapters/driving/http/builders/headers.rs:11-36`) list each call.
- **Impersonate.** `analyse` gives the Quantifier no Objective after an Impersonate (`job.rs:927-929`). Only a Narration adds to the count (`game_rules.rs:73-75`). An event Narration and a Retrigger ask the "done" question today (`docs/diataxis/reference/narrative/narration_system.md:68-80`).
- **A failed reading.** The Quantifier reads only JSON `true` as "done", and a failed or refused call reads as "not done" (`docs/diataxis/explanation/agent_system_design.md:46-52`).
- **The eval tools** replay the stored "done" question: `scripts/eval/objective_request.py`, `done_answer.py`, `full_story.py`, `quantifier.py`, `request_staleness.py` (`SCRIPT_BUILT_KINDS = {'objective'}`) and `versions.py`. Their tests are in `scripts/tests/test_eval_*.py`.

## The build

1. **A new call.** Give it a name and add it to `CONTEXT.md`. The proposed name is "Objective check". It gets its own `Role`, `CallKind`, `Step`, preset type and built-in preset (decision 29). Its connection slot is optional and falls back to the Quantifier's Connection. Add a migration step only where a stored value needs it.
2. **Its prompt.** Build it through the narrator's prompt path, as ticket 27 does for Options (decision 30): its preset first, then the narrator's story (cards, Persona, lore, story memory, the history after the cut), then the question after the history. It gets no `<Objective>` direction block and no nudges. The question lists each Objective that has not ended and has a "done when", with its key and its sentence. An Objective that ends only by a `done_by` Trigger is not asked about.
3. **Its answer.** A JSON list with, for each Objective, its key, `done` (true or false), and for a "yes" the quote of the sentence that shows the outcome. The question says that something planned, promised or still under way has not happened (decision 16). Only JSON `true` counts. A failed or refused call reads as "not done" for every Objective, keeps one second try as the Quantifier does, and its failure shows like a failed Quantifier call.
4. **When it runs.** After each Narration, event Narration and Retrigger, never after an Impersonate. It runs at the same time as the Quantifier, so the player waits only for the slower of the two (decision 29). Both answers then go into one apply. **If the Job cannot run two calls at once without a large change, stop and report** before you build it, with the size of each way: the owner then decides whether the call runs after the Quantifier first.
5. **The apply.** The keys with `done: true` go into the seam of ticket 32. The Swipe state keeps each quote with its ending, and the debug state shows it (decision 33). A key that names an ended or unknown Objective is ignored and logged.
6. **The eval tools.** Map the new call kind in `scripts/eval/request_staleness.py`. Make the replay tools read the new stored requests, or say in the report which tool can no longer read a stored request.
7. **The docs.** `docs/specs/objectives.md`, `docs/diataxis/reference/narrative/agent_system.md`, `narration_system.md`, `prompt_system.md`, `game_flow.md`, `docs/diataxis/explanation/agent_system_design.md` (its "the question adds no call" goes, with the reason of decision 29), and `CONTEXT.md` (the new call, and the Quantifier and Objective entries).

## Checks

- **Tests.** The reader: a list answer, a "yes" with no quote (still "yes"), text only, a refused answer. The Job: both calls run after a Narration, only the Quantifier after an Impersonate, and a failure of one does not lose the other's answer. The prompt: the question sits after the history, and lists only Objectives that have not ended and have a "done when". HTTP tests: an Objective ends on a "yes", its quote is in the debug state, and a Retry undoes it.
- **Timing.** Show from the stub model's call times that the two calls overlap.
- **The gate model.** This ticket changes `job.rs`, so run `/verify-gate`.
- `python build.py --no-browser`, then the full gate before the merge.
- **The outside check.** Start a probe server on its own port and a new database. Play 10 Cycles of The PK Girl from the mall on a paid model (under $0.05, inferred). Show:
  1. one Objective call request, cut to its first and last 40 lines.
  2. each answer with a "yes", its quote, and the Narration that it quotes.
  3. the stored times of the Quantifier and Objective calls of 3 Cycles, which show that they overlap.

## Not in scope

- A check that catches a wrong "yes" (decision 40).
- Several endings of one Objective (decision 42).
- New case sets or replays for the eval loop.

## Failure modes

- **A wrong "yes" on a far Objective.** The call asks about every Objective that has not ended, so a far "yes" can skip most of the story. The outside check lists every "yes". The playtest round counts the wrong ends (decision 43).
- **The cost.** The prompt is about the narrator's size, about 14,000 tokens. Report the cached and uncached tokens of the outside check's calls.

## Answer

Built and merged into `new-worlds/integration` (commits `3eae8548`, `0129e64e`, `de4418e6`, and `293914a1`).

- Added the `ObjectiveCheck` role, call kind, preset type, built-in preset, optional Settings connection slot (falling back to the Quantifier's Connection), and prompt builder on `PromptAssembler` reading the narrator's story.
- Ran `ObjectiveCheck` concurrently with the Quantifier after each Narration, event Narration, and Retrigger (never after Impersonate), storing completion quotes on the Swipe state and debug view.
- Updated `scripts/eval/request_staleness.py`, docs, `CONTEXT.md`, and verified the gate model.
- Later hardened by [ticket 38](38-build-objective-check-respects-needs-and-recent-proof.md) to restrict asked Objectives to the active frontier after Round-1 multi-Objective skips. Stale quote guarding is tracked in [ticket 44](44-grilling-guard-against-stale-objective-check-quotes.md).
