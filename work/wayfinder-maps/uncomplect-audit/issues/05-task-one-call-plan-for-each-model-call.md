# Choose the Connection of a model call once

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Make one model call read its Connection once (U4), with the two small findings on the same files: the output markers of a model family in the application layer (U22), and the Role as a free string (U23).

Today `Job::call_plan` (`application/pipeline/job.rs:578`) reads the Connection for the token budget, and the `ProviderResolver` closure of `recorder_with_storage` (`bootstrap/wiring.rs:47`) reads it again for each call, try and log label. An edit between the two reads sizes the prompt for one Connection and sends it to another. The design to start from is "One deep interface" in [the report](../assets/REPORT.md): `CallPlan` carries the provider, and one recorder holds only the save closure. The answer of ticket 02 decides whether the plan is made for each call or for each generation.

## Context

- Findings in full: [the model call report](../assets/areas/llm.md) F1 (with its "Design it twice"), F6 and F8. [The domain report](../assets/areas/domain-config.md) F5.
- Overlap: R12 of weekly-retro-2026-11-04 ticket 05, gate-06 of invariant-audit ticket 03, llm-09 of invariant-audit ticket 14 (U23), R10 of weekly-retro ticket 05 and `work/issues/pending/21` (U22, the same function `sanitize_llm_output`).
- Behaviour to keep: a Connection edit applies with no restart. A dangling id or a missing API key fails the call as a configuration error. An empty Impersonate or Options slot uses the Narration Connection. Each try leaves its own LLM message.
- Fence: the recorder holds no provider. `deny-scope-dep` from `application` to `driven-llm` for U22.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.

## Comments

- 2026-12-16 (coordinator, [ticket 02](02-grilling-configuration-inside-one-generation.md) resolved as "load late stands", [ticket 04](04-task-the-uncommitted-model-call-work-lands.md) resolved): no longer blocked. The race between the two Connection reads (U4) is not a reason to fix, for the same reason as U17. U4 stays only as a cleanup: one call looks up its Connection twice (once for the token budget in `Job::call_plan`, once in `ProviderResolver`). The ticket may pass the Connection with the call plan, or accept U4 (an "accept" verdict needs the owner).
- 2026-12-17 (coordinator): U22 moves to [ticket 16](16-task-model-workarounds-behind-one-connection-seam.md), because the owner chose option C of R10 (weekly-retro): all model workarounds behind one seam for each Connection. This ticket keeps U4 (as a cleanup) and U23.

## Answer

Resolved on 2026-12-17, merged into main as `1c90fc58` (owner approved in chat), after the after-plan review; the full gate passed.

- **U4 holds**, fixed as a cleanup. `CallSettings` carries the Connection that sized the prompt, and the recorder builds the provider from it through a `ProviderFactory`; `ProviderResolver` and the extra recorders are gone. Breaking test: `job_tests::a_model_call_is_sent_to_the_connection_that_sized_its_prompt` (fails on the old code with `["conn-b"]`). Fence: the type; the recorder has no other source for the Connection. Load late holds: each Step that calls a model loads its own Connection.
- **U23 holds**, fixed. `CallPurpose::{Role(Role), ConnectionTest}` crosses the port and the recorder; the `AGENT_*` constants are gone; `llm_messages.agent_name` keeps its strings. The fence is a type, so its breaking test is a compile error; `llm_recorder_tests.rs` checks that each Role's row maps back to that Role.
- Overlap: llm-09 of invariant-audit ticket 14 taken over (dated line there). R12 of weekly-retro ticket 05: its first part is done here (a line there).
