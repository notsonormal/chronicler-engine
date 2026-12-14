# `verify_coverage.py record --function` self-stamps without a `VerifyGate.tla` diff go unaudited

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

When an implementer runs `python scripts/verify_coverage.py record --function <name>` under the "A change the model does not describe" shortcut, `verify_coverage.py check` turns green immediately with no record of why the TLA+ model stayed unchanged. Should `prepare_review_bundle.py` or `coverage.toml` surface hash-only bumps explicitly for review?

## Context

Source: `/retro` 2026-12-14 of the `turn-flow` batch build (`df86d919`), ticket 08 (`62c94062`, slice review `a996c88d`).

- **known** In `62c94062`, the implementer changed `Job::run` (`src/application/pipeline/job.rs`) to catch panics and ran `verify_coverage.py record --function Job::run` without updating `VerifyGate.tla` or `SKILL.md`, so `verify_coverage.py check` exited `0`.
- **known** Slice reviewer `a996c88d` found that a panic after `release_send()` actually violated `SendFreeNoFailure` in `VerifyGate.tla` while `SKILL.md` §"The model leaves out" had no entry for Job panics.
- **known** In the same slice, `tests/http/failure_display.rs:1197-1200` also wrote a non-falsifiable negative HTML assertion (`!body.contains(r#"<span class="status error">..."#)` where `failure_answer` renders `.error-disclosure-text`), caught only by `a996c88d`.

## Options to decide

- **A.** Have `prepare_review_bundle.py` highlight in `README.md` / `stat.txt` whenever `coverage.toml` hashes changed without a `VerifyGate.tla` diff so reviewers always audit shortcut stamps.
- **B.** Require `verify_coverage.py record --function <name> --reason "..."` when recording individual hashes without running `check.py`, logging the reason in `coverage.toml` or stdout.
- **C.** Leave as-is and rely on `/code-review`.
