# Move the model workarounds behind one seam for each Connection

Type: task (AFK)
Status: claimed
Blocked by: 05

## Question

Put every model workaround behind one seam that belongs to a Connection, in the model adapter, and out of the application layer (U22, and R10 of weekly-retro ticket 05).

## Context

- **Owner decision, 2026-12-17:** option C of Q2 in [Confirm where each product fault goes](../../weekly-retro-2026-11-04/issues/05-grilling-product-fault-routes.md) (weekly-retro): all workarounds behind one per-Connection seam now. "No second model" still stands, so no trial with a second model.
- **The workarounds** (R10 in [the weekly-retro report](../../weekly-retro-2026-11-04/assets/README.md), and [the model call report](../assets/areas/llm.md) F6):
  - the Gemma 4 marker stripping in `sanitize_llm_output` (`src/application/prompting/sanitize.rs`), which runs on every answer of every model and is called by the recorder (`src/application/llm_recorder.rs`); issue 21 added `<br>` stripping to it (`0ded5f9a`);
  - the single-user-message merge `merge_single_user_message` (`src/application/prompting/prompt_merge.rs`), off for every shipped Connection;
  - the hand-tuned token constants (`CHARS_PER_TOKEN`, the margins);
  - the parsers that accept several answer shapes (judge whether each shape is a model workaround or the Agent's own format).
- **Fence:** `deny-scope-dep` from `application` to `driven-llm` for model-family knowledge, or a guardrail row; the application sees only clean text.
- Builds on [ticket 05](05-task-one-call-plan-for-each-model-call.md), which reshapes the call plan and the recorder on the same files.

## Stop and ask before

- a workaround stops running for a model it runs for today (for example the Gemma 4 stripping becomes opt-in per Connection): that changes answers the player sees;
- a new Connection setting the player sees;
- the general map rules (Notes).
