# Enforce a reason comment on StubRunner::run_without_convergence calls in guardrails

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `tests/infrastructure/guardrails/test_hygiene.rs` fail when a `StubRunner::run_without_convergence` call in `tests/browser/` has no `//` reason comment on the line above it, turning `docs/diataxis/reference/coding_standards/integration_test_standards.md` §Convergence check from `review-only` into an automated `guardrails` check?

## Context

Source: `/retro` 2026-12-16 of `test-suite-lean` ticket 14 (`eca986ae`, builder `f26d96b4`, Standards review `d437ea5b` finding 4, comment fixer `bcf4a293`).

- **known** `docs/diataxis/reference/coding_standards/integration_test_standards.md:159-161` states that `StubRunner::run_without_convergence` is only for checks that leave the page unable to match a fresh render on purpose, and "That check gives the reason. **Check:** review-only."
- **known** In `f26d96b4`, `check_a_confirm_with_no_answer_error_or_refusal_keeps_the_preview` restarted the stub so it could converge, yet kept `run_without_convergence` with no comment until Standards review (`d437ea5b`) caught it. Meanwhile `tests/browser/stub/failure_display.rs:968` (on `test-suite-lean/14-browser-pruning`; `:1244, 1250, 1268, 1280` on `main`) still calls `.run_without_convergence(` with no reason comment.
- **known** `tests/browser/stub/layout.rs:23-27, 111-115` and `tests/browser/stub/htmx_events.rs:231-235, 238-242` already follow the line-above `//` comment convention that `check_sleep_has_reason` (`tests/infrastructure/guardrails/test_hygiene.rs:13-40, 60-65`) checks. `.agents/skills/chronicler-comment-fixer/SKILL.md:108-118` lists the machine-enforced comment carve-outs.

## Done when

1. `tests/infrastructure/guardrails/test_hygiene.rs` adds a `check_*` rule (wired into `guardrails_sweep_tests` in `tests/infrastructure/guardrails/mod.rs` and covered by paired unit tests in `test_hygiene_tests.rs`) that rejects any `.run_without_convergence(` call in `tests/browser/` without a `//` comment on the line above it.
2. Any `run_without_convergence` call in `tests/browser/` lacking a reason comment (including `tests/browser/stub/failure_display.rs`) either switches to `run` if it converges or carries a `//` reason comment above the call.
3. `docs/diataxis/reference/coding_standards/integration_test_standards.md:161` updates `**Check:** review-only.` to `**Check:** guardrails.`, `.agents/skills/chronicler-comment-fixer/SKILL.md` lists `run_without_convergence` reasons under `# Carve-outs`, and `python build.py clippy` passes.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. The Go browser tests have no such call. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
