# A step run of the tests stops at the first failure and does not say how to run the rest

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Must the "N not run" count of `build.py` say how to run the tests that did not run?

## Context

Source: `/retro` 2026-11-13, the long-term-memory-and-state session `01a1cc56` (base story memory, ticket 14, and its `/simple-after-plan` pass), with the build session `a09ca82b`.

- **known** The agent wrote "478 tests did not run. I run it again", ran again without `--no-fail-fast`, and the second run stopped early too (43 s lost).
- **known** The fail-fast default is at `build.py:242-245`; the count is printed by `scripts/build_report.py:70`. `AGENTS.md` says the `integration` step covers "Every test binary".

## Options to decide

- **A.** Append "(add `--no-fail-fast` to run them)" to the count.
- **B.** Nothing.

## More evidence (2026-11-23)

Source: `/retro` 2026-11-23 of [Share the retry of the Agent calls and keep the cause of a refused answer](../../../_closed/long-term-memory-and-state/issues/20-retry-frame-and-refusal-cause.md), build session `9865e974`.

- **known** In the tests-first step the agent wrote four failing tests and ran `test-pattern "agents::" --test-target lib`. The run stopped at the first of them (`logs/build_20261122_235254_1330238.log`). The agent then ran `python build.py --help | grep fail` and ran again with `--no-fail-fast` to see all four red. Cost: one extra run (about 14 s) and one lookup.
- **inferred** A tests-first step wants every new test red, which the fail-fast default (`build.py:243-248`, "a step run asks whether the code is still red") does not give.

## Comments

- 2026-12-15: the owner chose a fix; [Build: `build.py` says what failed, and `clippy` runs Vale](188-build-build-py-says-what-failed.md) builds it.
