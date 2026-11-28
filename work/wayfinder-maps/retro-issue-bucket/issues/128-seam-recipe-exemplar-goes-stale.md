# A seam recipe in `tests/AGENTS.md` points at a file that no longer shows the recipe

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`tests/AGENTS.md` *Seam recipes* names an exemplar file for each recipe. A refactor can remove the recipe from that file, and nothing notices. Should a check tie each recipe to a symbol the exemplar must contain, or is a review step enough?

## Context

Source: `/retro` 2026-11-28, chief-of-staff session of the unclebob-quality-tools map, task 09 (session `d0957484-…`).

- **known** The recipe "Wire an options agent → an `options`-type `AgentConfig` through `AgentRunner::from_configs` … exemplar `src/application/agents/options/agent_tests.rs`". Task 09 removed `from_config` and `config()` from that file. The final spec reviewer (session `c26dd352-…`) found it, outside the review scope. The coordinator pointed the line at `runner_tests.rs`.
- **known** `validate_docs.py` checks that a named path exists, not what it holds.

## Options to decide

- **A.** Each recipe names the symbol it shows (`AgentRunner::from_configs`); `validate_docs.py` fails when the exemplar file does not contain it.
- **B.** `/code-review` Spec brief: "check `tests/AGENTS.md` recipes whose exemplar the diff touches."
- **C.** Accept the drift.
