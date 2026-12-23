# `/chronicler-comment-fixer` verifies `.rs` edits with `clippy` only and misses `duplicates` gate failures

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Should `.agents/skills/chronicler-comment-fixer/SKILL.md` §3 (`Verify`) also run `python build.py duplicates` when `.rs` files were edited, so comment deletions that turn adjacent Rust code into an 8+ line `jscpd` clone do not break `python build.py` later?

## Context

Source: `/retro` 2026-12-15 of the Issue 88 build session (coordinator `3fc73e16`, comment fixer `df6bbac9`).

- **Known:** `.agents/skills/chronicler-comment-fixer/SKILL.md:45-47` tells `.rs` runs to verify only with `python build.py clippy`. `build.py clippy` (`build.py:1360-1368`) runs `fmt`, `vale`, `test-structure`, `clippy`, and `guardrails`, not `duplicates`.
- **Known:** `python build.py duplicates` (`scripts/healthcheck.py:70-71`) checks only Rust (`--format rust`), takes under 1 second (`0.81s` in Issue 88), and needs no cargo build slot.
- **Known:** In Issue 88, `df6bbac9` deleted a 1-line doc comment above `ResponseLength` (`src/domain/model/settings.rs` in commit `d25ae109`). `python build.py clippy` passed (`261 passed, 0 failed`), yet removing that line joined `ResponseLength`'s derives with `NarrativePerspective`'s into a 9-line `jscpd` production clone (`src/domain/model/settings.rs:254-262 <-> 300-308`), causing `simple-after-plan` step 5 (`python build.py`) to fail at `[15/19] Checking for duplicate code...`. The coordinator had to diagnose the failure, add `// jscpd:ignore-start` / `// jscpd:ignore-end` in `bf405752`, and re-run the full gate.

## Done when

1. `.agents/skills/chronicler-comment-fixer/SKILL.md` §3 (`Verify`) instructs `.rs` runs to run `python build.py duplicates` (passing `--ref <base>` when running `--branch <base>`) alongside `python build.py clippy`.
2. That bullet states what to do if `duplicates` fails on a clone uncovered by a comment deletion (mark an intended structural clone with `// jscpd:ignore-start <reason>` and `// jscpd:ignore-end`, or restore the comment if another fix is not local).

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Go has no duplicates step. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
