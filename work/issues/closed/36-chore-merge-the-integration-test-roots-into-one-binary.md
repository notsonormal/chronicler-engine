# Merge the integration test roots into one test binary

Source: the ambition audit of 2026-11-28, track 01 ([report](../assets/ambition-audit-2026-11-28/01-faster/report.md), section A3 and recommendation 6)

## The change

The crate has 9 test targets: the lib tests, the binary, and 7 roots under `tests/` (architecture, guardrails, storage, bootstrap, http, browser, llm). Each test executable is 66 to 103 MB and links the lib. After a one-line domain edit, a build of all test targets took 16.6 s, and each test executable cost 2 to 7 s, mostly to link (known, `cargo build --timings`). One integration binary would remove about 6 of the 9 links, so that build would take about 8 s (inferred).

## The question

This change also has a cost. Today `python build.py test-pattern "<pattern>" --test-target http` rebuilds only the `http` binary: 7.75 s after a one-line edit (known). With one merged binary, that narrow loop links every integration test, so it gets slower (inferred, not measured). `AGENTS.md` recommends that narrow loop. So the full build gets faster and the narrow loop slower. Measure both before you decide.

## Done when

- A decision, with both loops measured: the full test build after a one-line edit, and the narrow loop of one test.
- If the merge goes ahead: the nextest overrides (`.config/nextest.toml`), the `build.py` tiers and `--test-target` names, the structure checks and `tests/AGENTS.md` follow it, and the full gate passes.

## Comments

- 2026-11-29 (decision: do not merge). Measured in a scratch worktree at `22ffc107`, after a one-line edit to `src/domain/model/tail.rs`, medians in wall seconds without the build slot wait ([report](../assets/issue-36-measurements/report.md)):

  | Layout | Full test build | Narrow loop of one http test |
  |---|---|---|
  | Today, 9 test targets | 13.25 | 6.67 |
  | storage, bootstrap, http and llm merged | 11.09 | 7.45 |
  | the same, with browser merged too | 10.12 | 8.66 |

  The gain is much smaller than the guessed 8 s, because cargo already links the test targets in parallel on 4 CPUs. From 2026-11-14 to 2026-11-29, `logs/build_history.txt` has about 50 runs that build all test targets and 18 narrow runs on a root that the merge would change. So the first merge would save about 100 s in two weeks. That does not pay for the change: about 45 test files, `Cargo.toml`, `build.py` and its Python tests, `.config/nextest.toml`, `tests/AGENTS.md` and the coding-standards docs. Issue 37 (run only the tests a change can reach) is the larger lever for the test run.
