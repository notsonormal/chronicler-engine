# A coordinator proposes a merge before `/simple-after-plan` has run

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

How does a coordinator make sure `/simple-after-plan` runs on a delegated branch before it asks the owner to merge it?

## Context

Source: `/retro` 2026-12-14 of the coordinator session `01a25c6f` (prompt-evals ticket 15, jev-quantifier tickets 01 and 02, built by background sub-agents in three worktrees).

- **known** The coordinator asked the owner "Should I merge both into main?" for the two Jev branches after reading their reports and running only `validate_work_records.py`. The owner had to ask "Did you /simple-after-plan ?".
- **known** The skill description already says "Run after finishing a build branch or code plan, before proposing a merge to main" ([168](../map.md#decisions-so-far) made it model-invocable). The trigger did not fire for a branch that a sub-agent built and reported as done.
- **known** The reviews then found faults in all three branches:
  - Jev 01 claimed the engine transport "can send all three shapes", but `src/adapters/driven/llm/transport/utils/client.rs` only builds `/chat/completions`.
  - Jev 02 named three recordings that do not exist (`new-third`, `new-second`, `new-if`).
  - Ticket 15 wrote that the stays rule was "met, narrowly" at 95.1 % against a 98–100 % rule, and it edited scenario 1.16 to the opposite outcome under the same number.
- **inferred** A sub-agent's "done" report reads like the end of the work, so the coordinator moves to the merge question. The skill's description is read once at session start and does not come back at that moment.

## Options to decide

- **A. One line in `AGENTS.md` "Sub-agents".** "A delegated branch is merge-ready only after `/simple-after-plan`." Cheap, but it is one more steering line.
- **B. A merge helper that checks.** A `scripts/` command for the merge into `main` refuses a branch with no record of the after-plan pass (for example a trailer on the last commit). Deterministic, but a new script and a new habit.
- **C. The brief template ends with it.** A delegated-build brief names `/simple-after-plan` as the coordinator's next step, so the report reminds the coordinator. It depends on the coordinator writing the brief that way.
- **D. Nothing.** The owner's merge approval is the check, as on 2026-12-14.
