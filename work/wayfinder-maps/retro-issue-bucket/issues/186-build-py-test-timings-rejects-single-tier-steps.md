# build.py --test-timings is gate-only and rejects single-tier steps like browser

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should `build.py --test-timings` work on single-tier nextest steps (`browser`, `integration`, `guardrails`, `test-pattern`), or stay full-gate-only with the `--help` synopsis clarified?

## Context

Source: `/retro` 2026-12-14 of `test-suite-lean` batch (`86fd8f89`, Slice 10 `bfa32338`).

- **known** `build.py --help` prints `--test-timings` in the top usage synopsis alongside `<step>`, while `build.py:496-505,586-594` registers `--test-timings` in `gate_only` and exits `2` in `_reject_gate_flags_with_step` whenever any `<step>` is given.
- **known** Both `python build.py browser --test-timings` and `python build.py --test-timings browser` exited `2`, costing two failed invocations during Slice 10's `browser` timing measurement (`bfa32338`).

## Options to decide

- **A.** Allow `--test-timings` on single-tier nextest steps (`browser`, `integration`, `guardrails`, `test-pattern`), while still rejecting it on non-nextest steps.
- **B.** Keep `--test-timings` full-gate-only and update `build.py --help` (synopsis and flag help text) so gate-only flags are visibly separated from `<step>`.
- **C.** Leave `build.py` unchanged.
