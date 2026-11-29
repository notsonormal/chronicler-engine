# The free-fn guardrail fails only in the full gate

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

A new free function in `src/adapters/` broke `guardrails_free_fn_location`. `clippy` and `test-pattern` passed, and only the full gate found it, so the gate ran twice (about 3 minutes each). Must the narrow loop catch a guardrail failure earlier?

## Context

Source: `/retro` 2026-11-02, the session of layout-trials ticket 11.

- **known** `logs/build_20261102_194337.log`: `adapters/driven/llm/providers/chat_completions.rs:160 [ERROR] free fn \`game_session\` outside allowed category folder`. The fix made it an associated function, and the second full gate passed.
- **known** `AGENTS.md`, Development Loop: `python build.py guardrails` costs about 10 s. The table does not say when to run it. My loop was `test-pattern … --test-target lib`, then `clippy`.
- **known** Neither reviewer reported it. `/code-review` tells the Standards reviewer to skip what tooling enforces, which is correct.
- **inferred** The guardrails are a mechanical check, so a rule in `CODING_STANDARDS.md` is the wrong fix (`/retro`, "Coding standards").

## Options to decide

- **A.** `python build.py clippy` also runs the guardrails binary (about +10 s on each run).
- **B.** One line in the Development Loop table: run `guardrails` before the full gate when a change adds a type or a function.
- **C.** Nothing: a second full gate run is a rare cost.

## Further evidence (2026-11-13, build sessions `a09ca82b` and `48a609ae`)

- **known** Five guardrails failed only in the gate, over three failed gate runs: `guardrails_file_length_src`, design rule 7, `guardrails_test_file_location`, `guardrails_free_fn_location` and `guardrails_long_comment_runs`. Neither session ran `python build.py guardrails`. Option A would have caught all five.

## Further evidence (2026-11-29, one-off issues 07, 12, 13 and 14)

- **known** `logs/build_20261129_135951_2232066.log`: `domain/model/trigger.rs:39 [WARN] Long comment run: 5+ consecutive comment lines`. A doc-review fix (by the coordinator) made the `Encounter` doc comment one line longer. `clippy` and `test-pattern "game_rules"` had passed. Only the full gate found it, so the gate ran twice (about 6 minutes each, with the browser tier). Option A would have caught it.

## Answer

Decision (owner, 2026-11-29): **A**, built by [issue 45](../../../issues/closed/45-task-apply-the-guardrail-value-audit.md), part 1. `python build.py clippy` now runs the guardrails step after the lint (`_step_plan` in `build.py`).

- The guardrails parse each tree once: one sweep test for `src/` and one for `tests/` (`tests/infrastructure/guardrails/sweep.rs`). The step fell from 25.44 s (`logs/build_20261129_151348_2667362.log`) to 14.52 s (`logs/build_20261129_161916_3027119.log`).
- A clippy run with the guardrails took 40.88 s (`logs/build_20261129_163740_3144138.log`). The Development Loop table in `AGENTS.md` gives both times.
- `arch_lint_check` now sets the floor of the step, at 7–9 s.

## Comments

- 2026-11-29 (chief of staff): the owner rejected option B. Since `8eb0b057` (2026-11-09) the gate runs guardrails before the test tiers and stops on their failure, so the first example here predates that order. The step takes 25–35 s, not 10 s, because of repeated parsing. This ticket waits on [issue 44](../../../issues/closed/44-task-guardrail-value-audit.md): once the guardrails are quick, `clippy` can run them (option A).
- 2026-11-29 (chief of staff): the build work that closes this ticket is [issue 45](../../../issues/closed/45-task-apply-the-guardrail-value-audit.md), part 1.
